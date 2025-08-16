package usecase

import (
	"attendance-service/internal/domain/dto"
	"attendance-service/internal/domain/model"
	"attendance-service/internal/repository"
	"attendance-service/utils"
	"context"
	"time"
)

type AttendanceUsecase interface {
	RecordAttendance(ctx context.Context, employeeID int, req *dto.AttendanceRequest) (*dto.AttendanceResponse, error)
}

type attendanceUsecase struct {
	attendanceRepo repository.AttendanceRepository
	employeeRepo   repository.EmployeeRepository
}

func NewAttendanceUsecase(attendanceRepo repository.AttendanceRepository, employeeRepo repository.EmployeeRepository) AttendanceUsecase {
	return &attendanceUsecase{attendanceRepo: attendanceRepo, employeeRepo: employeeRepo}
}

func (u *attendanceUsecase) RecordAttendance(ctx context.Context, employeeID int, req *dto.AttendanceRequest) (*dto.AttendanceResponse, error) {

	// Validate coordinates
	if req.Latitude == 0 || req.Longitude == 0 {
		return nil, utils.ErrInvalidCoordinates
	}

	// Validate type
	if req.Type != "CLOCK_IN" && req.Type != "CLOCK_OUT" {
		return nil, utils.NewAppError("INVALID_TYPE", nil)
	}

	// Validate employee exists
	emp, err := u.employeeRepo.FindByID(ctx, employeeID)
	if err != nil {
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}
	if emp == nil {
		return nil, utils.ErrEmployeeNotFound
	}

	// Check for existing attendance today
	existing, err := u.attendanceRepo.FindByEmployeeAndDate(ctx, employeeID, time.Now())
	if err != nil {
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}

	if req.Type == "CLOCK_IN" && existing != nil {
		return nil, utils.NewAppError(utils.ErrCodeNoClockIn, nil)
	}
	if req.Type == "CLOCK_OUT" && (existing == nil || existing.ClockOut != nil) {
		return nil, utils.NewAppError("NO_CLOCK_IN", nil)
	}

	// Build model base on type
	att := &model.Attendance{
		EmployeeID: employeeID,
	}
	if req.Type == "CLOCK_IN" {
		att.ClockInLat = req.Latitude
		att.ClockInLong = req.Longitude
	} else {
		att.ClockOutLat = &req.Latitude
		att.ClockOutLong = &req.Longitude
	}

	attendance, err := u.attendanceRepo.CreateAttendance(ctx, att, req.Type)
	if err != nil {
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}

	// Build response
	data := &dto.AttendanceResponse{
		ID:         attendance.ID,
		EmployeeID: employeeID,
	}

	if !attendance.ClockIn.IsZero() {
		data.ClockIn = &attendance.ClockIn
		data.ClockInLat = &attendance.ClockInLat
		data.ClockInLong = &attendance.ClockInLong
	}
	if attendance.ClockOut != nil {
		data.ClockOut = attendance.ClockOut
		data.ClockOutLat = attendance.ClockOutLat
		data.ClockOutLong = attendance.ClockOutLong
	}

	return data, nil
}

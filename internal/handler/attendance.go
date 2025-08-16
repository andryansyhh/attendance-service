package handler

import (
	"attendance-service/internal/domain/dto"
	"attendance-service/internal/usecase"
	"attendance-service/utils"
	"net/http"

	"github.com/labstack/echo/v4"
)

// AttendanceHandler holds dependencies for attendance-related HTTP handlers.
type AttendanceHandler struct {
	uc usecase.AttendanceUsecase
}

// NewAttendanceHandler creates a new AttendanceHandler instance.
func NewAttendanceHandler(uc usecase.AttendanceUsecase) *AttendanceHandler {
	return &AttendanceHandler{uc: uc}
}

// RecordAttendance handles the POST /attendance request to record an employee's attendance.
func (h *AttendanceHandler) RecordAttendance(c echo.Context) {
	employeeID := c.Get("employee_id").(int)

	req := &dto.AttendanceRequest{}
	if err := c.Bind(req); err != nil {
		utils.Error(c, http.StatusBadRequest, utils.ErrInvalidPayload)
		return
	}

	data, err := h.uc.RecordAttendance(c.Request().Context(), employeeID, req)
	if err != nil {
		switch err {
		case utils.ErrInvalidCoordinates:
			utils.Error(c, http.StatusBadRequest, err.(*utils.AppError))
		case utils.ErrEmployeeNotFound:
			utils.Error(c, http.StatusNotFound, err.(*utils.AppError))
		default:
			utils.Error(c, http.StatusInternalServerError, err.(*utils.AppError))
		}
		return
	}

	utils.Success(c, http.StatusCreated, "Attendance recorded successfully", data)
}

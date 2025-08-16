package repository

import (
	"attendance-service/internal/domain/model"
	"attendance-service/utils"
	"context"
	"database/sql"
	"log"
	"time"
)

type AttendanceRepository interface {
	CreateAttendance(ctx context.Context, att *model.Attendance, typeStr string) (*model.Attendance, error)
	FindByEmployeeAndDate(ctx context.Context, employeeID int, date time.Time) (*model.Attendance, error)
}

type attendanceRepositoryPostgres struct {
	db *sql.DB
}

func NewAttendanceRepositoryPostgres(db *sql.DB) AttendanceRepository {
	return &attendanceRepositoryPostgres{db: db}
}

func (r *attendanceRepositoryPostgres) CreateAttendance(ctx context.Context, att *model.Attendance, typeStr string) (*model.Attendance, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}
	defer tx.Rollback()

	var (
		attendanceID int
		clockIn      sql.NullTime
		clockInLat   sql.NullFloat64
		clockInLong  sql.NullFloat64
		clockOut     sql.NullTime
		clockOutLat  sql.NullFloat64
		clockOutLong sql.NullFloat64
	)

	// panggil fungsi PostgreSQL
	err = tx.QueryRowContext(ctx,
		`SELECT * FROM record_attendance($1, $2, $3, $4)`,
		att.EmployeeID, typeStr,
		func() float64 {
			if typeStr == "CLOCK_IN" {
				return att.ClockInLat
			}
			if att.ClockOutLat != nil {
				return *att.ClockOutLat
			}
			return 0
		}(),
		func() float64 {
			if typeStr == "CLOCK_IN" {
				return att.ClockInLong
			}
			if att.ClockOutLong != nil {
				return *att.ClockOutLong
			}
			return 0
		}(),
	).Scan(&attendanceID, &clockIn, &clockInLat, &clockInLong,
		&clockOut, &clockOutLat, &clockOutLong)
	if err != nil {
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}

	if err = tx.Commit(); err != nil {
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}

	att.ID = attendanceID
	if clockIn.Valid {
		att.ClockIn = clockIn.Time
	}
	if clockInLat.Valid {
		att.ClockInLat = clockInLat.Float64
	}
	if clockInLong.Valid {
		att.ClockInLong = clockInLong.Float64
	}
	if clockOut.Valid {
		att.ClockOut = &clockOut.Time
	}
	if clockOutLat.Valid {
		att.ClockOutLat = &clockOutLat.Float64
	}
	if clockOutLong.Valid {
		att.ClockOutLong = &clockOutLong.Float64
	}

	return att, nil
}

func (r *attendanceRepositoryPostgres) FindByEmployeeAndDate(ctx context.Context, employeeID int, date time.Time) (*model.Attendance, error) {
	att := &model.Attendance{}

	err := r.db.QueryRowContext(ctx, `
        SELECT 
            a.id, 
            a.employee_id, 
            a.clock_in, 
            a.clock_in_latitude, 
            a.clock_in_longitude, 
            a.clock_out, 
            a.clock_out_latitude, 
            a.clock_out_longitude
        FROM attendances a
        WHERE a.employee_id = $1 
          AND DATE(a.clock_in) = DATE($2)
    `, employeeID, date).Scan(
		&att.ID,
		&att.EmployeeID,
		&att.ClockIn,
		&att.ClockInLat,
		&att.ClockInLong,
		&att.ClockOut,
		&att.ClockOutLat,
		&att.ClockOutLong,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("FindByEmployeeAndDate: No attendance found for employee_id: %d, date: %v", employeeID, date)
			return nil, nil
		}
		log.Printf("FindByEmployeeAndDate: Query error: %v", err)
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}

	return att, nil
}

package dto

import "time"

type AttendanceRequest struct {
	Type      string  `json:"type" validate:"required,oneof=CLOCK_IN CLOCK_OUT"`
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
}

type AttendanceResponse struct {
	ID           int        `json:"id"`
	EmployeeID   int        `json:"employee_id"`
	ClockIn      *time.Time `json:"clock_in,omitempty"`
	ClockInLat   *float64   `json:"clock_in_lat,omitempty"`
	ClockInLong  *float64   `json:"clock_in_long,omitempty"`
	ClockOut     *time.Time `json:"clock_out,omitempty"`
	ClockOutLat  *float64   `json:"clock_out_lat,omitempty"`
	ClockOutLong *float64   `json:"clock_out_long,omitempty"`
}

package model

import (
	"time"
)

type Attendance struct {
	ID           int        `json:"id"`
	EmployeeID   int        `json:"employee_id"`
	ClockIn      time.Time  `json:"clock_in"`
	ClockInLat   float64    `json:"clock_in_lat"`
	ClockInLong  float64    `json:"clock_in_long"`
	ClockOut     *time.Time `json:"clock_out,omitempty"`
	ClockOutLat  *float64   `json:"clock_out_lat,omitempty"`
	ClockOutLong *float64   `json:"clock_out_long,omitempty"`
}

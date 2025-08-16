package model

import "time"

type Employee struct {
	ID          int       `json:"id"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	Password    string    `json:"-"`
	PhotoURL    string    `json:"photo_url"`
	PhoneNumber string    `json:"phone_number"`
	Address     string    `json:"address"`
	DateOfBirth time.Time `json:"date_of_birth"`
	Position    string    `json:"position"`
	Department  string    `json:"department"`
	HireDate    time.Time `json:"hire_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

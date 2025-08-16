package dto

type RegisterRequest struct {
	FullName    string `json:"full_name" validate:"required,max=255"`
	Email       string `json:"email" validate:"required,email,max=255"`
	Password    string `json:"password" validate:"required,min=6,max=100"`
	PhotoURL    string `json:"photo_url" validate:"omitempty,url,max=255"`
	PhoneNumber string `json:"phone_number" validate:"omitempty,max=20"`
	Address     string `json:"address" validate:"omitempty,max=500"`
	DateOfBirth string `json:"date_of_birth" validate:"omitempty,datetime=2006-01-02"`
	HireDate    string `json:"hire_date" validate:"omitempty,datetime=2006-01-02"`
	Position    string `json:"position" validate:"omitempty,max=100"`
	Department  string `json:"department" validate:"omitempty,max=100"`
}

type RegisterResponse struct {
	EmployeeID int `json:"employee_id"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=6,max=100"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

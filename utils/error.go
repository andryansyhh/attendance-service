package utils

import "errors"

// ErrorCode represents a unique code for each error type.
type ErrorCode string

const (
	ErrCodeInvalidCoordinates ErrorCode = "INVALID_COORDINATES"
	ErrCodeEmployeeNotFound   ErrorCode = "EMPLOYEE_NOT_FOUND"
	ErrCodeInvalidToken       ErrorCode = "INVALID_TOKEN"
	ErrCodeInvalidTokenClaims ErrorCode = "INVALID_TOKEN_CLAIMS"
	ErrCodeInvalidEmployeeID  ErrorCode = "INVALID_EMPLOYEE_ID"
	ErrCodeInvalidPayload     ErrorCode = "INVALID_PAYLOAD"
	ErrCodeEmailAlreadyExists ErrorCode = "EMAIL_ALREADY_EXISTS"
	ErrCodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	ErrCodeDatabaseError      ErrorCode = "DATABASE_ERROR"
	ErrCodeAlreadyClockedOut  ErrorCode = "ALREADY_CLOCKED_OUT"
	ErrCodeAlreadyClockedIn   ErrorCode = "ALREADY_CLOCKED_IN"
	ErrCodeNoClockIn          ErrorCode = "NO_CLOCK_IN"
)

// AppError represents a structured application error.
type AppError struct {
	Code ErrorCode
	Err  error
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return string(e.Code)
}

// Predefined errors with messages
var (
	ErrInvalidCoordinates = &AppError{Code: ErrCodeInvalidCoordinates, Err: errors.New("latitude and longitude must be non-zero")}
	ErrEmployeeNotFound   = &AppError{Code: ErrCodeEmployeeNotFound, Err: errors.New("employee not found")}
	ErrInvalidToken       = &AppError{Code: ErrCodeInvalidToken, Err: errors.New("invalid token")}
	ErrInvalidTokenClaims = &AppError{Code: ErrCodeInvalidTokenClaims, Err: errors.New("invalid token claims")}
	ErrInvalidEmployeeID  = &AppError{Code: ErrCodeInvalidEmployeeID, Err: errors.New("invalid employee ID in token")}
	ErrInvalidPayload     = &AppError{Code: ErrCodeInvalidPayload, Err: errors.New("invalid request payload")}
	ErrEmailAlreadyExists = &AppError{Code: ErrCodeEmailAlreadyExists, Err: errors.New("email already registered")}
	ErrInvalidCredentials = &AppError{Code: ErrCodeInvalidCredentials, Err: errors.New("invalid email or password")}
)

// NewAppError creates a new AppError with an optional underlying error.
func NewAppError(code ErrorCode, err error) *AppError {
	return &AppError{Code: code, Err: err}
}

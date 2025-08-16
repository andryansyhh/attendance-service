package utils

import (
	"github.com/labstack/echo/v4"
)

// Response represents a standardized API response.
type Response struct {
	Status  string      `json:"status"`
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success sends a success response with an optional data payload.
func Success(c echo.Context, statusCode int, message string, data interface{}) error {
	return c.JSON(statusCode, Response{
		Status:  "success",
		Code:    "SUCCESS",
		Message: message,
		Data:    data,
	})
}

// Error sends an error response with an AppError.
func Error(c echo.Context, statusCode int, appErr *AppError) error {
	return c.JSON(statusCode, Response{
		Status:  "error",
		Code:    string(appErr.Code),
		Message: appErr.Error(),
	})
}

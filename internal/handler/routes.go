package handler

import (
	"attendance-service/internal/middleware"
	"attendance-service/internal/usecase"

	"github.com/labstack/echo/v4"
)

// RegisterRoutes sets up all API routes.
func RegisterRoutes(e *echo.Echo, authUsecase usecase.AuthUsecase, attendanceUsecase usecase.AttendanceUsecase, jwtSecret string) {
	authHandler := NewAuthHandler(authUsecase, jwtSecret)
	attendanceHandler := NewAttendanceHandler(attendanceUsecase)

	// Auth routes (public)
	authGroup := e.Group("/auth")
	authGroup.POST("/register", func(c echo.Context) error {
		authHandler.Register(c)
		return nil
	})
	authGroup.POST("/login", func(c echo.Context) error {
		authHandler.Login(c)
		return nil
	})

	// Attendance routes (protected)
	attendanceGroup := e.Group("/attendance")
	attendanceGroup.Use(middleware.JWTMiddleware(jwtSecret))
	attendanceGroup.POST("", func(c echo.Context) error {
		attendanceHandler.RecordAttendance(c)
		return nil
	})
}

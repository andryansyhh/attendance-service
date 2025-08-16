package handler

import (
	"attendance-service/internal/domain/dto"
	"attendance-service/internal/usecase"
	"attendance-service/utils"
	"net/http"

	"github.com/labstack/echo/v4"
)

// AuthHandler holds dependencies for auth-related HTTP handlers.
type AuthHandler struct {
	uc        usecase.AuthUsecase
	jwtSecret string
}

// NewAuthHandler creates a new AuthHandler instance.
func NewAuthHandler(uc usecase.AuthUsecase, jwtSecret string) *AuthHandler {
	return &AuthHandler{uc: uc, jwtSecret: jwtSecret}
}

// Register handles the POST /auth/register request to create a new employee.
func (h *AuthHandler) Register(c echo.Context) {
	emp := &dto.RegisterRequest{}
	if err := c.Bind(emp); err != nil {
		utils.Error(c, http.StatusBadRequest, utils.ErrInvalidPayload)
		return
	}

	employeeID, err := h.uc.Register(c.Request().Context(), emp)
	if err != nil {
		switch err {
		case utils.ErrEmailAlreadyExists:
			utils.Error(c, http.StatusConflict, err.(*utils.AppError))
		default:
			utils.Error(c, http.StatusInternalServerError, err.(*utils.AppError))
		}
		return
	}

	data := map[string]int{"employee_id": employeeID}
	utils.Success(c, http.StatusCreated, "Employee registered successfully", data)
}

// Login handles the POST /auth/login request to authenticate an employee.
func (h *AuthHandler) Login(c echo.Context) {
	req := &dto.LoginRequest{}
	if err := c.Bind(req); err != nil {
		utils.Error(c, http.StatusBadRequest, utils.ErrInvalidPayload)
		return
	}

	token, err := h.uc.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		switch err {
		case utils.ErrInvalidCredentials:
			utils.Error(c, http.StatusUnauthorized, err.(*utils.AppError))
		default:
			utils.Error(c, http.StatusInternalServerError, err.(*utils.AppError))
		}
		return
	}

	data := map[string]string{"token": token}
	utils.Success(c, http.StatusOK, "Login successful", data)
}

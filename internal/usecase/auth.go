package usecase

import (
	"context"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"

	"attendance-service/internal/domain/dto"
	"attendance-service/internal/domain/model"
	"attendance-service/internal/repository"
	"attendance-service/utils"
)

type AuthUsecase interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (int, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type authUsecase struct {
	employeeRepo repository.EmployeeRepository
}

func NewAuthUsecase(employeeRepo repository.EmployeeRepository) AuthUsecase {
	return &authUsecase{employeeRepo: employeeRepo}
}

func (u *authUsecase) Register(ctx context.Context, req *dto.RegisterRequest) (int, error) {
	// Check if email exists
	existing, err := u.employeeRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return 0, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}
	if existing != nil {
		return 0, utils.ErrEmailAlreadyExists
	}

	dob, _ := time.Parse("2006-01-02", req.DateOfBirth)
	hire, _ := time.Parse("2006-01-02", req.HireDate)

	// Hash password before storing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}

	emp := &model.Employee{
		FullName:    req.FullName,
		Email:       req.Email,
		Password:    string(hashedPassword),
		PhotoURL:    req.PhotoURL,
		PhoneNumber: req.PhoneNumber,
		Address:     req.Address,
		DateOfBirth: dob,
		Position:    req.Position,
		Department:  req.Department,
		HireDate:    hire,
		CreatedAt:   time.Now(),
	}

	employeeID, err := u.employeeRepo.Register(ctx, emp)
	if err != nil {
		return 0, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}
	return employeeID, nil
}

func (u *authUsecase) Login(ctx context.Context, email, password string) (string, error) {
	emp, err := u.employeeRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}
	if emp == nil || bcrypt.CompareHashAndPassword([]byte(emp.Password), []byte(password)) != nil {
		return "", utils.ErrInvalidCredentials
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"employee_id": emp.ID,
		"exp":         time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

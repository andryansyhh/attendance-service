package repository

import (
	"attendance-service/internal/domain/model"
	"attendance-service/utils"
	"context"
	"database/sql"
)

type EmployeeRepository interface {
	Register(ctx context.Context, emp *model.Employee) (int, error)
	FindByEmail(ctx context.Context, email string) (*model.Employee, error)
	FindByID(ctx context.Context, id int) (*model.Employee, error)
}

type employeeRepositoryPostgres struct {
	db *sql.DB
}

func NewEmployeeRepositoryPostgres(db *sql.DB) EmployeeRepository {
	return &employeeRepositoryPostgres{db: db}
}

func (r *employeeRepositoryPostgres) Register(ctx context.Context, emp *model.Employee) (int, error) {

	// Use stored procedure for registration, returning ID
	var employeeID int
	err := r.db.QueryRowContext(ctx,
		"SELECT register_employee($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)",
		emp.FullName, emp.Email, emp.Password, emp.PhotoURL, emp.PhoneNumber,
		emp.Address, emp.DateOfBirth, emp.Position, emp.Department, emp.HireDate,
	).Scan(&employeeID)

	if err != nil {
		return 0, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}
	return employeeID, nil
}

func (r *employeeRepositoryPostgres) FindByEmail(ctx context.Context, email string) (*model.Employee, error) {
	emp := &model.Employee{}
	err := r.db.QueryRowContext(ctx, "SELECT id, full_name, email, password, photo_url, phone_number, address, date_of_birth, position, department, hire_date, created_at, updated_at FROM employees WHERE email = $1", email).
		Scan(&emp.ID, &emp.FullName, &emp.Email, &emp.Password, &emp.PhotoURL, &emp.PhoneNumber, &emp.Address, &emp.DateOfBirth, &emp.Position, &emp.Department, &emp.HireDate, &emp.CreatedAt, &emp.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}
	return emp, nil
}

func (r *employeeRepositoryPostgres) FindByID(ctx context.Context, id int) (*model.Employee, error) {
	emp := &model.Employee{}
	err := r.db.QueryRowContext(ctx, "SELECT id, full_name, email, password, photo_url, phone_number, address, date_of_birth, position, department, hire_date, created_at, updated_at FROM employees WHERE id = $1", id).
		Scan(&emp.ID, &emp.FullName, &emp.Email, &emp.Password, &emp.PhotoURL, &emp.PhoneNumber, &emp.Address, &emp.DateOfBirth, &emp.Position, &emp.Department, &emp.HireDate, &emp.CreatedAt, &emp.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, utils.NewAppError(utils.ErrCodeDatabaseError, err)
	}
	return emp, nil
}

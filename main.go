package main

import (
	"attendance-service/config"
	"attendance-service/internal/handler"
	"attendance-service/internal/repository"
	"attendance-service/internal/usecase"
	"database/sql"
	"io"
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq"
)

func main() {
	// Load config
	config.LoadConfig()

	// Database connection
	db, err := sql.Open("postgres", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Apply migrations
	if err := applyMigrations(db); err != nil {
		log.Fatalf("Failed to apply migrations: %v", err)
	}

	// repository
	employeeRepo := repository.NewEmployeeRepositoryPostgres(db)
	attendanceRepo := repository.NewAttendanceRepositoryPostgres(db)

	// usecase
	authUsecase := usecase.NewAuthUsecase(employeeRepo)
	attendanceUsecase := usecase.NewAttendanceUsecase(attendanceRepo, employeeRepo)

	// Echo instance
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Routes
	handler.RegisterRoutes(e, authUsecase, attendanceUsecase, os.Getenv("JWT_SECRET"))

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}

func applyMigrations(db *sql.DB) error {
	// Read and execute schema.sql
	schemaFile, err := os.Open("sql/schema.sql")
	if err != nil {
		return err
	}
	defer schemaFile.Close()

	schemaSQL, err := io.ReadAll(schemaFile)
	if err != nil {
		return err
	}
	_, err = db.Exec(string(schemaSQL))
	if err != nil {
		return err
	}

	return nil
}

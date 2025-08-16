# Employee Attendance System

The Employee Attendance System is a RESTful API built with **Go**, **Echo**, and **PostgreSQL** to manage employee registration, authentication, and attendance tracking.  
It supports **clock-in and clock-out functionality with geolocation**, ensuring one attendance record per employee per day.

## Features

- Employee Registration: Register employees with full name, email, and password.
- Authentication: Login with email and password to obtain a JWT token.
- Attendance Tracking: Record clock-in and clock-out with geolocation.
- One Row per Day: Ensures a single attendance record per employee per day.
- Error Handling: Standardized JSON responses for success and error cases.
- Database: PostgreSQL with stored procedures (no ORM).

## Setup Instructions

### 1. Clone the Repository
```bash
git clone <repository-url>
cd attendance-service
```

### 2. Install Dependencies
```bash
go mod tidy
```

### 3. Env Example
```bash
DB_URL=postgres://postgres:postgres@localhost:5432/attendance_service?sslmode=disable 
JWT_SECRET=secretcode
PORT=8084
```

### 4. Run Application
```bash
go run main.go
```
### API endpoints
- POST /auth/register : Register new employee
- POST /auth/login : Login and obtain JWT token
- POST /attendance : Clock-in or Clock-out (requires JWT)


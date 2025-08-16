-- ======================== Employees table ========================
CREATE TABLE IF NOT EXISTS employees (
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    photo_url VARCHAR(255),
    phone_number VARCHAR(20),
    address TEXT,
    date_of_birth DATE,
    position VARCHAR(100),
    department VARCHAR(100),
    hire_date DATE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for employees
CREATE INDEX IF NOT EXISTS idx_employees_email ON employees (email);
CREATE INDEX IF NOT EXISTS idx_employees_id ON employees (id);

-- ======================== Attendances table ========================
CREATE TABLE IF NOT EXISTS attendances (
    id SERIAL PRIMARY KEY,
    employee_id INTEGER NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    clock_in TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    clock_in_latitude DOUBLE PRECISION,
    clock_in_longitude DOUBLE PRECISION,
    clock_out TIMESTAMP,
    clock_out_latitude DOUBLE PRECISION,
    clock_out_longitude DOUBLE PRECISION
);

-- Indexes for attendances
CREATE UNIQUE INDEX IF NOT EXISTS unique_attendance_per_day
    ON attendances (employee_id, DATE(clock_in));

-- ======================== Function: register_employee ========================
CREATE OR REPLACE FUNCTION register_employee(
    p_full_name VARCHAR,
    p_email VARCHAR,
    p_password VARCHAR,
    p_photo_url VARCHAR,
    p_phone_number VARCHAR,
    p_address VARCHAR,
    p_date_of_birth DATE,
    p_position VARCHAR,
    p_department VARCHAR,
    p_hire_date DATE
) RETURNS INTEGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_employee_id INTEGER;
BEGIN
    INSERT INTO employees (
        full_name, email, password, photo_url, phone_number, 
        address, date_of_birth, position, department, hire_date
    )
    VALUES (
        p_full_name, p_email, p_password, p_photo_url, p_phone_number,
        p_address, p_date_of_birth, p_position, p_department, p_hire_date
    )
    RETURNING id INTO v_employee_id;

    RETURN v_employee_id;
END;
$$;

-- ======================== Function: record_attendance ========================
CREATE OR REPLACE FUNCTION record_attendance(
    p_employee_id INTEGER,
    p_type VARCHAR,
    p_latitude DOUBLE PRECISION,
    p_longitude DOUBLE PRECISION
)
RETURNS TABLE (
    attendance_id INTEGER,
    clock_in_ts TIMESTAMP,
    ci_lat DOUBLE PRECISION,
    ci_long DOUBLE PRECISION,
    clock_out_ts TIMESTAMP,
    co_lat DOUBLE PRECISION,
    co_long DOUBLE PRECISION
)
LANGUAGE plpgsql
AS $$
BEGIN
    IF p_type = 'CLOCK_IN' THEN
        RETURN QUERY
        INSERT INTO attendances (employee_id, clock_in_latitude, clock_in_longitude)
        VALUES (p_employee_id, p_latitude, p_longitude)
        RETURNING
            id AS attendance_id,
            clock_in AS clock_in_ts,
            clock_in_latitude AS ci_lat,
            clock_in_longitude AS ci_long,
            clock_out AS clock_out_ts,
            clock_out_latitude AS co_lat,
            clock_out_longitude AS co_long;

    ELSIF p_type = 'CLOCK_OUT' THEN
        RETURN QUERY
        UPDATE attendances a
        SET clock_out = CURRENT_TIMESTAMP,
            clock_out_latitude = p_latitude,
            clock_out_longitude = p_longitude
        WHERE a.employee_id = p_employee_id
          AND DATE(a.clock_in) = DATE(CURRENT_TIMESTAMP)
          AND a.clock_out IS NULL
        RETURNING
            a.id AS attendance_id,
            a.clock_in AS clock_in_ts,
            a.clock_in_latitude AS ci_lat,
            a.clock_in_longitude AS ci_long,
            a.clock_out AS clock_out_ts,
            a.clock_out_latitude AS co_lat,
            a.clock_out_longitude AS co_long;

    ELSE
        RAISE EXCEPTION 'Invalid attendance type: %', p_type;
    END IF;
END;
$$;
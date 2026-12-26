CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY,
    login TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    role TEXT NOT NULL CHECK(role IN ('mentor','employee')),
    salt BLOB NOT NULL,
    hash BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS assignments (
    employee_id INTEGER PRIMARY KEY REFERENCES users(id)
);
CREATE TABLE IF NOT EXISTS module_progress (
    employee_id INTEGER NOT NULL REFERENCES assignments(employee_id),
    module INTEGER NOT NULL CHECK(module BETWEEN 1 AND 3),
    last_score INTEGER CHECK(last_score BETWEEN 0 AND 5),
    PRIMARY KEY(employee_id, module)
);
CREATE TABLE IF NOT EXISTS final_attempts (
    employee_id INTEGER NOT NULL REFERENCES assignments(employee_id),
    attempt INTEGER NOT NULL CHECK(attempt BETWEEN 1 AND 3),
    submission TEXT NOT NULL,
    score INTEGER NOT NULL CHECK(score BETWEEN 0 AND 10),
    PRIMARY KEY(employee_id, attempt),
    UNIQUE(employee_id, submission)
);

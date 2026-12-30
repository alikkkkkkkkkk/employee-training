package store

import (
	"database/sql"
	"errors"

	"employee-training/internal/training"
)

var ErrEmployee = errors.New("unknown employee")

type Assignment struct {
	Employee User
	Assigned bool
	Passed   int
	Final    FinalResult
}

func (s *Store) Assign(employeeID int) error {
	return s.AssignCourse(employeeID, 1)
}

func (s *Store) AssignCourse(employeeID, courseID int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int
	err = tx.QueryRow(`SELECT id FROM users WHERE saas=0 AND id=? AND role='employee'`, employeeID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrEmployee
	}
	if err != nil {
		return err
	}
	if err := tx.QueryRow("SELECT id FROM courses WHERE id=?", courseID).Scan(&courseID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO assignments(employee_id,course_id) VALUES(?,?)
		ON CONFLICT(employee_id,course_id) DO NOTHING`, id, courseID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Employees() ([]Assignment, error) {
	rows, err := s.db.Query(`
		SELECT u.id, u.login, u.name, a.employee_id IS NOT NULL,
			(SELECT COUNT(*) FROM module_progress WHERE employee_id=u.id AND course_id=1 AND last_score>=?),
			COALESCE(f.attempts,0), f.first, f.best
		FROM users u LEFT JOIN assignments a ON a.employee_id=u.id AND a.course_id=1
		LEFT JOIN (
			SELECT employee_id, COUNT(*) AS attempts,
				MAX(CASE WHEN attempt=1 THEN score END) AS first, MAX(score) AS best
			FROM final_attempts WHERE course_id=1 GROUP BY employee_id
		) f ON f.employee_id=u.id
		WHERE u.saas=0 AND u.role='employee' ORDER BY u.id`, training.ModulePass)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var employees []Assignment
	for rows.Next() {
		var row Assignment
		err := rows.Scan(&row.Employee.ID, &row.Employee.Login, &row.Employee.Name, &row.Assigned, &row.Passed, &row.Final.Attempts, &row.Final.First, &row.Final.Best)
		if err != nil {
			return nil, err
		}
		employees = append(employees, row)
	}
	return employees, rows.Err()
}

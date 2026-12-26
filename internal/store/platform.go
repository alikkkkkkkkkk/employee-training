package store

import (
	"database/sql"
	"fmt"

	"employee-training/internal/training"
)

type demoEnrollment struct {
	login    string
	courseID int
	modules  []int
	exams    []int
}

// SeedPlatform prepares a separate demo database in one transaction. An existing
// enrollment always wins, even if the learner has not started yet.
func (s *Store) SeedPlatform() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := seedAccounts(tx, baseAccounts); err != nil {
		return err
	}
	accounts := []demoAccount{{"mentor2", "Максим Орлов", "mentor", "Mentor-demo-26"}}
	for i, name := range []string{
		"Алексей Смирнов", "Елена Морозова", "Павел Козлов", "Ольга Новикова", "Кирилл Фёдоров",
		"Софья Белова", "Тимур Лебедев", "Дарья Власова", "Никита Зайцев", "Полина Лукина",
	} {
		accounts = append(accounts, demoAccount{fmt.Sprintf("employee%d", i+3), name, "employee", "Employee-demo-26"})
	}
	if err := seedAccounts(tx, accounts); err != nil {
		return err
	}
	for _, course := range []training.Course{training.Damage, training.Inventory} {
		if err := insertCourse(tx, course); err != nil {
			return err
		}
	}
	for _, enrollment := range []demoEnrollment{
		{"employee2", 1, []int{5, 4, 5}, nil},
		{"employee2", 2, []int{4}, nil},
		{"employee2", 3, []int{5, 5, 4}, []int{7, 9}},
		{"employee3", 1, []int{4, 5, 5}, []int{9}},
		{"employee3", 3, []int{5, 3}, nil},
		{"employee4", 2, []int{4, 4, 4}, []int{6, 7, 8}},
		{"employee5", 1, []int{5, 4}, nil},
		{"employee5", 2, nil, nil},
		{"employee6", 3, []int{4, 4, 5}, []int{5, 7, 6}},
		{"employee7", 1, []int{3}, nil},
		{"employee8", 1, []int{5, 5, 5}, []int{10}},
		{"employee8", 2, []int{4, 5, 5}, []int{8}},
		{"employee9", 3, []int{4, 5}, nil},
		{"employee10", 2, []int{5, 5, 5}, []int{7}},
		{"employee11", 1, nil, nil},
		{"employee12", 3, []int{5, 5, 4}, []int{6, 8}},
	} {
		if err := seedEnrollment(tx, enrollment); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func seedEnrollment(tx *sql.Tx, e demoEnrollment) error {
	var employeeID int
	err := tx.QueryRow(`INSERT INTO assignments(employee_id,course_id)
		SELECT id, ? FROM users WHERE login=? AND role='employee'
		ON CONFLICT DO NOTHING RETURNING employee_id`, e.courseID, e.login).Scan(&employeeID)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	for i, score := range e.modules {
		if _, err := tx.Exec(`INSERT INTO module_progress(employee_id,course_id,module,last_score)
			VALUES(?,?,?,?)`, employeeID, e.courseID, i+1, score); err != nil {
			return err
		}
	}
	for i, score := range e.exams {
		if _, err := tx.Exec(`INSERT INTO final_attempts(employee_id,course_id,attempt,submission,score)
			VALUES(?,?,?,?,?)`, employeeID, e.courseID, i+1, fmt.Sprintf("demo-%d", i+1), score); err != nil {
			return err
		}
	}
	return nil
}

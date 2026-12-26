package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"employee-training/internal/training"
)

func insertCourse(tx *sql.Tx, course training.Course) error {
	result, err := tx.Exec(`INSERT INTO courses(id, title, description) VALUES(?,?,?)
		ON CONFLICT(id) DO NOTHING`, course.ID, course.Title, course.Description)
	if err != nil {
		return err
	}
	added, err := result.RowsAffected()
	if err != nil || added == 0 {
		return err
	}
	for i, m := range course.Modules {
		material, err := json.Marshal(m.Material)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO modules(course_id, number, title, material) VALUES(?,?,?,?)`,
			course.ID, i+1, m.Title, string(material)); err != nil {
			return err
		}
		if err := insertQuestions(tx, course.ID, i+1, m.Questions); err != nil {
			return err
		}
	}
	return insertQuestions(tx, course.ID, 0, course.Final)
}

func insertQuestions(tx *sql.Tx, courseID, quiz int, questions []training.Question) error {
	for i, q := range questions {
		options, err := json.Marshal(q.Options)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO questions(course_id, quiz, position, prompt, options, correct)
			VALUES(?,?,?,?,?,?)`, courseID, quiz, i+1, q.Text, string(options), q.Correct); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Courses() ([]training.Course, error) {
	rows, err := s.db.Query("SELECT id FROM courses ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// The catalog is immutable. Release the single SQLite connection before loading details.
	courses := make([]training.Course, 0, len(ids))
	for _, id := range ids {
		course, err := s.Course(id)
		if err != nil {
			return nil, err
		}
		courses = append(courses, course)
	}
	return courses, nil
}

func (s *Store) Course(id int) (training.Course, error) {
	c := training.Course{ID: id}
	if err := s.db.QueryRow("SELECT title, description FROM courses WHERE id=?", id).
		Scan(&c.Title, &c.Description); err != nil {
		return c, err
	}
	rows, err := s.db.Query("SELECT title, material FROM modules WHERE course_id=? ORDER BY number", id)
	if err != nil {
		return c, err
	}
	defer rows.Close()
	for rows.Next() {
		var m training.Module
		var material []byte
		if err := rows.Scan(&m.Title, &material); err != nil {
			return c, err
		}
		if err := json.Unmarshal(material, &m.Material); err != nil {
			return c, err
		}
		c.Modules = append(c.Modules, m)
	}
	if err := rows.Err(); err != nil {
		return c, err
	}
	if len(c.Modules) != len(training.Modules) {
		return c, fmt.Errorf("incomplete modules for course %d", id)
	}
	questions, err := s.db.Query(`SELECT quiz, prompt, options, correct FROM questions
		WHERE course_id=? ORDER BY quiz, position`, id)
	if err != nil {
		return c, err
	}
	defer questions.Close()
	for questions.Next() {
		var q training.Question
		var options []byte
		var quiz int
		if err := questions.Scan(&quiz, &q.Text, &options, &q.Correct); err != nil {
			return c, err
		}
		if err := json.Unmarshal(options, &q.Options); err != nil {
			return c, err
		}
		if quiz == 0 {
			c.Final = append(c.Final, q)
		} else {
			m := &c.Modules[quiz-1]
			m.Questions = append(m.Questions, q)
		}
	}
	if err := questions.Err(); err != nil {
		return c, err
	}
	for _, m := range c.Modules {
		if len(m.Questions) != 5 || len(c.Final) != 10 {
			return c, fmt.Errorf("incomplete questions for course %d", id)
		}
	}
	return c, nil
}

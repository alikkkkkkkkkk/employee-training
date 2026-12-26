package store

import (
	"database/sql"
	"errors"

	"employee-training/internal/training"
)

var (
	ErrFinalLimit = errors.New("final exam attempt limit reached")
	ErrCompleted  = errors.New("course already completed")
)

type FinalResult struct {
	Attempts    int
	First, Best sql.NullInt64
}

func (r FinalResult) Completed() bool {
	return r.Best.Valid && r.Best.Int64 >= training.FinalPass
}

func (r FinalResult) Exhausted() bool {
	return r.Attempts >= training.FinalLimit && !r.Completed()
}

func (p *Progress) loadFinal(tx *sql.Tx, employeeID, courseID int) error {
	rows, err := tx.Query(`SELECT score FROM final_attempts WHERE employee_id=? AND course_id=? ORDER BY attempt`,
		employeeID, courseID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var score int
		if err := rows.Scan(&score); err != nil {
			return err
		}
		p.Scores = append(p.Scores, score)
		if !p.Final.First.Valid {
			p.Final.First = sql.NullInt64{Int64: int64(score), Valid: true}
		}
		if !p.Final.Best.Valid || int64(score) > p.Final.Best.Int64 {
			p.Final.Best = sql.NullInt64{Int64: int64(score), Valid: true}
		}
	}
	p.Final.Attempts = len(p.Scores)
	return rows.Err()
}

func (s *Store) FinalScore(employeeID, courseID int, submission string) (int, error) {
	var score int
	err := s.db.QueryRow(`SELECT score FROM final_attempts WHERE employee_id=? AND course_id=? AND submission=?`,
		employeeID, courseID, submission).Scan(&score)
	return score, err
}

func (s *Store) RecordFinal(employeeID int, submission string, score int) error {
	return s.RecordFinalFor(employeeID, 1, submission, score)
}

func (s *Store) RecordFinalFor(employeeID, courseID int, submission string, score int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	p, err := loadProgress(tx, employeeID, courseID)
	if err != nil {
		return err
	}
	if !p.FinalOpen() {
		return ErrLocked
	}
	var recorded bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM final_attempts WHERE employee_id=? AND course_id=? AND submission=?)`,
		employeeID, courseID, submission).Scan(&recorded)
	if err != nil || recorded {
		return err
	}
	if p.Final.Completed() {
		return ErrCompleted
	}
	if p.Final.Exhausted() {
		return ErrFinalLimit
	}
	// Completion is derived from these immutable scores, so it changes in the same commit.
	if _, err := tx.Exec(`INSERT INTO final_attempts(employee_id,course_id,attempt,submission,score) VALUES(?,?,?,?,?)`,
		employeeID, courseID, p.Final.Attempts+1, submission, score); err != nil {
		return err
	}
	return tx.Commit()
}

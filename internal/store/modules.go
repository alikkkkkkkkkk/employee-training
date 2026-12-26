package store

import (
	"database/sql"
	"errors"

	"employee-training/internal/training"
)

var (
	ErrLocked = errors.New("training step is locked")
	ErrUnread = errors.New("material has not been confirmed")
)

type ModuleProgress struct {
	Number    int
	LastScore sql.NullInt64
}

func (p ModuleProgress) Passed() bool {
	return p.LastScore.Valid && p.LastScore.Int64 >= training.ModulePass
}

type Progress struct {
	Scores   []int
	Final    FinalResult
	Assigned bool
	Modules  []ModuleProgress
}

func (p Progress) Passed() int {
	count := 0
	for _, module := range p.Modules {
		if module.Passed() {
			count++
		}
	}
	return count
}

func (p Progress) FinalOpen() bool {
	return p.Assigned && p.Passed() == len(training.Modules)
}

func (p Progress) Module(number int) (ModuleProgress, bool) {
	for _, module := range p.Modules {
		if module.Number == number {
			return module, true
		}
	}
	return ModuleProgress{}, false
}

func (p Progress) Allows(number int) bool {
	return p.Assigned && number >= 1 && number <= len(training.Modules) && number <= p.Passed()+1
}

func (s *Store) Progress(employeeID int) (Progress, error) {
	return s.ProgressFor(employeeID, 1)
}

func (s *Store) ProgressFor(employeeID, courseID int) (Progress, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Progress{}, err
	}
	defer tx.Rollback()
	return loadProgress(tx, employeeID, courseID)
}

func loadProgress(db *sql.Tx, employeeID, courseID int) (Progress, error) {
	var p Progress
	err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM assignments WHERE employee_id=? AND course_id=?)`, employeeID, courseID).Scan(&p.Assigned)
	if err != nil || !p.Assigned {
		return p, err
	}
	rows, err := db.Query(`SELECT module,last_score FROM module_progress WHERE employee_id=? AND course_id=? ORDER BY module`, employeeID, courseID)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var module ModuleProgress
		if err := rows.Scan(&module.Number, &module.LastScore); err != nil {
			return p, err
		}
		p.Modules = append(p.Modules, module)
	}
	if err := rows.Err(); err != nil {
		return p, err
	}
	err = p.loadFinal(db, employeeID, courseID)
	return p, err
}

func (s *Store) ConfirmRead(employeeID, number int) error {
	return s.ConfirmReadFor(employeeID, 1, number)
}

func (s *Store) ConfirmReadFor(employeeID, courseID, number int) error {
	return s.updateModule(employeeID, courseID, number, func(tx *sql.Tx, _ bool) error {
		_, err := tx.Exec(`INSERT INTO module_progress(employee_id,course_id,module) VALUES(?,?,?)
			ON CONFLICT(employee_id,course_id,module) DO NOTHING`, employeeID, courseID, number)
		return err
	})
}

func (s *Store) RecordModule(employeeID, number, score int) error {
	return s.RecordModuleFor(employeeID, 1, number, score)
}

func (s *Store) RecordModuleFor(employeeID, courseID, number, score int) error {
	return s.updateModule(employeeID, courseID, number, func(tx *sql.Tx, read bool) error {
		if !read {
			return ErrUnread
		}
		_, err := tx.Exec(`UPDATE module_progress SET last_score=? WHERE employee_id=? AND course_id=? AND module=?`,
			score, employeeID, courseID, number)
		return err
	})
}

func (s *Store) updateModule(employeeID, courseID, number int, update func(*sql.Tx, bool) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	p, err := loadProgress(tx, employeeID, courseID)
	if err != nil {
		return err
	}
	if !p.Allows(number) {
		return ErrLocked
	}
	module, read := p.Module(number)
	if module.Passed() {
		return nil
	}
	if err := update(tx, read); err != nil {
		return err
	}
	return tx.Commit()
}

package store

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	"employee-training/internal/training"
)

//go:embed migrations/001_legacy.sql
var legacySchema string

//go:embed migrations/002_catalog.sql
var catalogSchema string

//go:embed migrations/004_workspace.sql
var workspaceSchema string

var ErrMigrationRequired = errors.New("обновите копию старой базы командой с флагами -migrate -db <путь>")

func Migrate(path string) error {
	s, err := open(path, true)
	if err != nil {
		return err
	}
	return s.Close()
}

// Schema changes and the corresponding version are committed together.
func prepareSchema(db *sql.DB, upgrade bool) error {
	migrations := []func(*sql.Tx) error{
		func(tx *sql.Tx) error { _, err := tx.Exec(legacySchema); return err },
		migrateCatalog,
		func(tx *sql.Tx) error { _, err := tx.Exec(documentSchema); return err },
		func(tx *sql.Tx) error { _, err := tx.Exec(workspaceSchema); return err },
		func(tx *sql.Tx) error { _, err := tx.Exec(studioSchema); return err },
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version < 0 || version > len(migrations) {
		return fmt.Errorf("unsupported database schema version %d", version)
	}
	if version == len(migrations) {
		return nil
	}
	var populated bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table')").Scan(&populated); err != nil {
		return err
	}
	if populated && !upgrade {
		return ErrMigrationRequired
	}
	for version < len(migrations) {
		if err := migrations[version](tx); err != nil {
			return fmt.Errorf("migration %d: %w", version+1, err)
		}
		version++
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func migrateCatalog(tx *sql.Tx) error {
	if _, err := tx.Exec(catalogSchema); err != nil {
		return err
	}
	if err := insertCourse(tx, training.Course{
		ID: 1, Title: "Приёмка товара",
		Description: "Сверьте поставку с накладной, проверьте упаковку и сообщите наставнику о расхождениях.",
		Modules:     training.Modules, Final: training.Final,
	}); err != nil {
		return err
	}
	_, err := tx.Exec(`
		INSERT INTO assignments SELECT employee_id, 1 FROM old_assignments;
		INSERT INTO module_progress SELECT employee_id, 1, module, last_score FROM old_module_progress;
		INSERT INTO final_attempts SELECT employee_id, 1, attempt, submission, score FROM old_final_attempts;
		DROP TABLE old_module_progress;
		DROP TABLE old_final_attempts;
		DROP TABLE old_assignments;
	`)
	return err
}

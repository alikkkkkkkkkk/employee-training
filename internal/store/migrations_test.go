package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"employee-training/internal/training"
)

func legacyDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(legacySchema + `
		INSERT INTO users VALUES(7,'legacy','Иван','employee',x'AB',x'CD');
		INSERT INTO users VALUES(8,'reader','Пётр','employee',x'AB',x'CD');
		INSERT INTO assignments VALUES(7),(8);
		INSERT INTO module_progress VALUES(7,1,4),(7,2,5),(7,3,4),(8,1,NULL);
		INSERT INTO final_attempts VALUES(7,1,'old-1',0),(7,2,'old-2',8);
	`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestLegacyUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	legacyDB(t, path)
	if _, err := Open(path); !errors.Is(err, ErrMigrationRequired) {
		t.Fatalf("opening an old file without -migrate: %v", err)
	}
	for range 2 {
		if err := Migrate(path); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := s.Course(1)
	if err != nil || !reflect.DeepEqual(c.Modules, training.Modules) || !reflect.DeepEqual(c.Final, training.Final) {
		t.Fatalf("original course changed after upgrade: %v", err)
	}
	p, err := s.Progress(7)
	if err != nil || !p.FinalOpen() || !p.Final.Completed() || !p.Final.First.Valid ||
		p.Final.First.Int64 != 0 || !reflect.DeepEqual(p.Scores, []int{0, 8}) {
		t.Fatalf("lost legacy history: %+v, %v", p, err)
	}
	if score, err := s.FinalScore(7, 1, "old-2"); err != nil || score != 8 {
		t.Fatalf("lost submission: %d, %v", score, err)
	}
	p, err = s.Progress(8)
	if err != nil || !p.Assigned || len(p.Modules) != 1 || p.Modules[0].LastScore.Valid {
		t.Fatalf("lost reading confirmation: %+v, %v", p, err)
	}
	if err := s.db.QueryRow("PRAGMA foreign_key_check").Scan(); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("foreign key violation: %v", err)
	}
}

func TestRollbackInvalidLegacyData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.db")
	db := legacyDB(t, path)
	if _, err := db.Exec("INSERT INTO assignments VALUES(999)"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(path); err == nil {
		t.Fatal("orphan assignment accepted")
	}
	var version, oldAttempts int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 0 {
		t.Fatalf("failed migration advanced version: %d, %v", version, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM final_attempts WHERE employee_id=7").Scan(&oldAttempts); err != nil || oldAttempts != 2 {
		t.Fatalf("rollback lost original rows: %d, %v", oldAttempts, err)
	}
}

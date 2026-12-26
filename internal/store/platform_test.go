package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"employee-training/internal/training"
)

func TestPlatformSeedAndIsolation(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "platform.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.SeedPlatform(); err != nil {
		t.Fatal(err)
	}
	employees, err := s.Employees()
	if err != nil || len(employees) != 12 {
		t.Fatalf("employees: %d, %v", len(employees), err)
	}
	if _, err := s.Login("mentor2", "Mentor-demo-26"); err != nil {
		t.Fatal(err)
	}
	courses, err := s.Courses()
	if err != nil || len(courses) != 3 || !reflect.DeepEqual(courses[1], training.Damage) ||
		!reflect.DeepEqual(courses[2], training.Inventory) {
		t.Fatalf("catalog failed to round-trip: %v", err)
	}
	id := employees[0].Employee.ID
	if err := s.AssignCourse(id, 99); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unknown course: %v", err)
	}
	for _, course := range courses {
		p, err := s.ProgressFor(id, course.ID)
		if err != nil || p.Assigned {
			t.Fatalf("first employee must start empty: %+v, %v", p, err)
		}
		if err := s.AssignCourse(id, course.ID); err != nil {
			t.Fatal(err)
		}
	}
	for module := 1; module <= 3; module++ {
		if err := s.ConfirmReadFor(id, 2, module); err != nil {
			t.Fatal(err)
		}
		if err := s.RecordModuleFor(id, 2, module, 4); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RecordFinalFor(id, 1, "same", 9); !errors.Is(err, ErrLocked) {
		t.Fatalf("progress from another course unlocked exam: %v", err)
	}
	for _, score := range []int{7, 10} {
		if err := s.RecordFinalFor(id, 2, "same", score); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AssignCourse(id, 2); err != nil {
		t.Fatal(err)
	}
	// A repeated seed must preserve both manual progress and partial demo enrollments.
	maria := employees[1].Employee.ID
	if err := s.RecordFinalFor(maria, 1, "manual", 8); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedPlatform(); err != nil {
		t.Fatal(err)
	}
	p, err := s.ProgressFor(id, 2)
	if err != nil || p.Passed() != 3 || !reflect.DeepEqual(p.Scores, []int{7}) {
		t.Fatalf("duplicate or reassignment changed original score: %+v, %v", p, err)
	}
	p, err = s.ProgressFor(id, 1)
	if err != nil || p.Passed() != 0 || p.Final.Attempts != 0 {
		t.Fatalf("unexpected progress in original course: %+v, %v", p, err)
	}
	p, err = s.ProgressFor(maria, 1)
	if err != nil || !reflect.DeepEqual(p.Scores, []int{8}) {
		t.Fatalf("demo seed overwrote user progress: %+v, %v", p, err)
	}
	p, err = s.ProgressFor(maria, 3)
	if err != nil || !reflect.DeepEqual(p.Scores, []int{7, 9}) {
		t.Fatalf("wrong scores for second enrollment: %+v, %v", p, err)
	}
}

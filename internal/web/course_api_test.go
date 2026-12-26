package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"employee-training/internal/store"
)

func readResult[T any](t *testing.T, data []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestPlatformHTTP(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "team.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SeedPlatform(); err != nil {
		t.Fatal(err)
	}
	handler := New(db)
	mentor, employee := newBrowser(t, handler), newBrowser(t, handler)
	mentor.apiSignIn("mentor", "Mentor-demo-26")
	user := employee.apiSignIn("employee", "Employee-demo-26")
	employee.call("GET", "/mentor/employees", nil, 403)
	employee.call("GET", "/mentor/employees/3", nil, 403)
	employee.call("POST", "/mentor/assignments", nil, 403)
	mentor.call("GET", "/courses/1/final", nil, 403)
	employee.call("GET", "/courses/1", nil, 403)
	if len(readResult[[]courseResponse](t, employee.call("GET", "/courses", nil, 200))) != 0 {
		t.Fatal("expected empty dashboard")
	}
	before := readResult[statistics](t, mentor.call("GET", "/mentor/stats", nil, 200))
	if before.Employees != 12 || before.Assignments != 16 || before.Completed != 6 || before.AverageScore == nil {
		t.Fatalf("invalid stats: %+v", before)
	}
	for _, id := range []int{1, 2, 1} {
		mentor.call("POST", "/mentor/assignments", map[string]int{"employeeId": user.ID, "courseId": id}, 204)
	}
	mentor.call("POST", "/mentor/assignments", map[string]int{"employeeId": user.ID, "courseId": 999}, 404)
	employee.call("GET", "/courses/1/final", nil, 403)
	employee.call("POST", "/courses/1/modules/2/read", nil, 403)
	for i, answers := range [][]int{{1, 0, 2, 1, 1}, {2, 0, 1, 1, 2}, {0, 1, 2, 0, 1}} {
		path := fmt.Sprintf("/courses/1/modules/%d", i+1)
		employee.call("POST", path+"/quiz", map[string]any{"answers": answers}, 403)
		employee.call("POST", path+"/read", nil, 204)
		data := employee.call("GET", path, nil, 200)
		if bytes.Contains(bytes.ToLower(data), []byte("correct")) || bytes.Contains(data, []byte("answer")) {
			t.Fatal("leaked answer key")
		}
		for _, invalid := range []any{[]int{1}, []int{3, 0, 1, 1, 2}, []any{nil, 1, 2, 1, 2}} {
			employee.call("POST", path+"/quiz", map[string]any{"answers": invalid}, 400)
		}
		employee.call("POST", path+"/quiz", map[string]any{"answers": answers}, 200)
	}
	independent := readResult[progressResponse](t, employee.call("GET", "/courses/2/progress", nil, 200))
	if independent.Passed != 0 || independent.FinalOpen {
		t.Fatal("cross-course progress")
	}
	const exam = "/courses/1/final"
	getToken := func() string {
		return readResult[struct{ Submission string }](t, employee.call("GET", exam, nil, 200)).Submission
	}
	answers := []int{1, 0, 2, 1, 0, 2, 1, 1, 0, 0}
	body := map[string]any{"submission": getToken(), "answers": answers}
	statuses := make(chan int, 2)
	for range 2 {
		go func() {
			status, _, err := employee.jsonCall("POST", exam, body)
			if err != nil {
				t.Error(err)
			}
			statuses <- status
		}()
	}
	for range 2 {
		if status := <-statuses; status != 200 {
			t.Fatalf("concurrent status %d", status)
		}
	}
	answers[7] = 0
	if readResult[struct{ Score int }](t, employee.call("POST", exam, body, 200)).Score != 7 {
		t.Fatal("duplicate response changed")
	}
	body["submission"] = getToken()
	employee.call("POST", exam, body, 200)
	mentor.call("POST", "/mentor/assignments", map[string]int{"employeeId": user.ID, "courseId": 1}, 204)
	row := readResult[employeeResponse](t, mentor.call("GET", fmt.Sprintf("/mentor/employees/%d", user.ID), nil, 200))
	if len(row.Courses) != 2 {
		t.Fatal("assignment count")
	}
	p := row.Courses[0].Progress
	if !p.Completed || len(p.Attempts) != 2 || *p.First != 7 || *p.Best != 8 {
		t.Fatalf("wrong history %+v", p)
	}
	after := readResult[statistics](t, mentor.call("GET", "/mentor/stats", nil, 200))
	if after.Assignments != before.Assignments+2 || after.Completed != before.Completed+1 {
		t.Fatal("dashboard mismatch")
	}
}

func TestSubmissionScope(t *testing.T) {
	s := session{signingKey: "first"}
	token := s.newSubmission(1)
	if _, ok := s.verifySubmission(2, token); ok {
		t.Fatal("token spans courses")
	}
	s.signingKey = "second"
	if _, ok := s.verifySubmission(1, token); ok {
		t.Fatal("token spans sessions")
	}
}

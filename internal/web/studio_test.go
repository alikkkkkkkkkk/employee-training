package web

import (
	"encoding/csv"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"employee-training/internal/store"
)

func TestStudioHTTPIsolationAndDemo(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "studio.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SeedSaaS(); err != nil {
		t.Fatal(err)
	}
	h := New(db)
	mentor, employee, other := newBrowser(t, h), newBrowser(t, h), newBrowser(t, h)
	mentor.apiSignIn("mentor@retail.test", "Potok-demo-26")
	employee.apiSignIn("employee1@retail.test", "Potok-demo-26")
	other.apiSignIn("mentor@tech.test", "Potok-demo-26")
	var courses []store.StudioCourse
	if err := json.Unmarshal(other.call("GET", "/studio/courses", nil, 200), &courses); err != nil || len(courses) != 4 || !courses[0].Editable {
		t.Fatalf("tech catalog: %v", err)
	}
	forbidden := "/studio/courses/" + strconv.Itoa(courses[0].ID) + "/publish"
	mentor.call("POST", forbidden, map[string]int{"revision": courses[0].Revision}, 404)
	employee.call("GET", "/studio/courses", nil, 403)
	employee.call("GET", "/studio/analytics", nil, 403)
	employee.call("GET", "/studio/export", nil, 403)
	employee.call("POST", "/studio/assignments", map[string]int{}, 403)
	var list []store.StudioAssignment
	if err := json.Unmarshal(employee.call("GET", "/studio/assignments", nil, 200), &list); err != nil || len(list) == 0 {
		t.Fatal("empty assignments", err)
	}
	found := false
	for _, a := range list {
		if a.Title != "Приёмка товара" {
			continue
		}
		found = true
		path := "/studio/assignments/" + strconv.Itoa(a.ID)
		raw := employee.call("GET", path, nil, 200)
		var data store.StudioStudy
		if err := json.Unmarshal(raw, &data); err != nil || len(data.Modules) == 0 || len(data.Modules[0].Quiz.Questions) == 0 {
			t.Fatal("missing quiz", err)
		}
		if strings.Contains(string(raw), "correct") || strings.Contains(string(raw), "explanation") || strings.Contains(string(raw), "Верный вариант") {
			t.Fatal("keys exposed")
		}
		employee.call("POST", path+"/quiz", map[string]any{"module": 1, "submission": data.Modules[0].Quiz.Submission, "answers": [][]any{{nil}}}, 400)
		mentor.call("GET", path, nil, 403)
	}
	if !found {
		t.Fatal("missing receipt course")
	}
	raw := mentor.call("GET", "/studio/export", nil, 200)
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(raw), "\ufeff"))).ReadAll()
	if err != nil || len(rows) < 2 || !strings.Contains(string(raw), "Приёмка товара") || strings.Contains(string(raw), "адаптация") || strings.Contains(string(raw), "code review") {
		t.Fatal("invalid export", err)
	}
}

func TestStudioCSV(t *testing.T) {
	for _, value := range []string{"=2+2", "   -2", "+X", "\tformula", "@A", "\n@X", "\ufeff＝x"} {
		if studioCell(value) != "'"+value {
			t.Errorf("unprotected %q", value)
		}
	}
	if studioCell("Склад, 1") != "Склад, 1" {
		t.Fatal("ordinary text changed")
	}
}

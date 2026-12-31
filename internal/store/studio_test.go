package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func studioFixture(t *testing.T) (*Store, User, User) {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "studio.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	_, err = s.db.Exec(`INSERT INTO organizations(name) VALUES('Retail'),('Tech');
 INSERT INTO users(login,name,role,saas,salt,hash)
 SELECT 'test'||value, 'User '||value,'employee',1,x'00',x'00' FROM json_each('[1,2,3,4,5,6]');
 INSERT INTO members(org,user_id,role) VALUES(2,1,'mentor'),(2,2,'employee'),(2,3,'employee'),(2,4,'mentor'),(2,5,'employee'),(3,6,'owner'),(3,2,'employee');
 INSERT INTO departments(org,name,description,lead) VALUES(2,'Retail','',1),(3,'Tech','',6);
 UPDATE members SET department=1 WHERE org=2 AND user_id IN (2,3);
 INSERT INTO documents(name,size,org,created_by) VALUES ('secret',1,3,6);`)
	if err != nil {
		t.Fatal(err)
	}
	return s, User{Org: 2, ID: 1, Role: "mentor"}, User{Org: 2, ID: 2, Role: "employee"}
}

func studioDraftFixture() StudioDraft {
	return StudioDraft{
		Title: "Новый курс", Color: "#aabbcc", Duration: 10,
		Modules: []StudioModule{
			{Title: "Введение", Lessons: []StudioLesson{{Title: "Цели", Content: "Список"}}},
			{Title: "Итоги", Lessons: []StudioLesson{{Title: "Итоги", Content: "Задание"}}},
		},
		Exam: StudioQuiz{Threshold: 75, Attempts: 2, Retry: true, ShowExplanations: true, Questions: []StudioQuestion{
			{Text: "Два ответа", Type: "multiple", Options: []string{"A", "B", "C"}, Correct: StudioChoices{0, 2}, Points: 3, Explanation: "AC"},
			{Text: "Один ответ", Type: "boolean", Options: []string{"Да", "Нет"}, Correct: StudioChoices{1}, Points: 1, Explanation: "Нет"},
		}},
	}
}

func studioPublish(t *testing.T, s *Store, u User, d StudioDraft) StudioCourse {
	t.Helper()
	c, err := s.ChangeStudioCourse(u, "save", 0, 0, d)
	if err != nil {
		t.Fatal(err)
	}
	c, err = s.ChangeStudioCourse(u, "publish", c.ID, c.Revision, StudioDraft{})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestStudioPublicationValidation(t *testing.T) {
	s, m, e := studioFixture(t)
	if _, err := s.ChangeStudioCourse(e, "save", 0, 0, StudioDraft{}); !errors.Is(err, ErrStudioDenied) {
		t.Fatal(err)
	}
	c, err := s.ChangeStudioCourse(m, "save", 0, 0, StudioDraft{})
	if err != nil || c.Draft.Modules == nil || c.Draft.Exam.Questions == nil {
		t.Fatal("blank draft", err)
	}
	var invalid StudioInvalid
	if _, err := s.ChangeStudioCourse(m, "publish", c.ID, c.Revision, StudioDraft{}); !errors.As(err, &invalid) {
		t.Fatal("published blank draft", err)
	}
	other := User{Org: 3, ID: 6, Role: "owner"}
	if _, err := s.ChangeStudioCourse(other, "save", c.ID, c.Revision, StudioDraft{}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("cross-org edit", err)
	}
	d := studioDraftFixture()
	d.Modules[0].Lessons[0].Documents = []int{1}
	if _, err := s.ChangeStudioCourse(m, "save", 0, 0, d); !errors.As(err, &invalid) {
		t.Fatal("foreign attachment", err)
	}
	for _, change := range []func(*StudioQuiz){
		func(q *StudioQuiz) { q.Questions[0].Correct = nil },
		func(q *StudioQuiz) { q.Questions[0].Correct = StudioChoices{0, 0} },
		func(q *StudioQuiz) { q.Questions[0].Correct = StudioChoices{-1} },
		func(q *StudioQuiz) { q.Questions[0].Text = "  " },
		func(q *StudioQuiz) { q.Questions[0].Options = []string{"a"} },
		func(q *StudioQuiz) { q.Questions[0].Options = []string{"A", "B", " a "} },
		func(q *StudioQuiz) { q.Questions[1].Options = append(q.Questions[1].Options, "C") },
		func(q *StudioQuiz) { q.Questions[0].Type = "single" },
		func(q *StudioQuiz) { q.Questions[0].Points = 0 },
		func(q *StudioQuiz) { q.Threshold = 101 },
		func(q *StudioQuiz) { q.Attempts = 0 },
	} {
		d := studioDraftFixture()
		change(&d.Exam)
		if d.validate() == nil {
			t.Errorf("accepted malformed test %+v", d.Exam)
		}
	}
}

func TestStudioVersionAndTenantIsolation(t *testing.T) {
	s, m, e := studioFixture(t)
	c := studioPublish(t, s, m, studioDraftFixture())
	peer := User{Org: m.Org, ID: 4, Role: "mentor"}
	list, err := s.StudioCourses(peer)
	if err != nil || len(list) != 1 || list[0].Editable || len(list[0].Draft.Modules) != 0 || len(list[0].Draft.Exam.Questions) != 0 {
		t.Fatal("mentor visibility", err)
	}
	if _, err := s.ChangeStudioCourse(peer, "duplicate", c.ID, c.Revision, StudioDraft{}); !errors.Is(err, ErrStudioDenied) {
		t.Fatal(err)
	}
	input := StudioRecipients{CourseID: c.ID, Department: 1, UserIDs: []int{2, 5}}
	if _, err := s.AssignStudio(m, input); !errors.Is(err, ErrStudioDenied) {
		t.Fatal("partial selection", err)
	}
	input.UserIDs = []int{2, 2}
	if n, err := s.AssignStudio(m, input); err != nil || n != 2 {
		t.Fatal("department union", n, err)
	}
	if n, err := s.AssignStudio(m, input); err != nil || n != 0 {
		t.Fatal("duplicate", n, err)
	}
	assignments, err := s.StudioAssignments(e)
	if err != nil || len(assignments) != 1 {
		t.Fatal("missing", err)
	}
	id := assignments[0].ID
	for _, stranger := range []User{{Org: 2, ID: 3, Role: "employee"}, {Org: 3, ID: e.ID, Role: "employee"}} {
		if _, err := s.StudioStudy(stranger, id, "s"); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("foreign assignment", err)
		}
		if err := s.ReadStudio(stranger, id, 1); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("foreign read", err)
		}
	}
	if err := s.ReadStudio(e, id, 2); !errors.Is(err, ErrLocked) {
		t.Fatal(err)
	}
	if _, err := s.GradeStudio(e, id, 0, "fake", nil, "s"); !errors.Is(err, ErrLocked) {
		t.Fatal(err)
	}
	if err := s.ReadStudio(e, id, 1); err != nil {
		t.Fatal(err)
	}
	d := c.Draft
	d.Title = "Вторая версия"
	d.Modules = d.Modules[:1]
	updated, err := s.ChangeStudioCourse(m, "save", c.ID, c.Revision, d)
	if err != nil || updated.PublishedTitle != c.Draft.Title {
		t.Fatal("draft changed version", err)
	}
	if _, err := s.ChangeStudioCourse(m, "publish", c.ID, c.Revision, d); !errors.Is(err, ErrStudioConflict) {
		t.Fatal("stale revision", err)
	}
	published, err := s.ChangeStudioCourse(m, "publish", c.ID, updated.Revision, d)
	if err != nil || published.Version != 2 {
		t.Fatal("version", err)
	}
	if _, err := s.db.Exec("UPDATE studio_versions SET content='{}'"); err == nil {
		t.Fatal("mutable version")
	}
	if n, err := s.AssignStudio(m, input); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	again, err := s.StudioAssignments(e)
	if err != nil || len(again) != 2 || again[0].Version != 2 || again[0].Passed != 0 || again[0].Total != 1 || again[1].Passed != 1 || again[1].Total != 2 || again[1].Version != 1 || again[1].Title != c.Draft.Title {
		t.Fatal(again, err)
	}
	copy, err := s.ChangeStudioCourse(m, "duplicate", c.ID, published.Revision, d)
	if err != nil || copy.ID == c.ID || copy.Status != "draft" || copy.Version != 0 {
		t.Fatal(copy, err)
	}
	if _, err := s.ChangeStudioCourse(m, "archive", c.ID, published.Revision, d); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AssignStudio(m, input); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	if err := s.ReadStudio(e, id, 2); err != nil {
		t.Fatal("archiving locked old assignments", err)
	}
}

func TestStudioGradingAndConcurrency(t *testing.T) {
	s, m, e := studioFixture(t)
	d := studioDraftFixture()
	d.Modules[0].Quiz = demoQuiz(StudioQuestion{Type: "single", Text: "Вопрос", Options: []string{"Да", "Нет"}, Correct: StudioChoices{1}, Points: 1})
	c := studioPublish(t, s, m, d)
	input := StudioRecipients{CourseID: c.ID, UserIDs: []int{e.ID}}
	if _, err := s.AssignStudio(m, input); err != nil {
		t.Fatal(err)
	}
	study := func() StudioStudy {
		state, err := s.StudioStudy(e, 1, "key")
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	if state := study(); len(state.Modules[1].Lessons) > 0 || len(state.Modules[0].Quiz.Questions) > 0 || state.Exam.Submission != "" {
		t.Fatal("locked data")
	}
	if _, err := s.GradeStudio(e, 1, 1, "invalid", nil, "key"); !errors.Is(err, ErrUnread) {
		t.Fatal(err)
	}
	if err := s.ReadStudio(e, 1, 1); err != nil {
		t.Fatal(err)
	}
	test := study().Modules[0].Quiz
	index := slices.Index(test.Questions[0].Options, "Нет")
	if result, err := s.GradeStudio(e, 1, 1, test.Submission, []StudioChoices{{index}}, "key"); err != nil || !result.Passed {
		t.Fatal(result, err)
	}
	if err := s.ReadStudio(e, 1, 2); err != nil {
		t.Fatal(err)
	}
	exam := study().Exam
	bad := []StudioChoices{{0, 0}, {1}}
	if _, err := s.GradeStudio(e, 1, 0, exam.Submission, bad, "key"); err == nil {
		t.Fatal("duplicate choices")
	}
	if _, err := s.GradeStudio(e, 1, 0, exam.Submission, nil, "other"); err == nil {
		t.Fatal("invalid token")
	}
	for _, attempt := range []struct {
		answers []StudioChoices
		score   int
	}{
		{[]StudioChoices{{0}, {1}}, 25},
		{[]StudioChoices{{2, 0}, {0}}, 75},
	} {
		token := study().Exam.Submission
		done := make(chan bool, 12)
		for range 12 {
			go func() {
				result, err := s.GradeStudio(e, 1, 0, token, attempt.answers, "key")
				done <- err == nil && result.Score == attempt.score && result.Passed == (attempt.score == 75) && slices.Equal(result.Explanations, []string{"AC", "Нет"})
			}()
		}
		for range 12 {
			if !<-done {
				t.Fatal("concurrent result changed")
			}
		}
	}
	state := study()
	if state.Assignment.Status != "completed" || !slices.Equal(state.Assignment.Scores, []int{25, 75}) || len(state.Exam.Questions) > 0 {
		t.Fatal(state)
	}
	if _, err := s.GradeStudio(e, 1, 0, "new", nil, "key"); !errors.Is(err, ErrStudioAttempts) {
		t.Fatal(err)
	}
	reply, err := s.GradeStudio(e, 1, 0, exam.Submission, nil, "key")
	if err != nil || reply.Score != 25 {
		t.Fatal("first submission not idempotent", reply, err)
	}
	report, err := s.StudioAnalytics(m)
	if err != nil || report.Employees != 2 || report.Completed != 1 || report.CompletionRate != 100 || report.AverageScore == nil || *report.AverageScore != 75 || report.ByDepartment[0].Progress != 100 {
		t.Fatal(report, err)
	}
}

func TestStudioDeadlineAndReminders(t *testing.T) {
	s, m, e := studioFixture(t)
	d := studioDraftFixture()
	d.Exam.Retry = false
	d.Exam.ShowExplanations = false
	c := studioPublish(t, s, m, d)
	input := StudioRecipients{CourseID: c.ID, Department: 1, Deadline: "2020-02-31"}
	if _, err := s.AssignStudio(m, input); err == nil {
		t.Fatal("invalid date")
	}
	input.Deadline = time.Now().UTC().AddDate(0, 0, 1).Format(time.DateOnly)
	if _, err := s.AssignStudio(m, input); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := s.Events(e); err != nil {
			t.Fatal(err)
		}
	}
	var reminders int
	if err := s.db.QueryRow("SELECT count(*) FROM notifications WHERE org=2 AND user_id=2 AND message LIKE 'Срок%'").Scan(&reminders); err != nil || reminders != 1 {
		t.Fatal("deadline reminder", reminders, err)
	}
	if _, err := s.db.Exec("UPDATE studio_assignments SET deadline=date('now','-1 day')"); err != nil {
		t.Fatal(err)
	}
	report, err := s.StudioAnalytics(m)
	if err != nil || report.Overdue != 2 || report.AverageScore != nil || report.Assignments != 2 {
		t.Fatal(report, err)
	}
	foreign, err := s.StudioAnalytics(User{ID: 6, Org: 3, Role: "owner"})
	if err != nil || foreign.Overdue != 0 || foreign.Published != 0 || foreign.Assignments != 0 || len(foreign.ByCourse) > 0 {
		t.Fatal(foreign, err)
	}
	items, err := s.StudioAssignments(e)
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	id := items[0].ID
	for _, n := range []int{1, 2} {
		if err := s.ReadStudio(e, id, n); err != nil {
			t.Fatal(err)
		}
	}
	state, err := s.StudioStudy(e, id, "k")
	if err != nil || state.Exam.Remaining != 1 {
		t.Fatal(state, err)
	}
	result, err := s.GradeStudio(e, id, 0, state.Exam.Submission, []StudioChoices{{0}, {0}}, "k")
	if err != nil || result.Passed || len(result.Explanations) > 0 {
		t.Fatal(result, err)
	}
	state, err = s.StudioStudy(e, id, "k")
	if err != nil || state.Assignment.Status != "exhausted" || state.Exam.Remaining != 0 {
		t.Fatal(state, err)
	}
	if _, err := s.db.Exec("UPDATE members SET active=0 WHERE org=2 AND user_id=2"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StudioAssignments(e); !errors.Is(err, ErrAccess) {
		t.Fatal("inactive employee retained access", err)
	}
}

func TestNoCompletionNoticeAfterTransfer(t *testing.T) {
	s, m, e := studioFixture(t)
	course := studioPublish(t, s, m, studioDraftFixture())
	if _, err := s.AssignStudio(m, StudioRecipients{CourseID: course.ID, UserIDs: []int{e.ID}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE members SET department=NULL WHERE org=2 AND user_id=2"); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		if err := s.ReadStudio(e, 1, i); err != nil {
			t.Fatal(err)
		}
	}
	study, err := s.StudioStudy(e, 1, "key")
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.GradeStudio(e, 1, 0, study.Exam.Submission, []StudioChoices{{0, 2}, {1}}, "key")
	if err != nil || !result.Passed {
		t.Fatal(result, err)
	}
	var count int
	if err = s.db.QueryRow("SELECT count(*) FROM notifications WHERE org=? AND user_id=? AND message LIKE '%завершил%'", m.Org, m.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

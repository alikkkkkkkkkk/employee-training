package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
	"unicode/utf8"
)

type StudioRecipients struct {
	CourseID   int    `json:"courseId"`
	UserIDs    []int  `json:"userIds"`
	Department int    `json:"department"`
	Assigned   string `json:"assigned"`
	Deadline   string `json:"deadline"`
	Required   bool   `json:"required"`
	Comment    string `json:"comment"`
}

type StudioAssignment struct {
	ID         int    `json:"id"`
	CourseID   int    `json:"courseId"`
	Version    int    `json:"version"`
	Title      string `json:"title"`
	UserID     int    `json:"userId"`
	Name       string `json:"name"`
	Department int    `json:"department"`
	Assigned   string `json:"assigned"`
	Deadline   string `json:"deadline"`
	Required   bool   `json:"required"`
	Comment    string `json:"comment"`
	Status     string `json:"status"`
	Passed     int    `json:"passed"`
	Total      int    `json:"total"`
	Scores     []int  `json:"scores"`
	Best       *int   `json:"best"`
	First      *int   `json:"first"`
}

type studioAttempt struct {
	Submission string
	Score      int
	Passed     bool
}

// Index zero contains the final exam. Modules use their one-based number.
type studioProgress struct {
	Read     []bool
	Attempts [][]studioAttempt
}

func emptyStudioProgress(d StudioDraft) studioProgress {
	return studioProgress{Read: make([]bool, len(d.Modules)+1), Attempts: make([][]studioAttempt, len(d.Modules)+1)}
}

func (p studioProgress) passed(d StudioDraft, n int) bool {
	if n > 0 && len(d.Modules[n-1].Quiz.Questions) == 0 {
		return p.Read[n]
	}
	attempts := p.Attempts[n]
	return len(attempts) > 0 && attempts[len(attempts)-1].Passed
}

func (q StudioQuiz) limit() int {
	if !q.Retry {
		return 1
	}
	return q.Attempts
}

func (p studioProgress) scores(n int) []int {
	scores := make([]int, len(p.Attempts[n]))
	for i, a := range p.Attempts[n] {
		scores[i] = a.Score
	}
	return scores
}

func (a *StudioAssignment) summarize(d StudioDraft, p studioProgress) {
	a.Title = d.Title
	a.Total = len(d.Modules)
	a.Scores = p.scores(0)
	for i, score := range a.Scores {
		if i == 0 {
			a.First = &a.Scores[0]
		}
		if a.Best == nil || score > *a.Best {
			a.Best = &a.Scores[i]
		}
	}
	a.Status = "assigned"
	for i, m := range d.Modules {
		n := i + 1
		if p.Read[n] {
			a.Status = "progress"
		}
		if p.passed(d, n) {
			a.Passed++
			continue
		}
		if len(m.Quiz.Questions) > 0 && len(p.Attempts[n]) >= m.Quiz.limit() {
			a.Status = "exhausted"
		}
		break
	}
	switch {
	case p.passed(d, 0):
		a.Status = "completed"
	case len(a.Scores) >= d.Exam.limit() || a.Status == "exhausted":
		a.Status = "exhausted"
	case a.Deadline != "" && a.Deadline < time.Now().UTC().Format(time.DateOnly):
		a.Status = "overdue"
	}
}

const learnerScope = `m.org=? AND (? IN ('owner','admin')
 OR (?='employee' AND m.user_id=?)
 OR (?='mentor' AND m.role='employee' AND (m.mentor=? OR m.department IN (
   SELECT id FROM departments WHERE org=? AND lead=? AND archived=0))))`

func scopeArgs(u User) []any { return []any{u.Org, u.Role, u.Role, u.ID, u.Role, u.ID, u.Org, u.ID} }

func (s *Store) AssignStudio(u User, input StudioRecipients) (int, error) {
	if u.Role == "employee" {
		return 0, ErrStudioDenied
	}
	today := time.Now().UTC().Format(time.DateOnly)
	if input.Assigned == "" {
		input.Assigned = today
	}
	if _, err := time.Parse(time.DateOnly, input.Assigned); err != nil || input.Assigned > today {
		return 0, StudioInvalid("Укажите дату назначения не позже сегодняшнего дня")
	}
	if input.Deadline != "" {
		if _, err := time.Parse(time.DateOnly, input.Deadline); err != nil || input.Deadline < today {
			return 0, StudioInvalid("Укажите дедлайн не раньше сегодняшнего дня")
		}
	}
	if utf8.RuneCountInString(input.Comment) > 2000 {
		return 0, StudioInvalid("Комментарий длиннее 2000 символов")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if err := authorize(tx, u); err != nil {
		return 0, err
	}
	var raw []byte
	var version int
	err = tx.QueryRow(`SELECT c.version,v.content FROM studio_courses c
 JOIN studio_versions v ON v.org=c.org AND v.course=c.id AND v.version=c.version
 WHERE c.org=? AND c.id=? AND c.status='published'`, u.Org, input.CourseID).Scan(&version, &raw)
	if err != nil {
		return 0, err
	}
	var d StudioDraft
	if err := json.Unmarshal(raw, &d); err != nil {
		return 0, err
	}
	if err := d.checkDocuments(tx, u.Org); err != nil {
		return 0, err
	}
	progress, err := json.Marshal(emptyStudioProgress(d))
	if err != nil {
		return 0, err
	}
	ids := map[int]bool{}
	for _, id := range input.UserIDs {
		var allowed bool
		err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM members m WHERE "+learnerScope+" AND m.user_id=? AND m.active=1 AND m.role='employee')", append(scopeArgs(u), id)...).Scan(&allowed)
		if err != nil {
			return 0, err
		}
		if !allowed {
			return 0, ErrStudioDenied
		}
		ids[id] = true
	}
	if input.Department != 0 {
		var allowed bool
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM departments WHERE org=? AND id=? AND archived=0 AND (?!='mentor' OR lead=?))`, u.Org, input.Department, u.Role, u.ID).Scan(&allowed)
		if err != nil {
			return 0, err
		}
		if !allowed {
			return 0, ErrStudioDenied
		}
		rows, err := tx.Query("SELECT user_id FROM members WHERE org=? AND department=? AND role='employee' AND active=1", u.Org, input.Department)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				return 0, err
			}
			ids[id] = true
		}
		if err := rows.Err(); err != nil {
			return 0, err
		}
	}
	if len(ids) == 0 {
		return 0, StudioInvalid("Выберите хотя бы одного действующего сотрудника")
	}
	created := 0
	for id := range ids {
		var assignmentID int
		err := tx.QueryRow(`INSERT INTO studio_assignments(org,course,version,learner,assigned_by,assigned,deadline,required,comment,progress)
 VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(org,learner,course,version) DO NOTHING RETURNING id`,
			u.Org, input.CourseID, version, id, u.ID, input.Assigned, input.Deadline, input.Required, input.Comment, string(progress)).Scan(&assignmentID)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return 0, err
		}
		if err := notify(tx, u.Org, id, fmt.Sprintf("Вам назначен курс «%s», версия %d", d.Title, version)); err != nil {
			return 0, err
		}
		if err := audit(tx, u, "Назначен курс", assignmentID); err != nil {
			return 0, err
		}
		created++
	}
	return created, tx.Commit()
}

type studioRecord struct {
	assignment StudioAssignment
	draft      StudioDraft
	progress   studioProgress
	assignedBy int
}

const assignmentQuery = `SELECT a.id,a.course,a.version,a.learner,u.name,coalesce(m.department,0),a.assigned,a.deadline,a.required,a.comment,a.assigned_by,v.content,a.progress
FROM studio_assignments a JOIN studio_versions v ON v.org=a.org AND v.course=a.course AND v.version=a.version
JOIN members m ON m.org=a.org AND m.user_id=a.learner JOIN users u ON u.id=a.learner WHERE ` + learnerScope

func readStudioRecord(row interface{ Scan(...any) error }) (studioRecord, error) {
	var r studioRecord
	a := &r.assignment
	var raw, progress []byte
	err := row.Scan(&a.ID, &a.CourseID, &a.Version, &a.UserID, &a.Name, &a.Department, &a.Assigned, &a.Deadline, &a.Required, &a.Comment, &r.assignedBy, &raw, &progress)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(raw, &r.draft); err != nil {
		return r, err
	}
	if err := json.Unmarshal(progress, &r.progress); err != nil {
		return r, err
	}
	if len(r.progress.Read) != len(r.draft.Modules)+1 || len(r.progress.Attempts) != len(r.progress.Read) {
		return r, fmt.Errorf("invalid progress for assignment %d", a.ID)
	}
	a.summarize(r.draft, r.progress)
	return r, nil
}

func (s *Store) StudioAssignments(u User) ([]StudioAssignment, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := authorize(tx, u); err != nil {
		return nil, err
	}
	return listStudioAssignments(tx, u)
}

func listStudioAssignments(tx *sql.Tx, u User) ([]StudioAssignment, error) {
	rows, err := tx.Query(assignmentQuery+" ORDER BY a.id DESC", scopeArgs(u)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []StudioAssignment{}
	for rows.Next() {
		record, err := readStudioRecord(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, record.assignment)
	}
	return list, rows.Err()
}

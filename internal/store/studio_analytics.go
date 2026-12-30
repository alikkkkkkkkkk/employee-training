package store

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
)

type DeptReport struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Assignments int    `json:"assignments"`
	Progress    int    `json:"progress"`
}

type CourseReport struct {
	ID             int    `json:"id"`
	Title          string `json:"title"`
	Assignments    int    `json:"assignments"`
	CompletionRate int    `json:"completionRate"`
}

type StudioAnalytics struct {
	Employees      int            `json:"employees"`
	Departments    int            `json:"departments"`
	Published      int            `json:"published"`
	Assignments    int            `json:"assignments"`
	Completed      int            `json:"completed"`
	CompletionRate int            `json:"completionRate"`
	AverageScore   *int           `json:"averageScore"`
	Overdue        int            `json:"overdue"`
	ByDepartment   []DeptReport   `json:"byDepartment"`
	ByCourse       []CourseReport `json:"byCourse"`
}

func percentage(part, total int) int {
	if total == 0 {
		return 0
	}
	return (part*100 + total/2) / total
}

func (s *Store) StudioAnalytics(u User) (StudioAnalytics, error) {
	report := StudioAnalytics{ByDepartment: []DeptReport{}, ByCourse: []CourseReport{}}
	if u.Role == "employee" {
		return report, ErrStudioDenied
	}
	tx, err := s.db.Begin()
	if err != nil {
		return report, err
	}
	defer tx.Rollback()
	if err := authorize(tx, u); err != nil {
		return report, err
	}
	err = tx.QueryRow("SELECT count(*) FROM members m WHERE "+learnerScope+" AND m.active=1 AND m.role='employee'", scopeArgs(u)...).Scan(&report.Employees)
	if err != nil {
		return report, err
	}
	err = tx.QueryRow("SELECT count(*) FROM studio_courses WHERE org=? AND status='published'", u.Org).Scan(&report.Published)
	if err != nil {
		return report, err
	}
	rows, err := tx.Query(`SELECT d.id,d.name FROM departments d WHERE d.org=? AND d.archived=0
 AND (?!='mentor' OR d.lead=? OR EXISTS(SELECT 1 FROM members m WHERE m.org=d.org AND m.department=d.id AND m.mentor=? AND m.role='employee'))
 ORDER BY d.name`, u.Org, u.Role, u.ID, u.ID)
	if err != nil {
		return report, err
	}
	defer rows.Close()
	for rows.Next() {
		var department DeptReport
		if err := rows.Scan(&department.ID, &department.Name); err != nil {
			return report, err
		}
		report.ByDepartment = append(report.ByDepartment, department)
	}
	if err := rows.Err(); err != nil {
		return report, err
	}
	report.Departments = len(report.ByDepartment)
	assignments, err := listStudioAssignments(tx, u)
	if err != nil {
		return report, err
	}
	report.aggregate(assignments)
	return report, nil
}

func (r *StudioAnalytics) aggregate(assignments []StudioAssignment) {
	r.Assignments = len(assignments)
	var totalScore, graded int
	courses := map[int]*CourseReport{}
	completed := map[int]int{}
	progress := map[int]float64{}
	counts := map[int]int{}
	for _, a := range assignments {
		course := courses[a.CourseID]
		if course == nil {
			course = &CourseReport{ID: a.CourseID, Title: a.Title}
			courses[a.CourseID] = course
		}
		course.Assignments++
		counts[a.Department]++
		progress[a.Department] += float64(a.Passed) / float64(a.Total)
		if a.Best != nil {
			totalScore += *a.Best
			graded++
		}
		switch a.Status {
		case "completed":
			r.Completed++
			completed[a.CourseID]++
		case "overdue":
			r.Overdue++
		}
	}
	if graded > 0 {
		mean := (totalScore + graded/2) / graded
		r.AverageScore = &mean
	}
	r.CompletionRate = percentage(r.Completed, r.Assignments)
	for i := range r.ByDepartment {
		d := &r.ByDepartment[i]
		d.Assignments = counts[d.ID]
		if d.Assignments > 0 {
			d.Progress = int(math.Round(progress[d.ID] * 100 / float64(d.Assignments)))
		}
	}
	for _, course := range courses {
		course.CompletionRate = percentage(completed[course.ID], course.Assignments)
		r.ByCourse = append(r.ByCourse, *course)
	}
	sort.Slice(r.ByCourse, func(i, j int) bool {
		a, b := r.ByCourse[i], r.ByCourse[j]
		if a.CompletionRate == b.CompletionRate {
			return a.ID < b.ID
		}
		return a.CompletionRate < b.CompletionRate
	})
}

// Called in the inbox transaction. No scheduled process is required.
func deadlineReminders(tx *sql.Tx, u User) error {
	if u.Role != "employee" {
		return nil
	}
	rows, err := tx.Query(assignmentQuery+` AND a.reminded=0 AND a.deadline BETWEEN date('now') AND date('now','+3 days')`, scopeArgs(u)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	var pending []StudioAssignment
	for rows.Next() {
		record, err := readStudioRecord(rows)
		if err != nil {
			return err
		}
		a := record.assignment
		if a.Status == "progress" || a.Status == "assigned" {
			pending = append(pending, a)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, a := range pending {
		if _, err := tx.Exec("UPDATE studio_assignments SET reminded=1 WHERE org=? AND learner=? AND id=?", u.Org, u.ID, a.ID); err != nil {
			return err
		}
		if err := notify(tx, u.Org, u.ID, fmt.Sprintf("Срок прохождения курса «%s» — %s", a.Title, a.Deadline)); err != nil {
			return err
		}
	}
	return nil
}

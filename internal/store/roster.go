package store

// Learner groups all assignments for an employee, including employees without courses.
type Learner struct {
	User    User
	Courses map[int]Progress
}

// Roster reads a consistent snapshot even if a test is submitted during the report.
// An ID of zero requests the whole team.
func (s *Store) Roster(id int) ([]Learner, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT u.id,u.name,u.login,coalesce(a.course_id,0)
 FROM users u LEFT JOIN assignments a ON u.id=a.employee_id
 WHERE u.saas=0 AND u.role='employee' AND (?=0 OR u.id=?) ORDER BY u.id,a.course_id`, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var learners []Learner
	for rows.Next() {
		u := User{Role: "employee"}
		var courseID int
		if err := rows.Scan(&u.ID, &u.Name, &u.Login, &courseID); err != nil {
			return nil, err
		}
		if len(learners) == 0 || learners[len(learners)-1].User.ID != u.ID {
			learners = append(learners, Learner{User: u, Courses: make(map[int]Progress)})
		}
		if courseID != 0 {
			learners[len(learners)-1].Courses[courseID] = Progress{}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, learner := range learners {
		for courseID := range learner.Courses {
			p, err := loadProgress(tx, learner.User.ID, courseID)
			if err != nil {
				return nil, err
			}
			learner.Courses[courseID] = p
		}
	}
	return learners, nil
}

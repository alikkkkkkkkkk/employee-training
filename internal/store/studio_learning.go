package store

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
)

type StudyQuestion struct {
	Type    string   `json:"type"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
	Points  int      `json:"points"`
}
type StudyQuiz struct {
	Threshold  int             `json:"threshold"`
	Attempts   int             `json:"attempts"`
	Remaining  int             `json:"remaining"`
	Submission string          `json:"submission"`
	Questions  []StudyQuestion `json:"questions"`
}
type StudyModule struct {
	Title   string         `json:"title"`
	Lessons []StudioLesson `json:"lessons"`
	Open    bool           `json:"open"`
	Passed  bool           `json:"passed"`
	Read    bool           `json:"read"`
	Scores  []int          `json:"scores"`
	Quiz    StudyQuiz      `json:"quiz"`
}
type StudioStudy struct {
	Assignment StudioAssignment `json:"assignment"`
	Modules    []StudyModule    `json:"modules"`
	Exam       StudyQuiz        `json:"exam"`
}

type StudioResult struct {
	Score        int      `json:"score"`
	Passed       bool     `json:"passed"`
	Explanations []string `json:"explanations"`
}

func learnerRecord(tx *sql.Tx, u User, id int) (studioRecord, error) {
	if u.Role != "employee" {
		return studioRecord{}, ErrStudioDenied
	}
	if err := authorize(tx, u); err != nil {
		return studioRecord{}, err
	}
	return readStudioRecord(tx.QueryRow(assignmentQuery+" AND a.id=?", append(scopeArgs(u), id)...))
}

func (r studioRecord) token(key string, module int) string {
	mac := hmac.New(sha256.New, []byte(key))
	fmt.Fprintf(mac, "studio/%d/%d/%d/%d", r.assignment.UserID, r.assignment.ID, module, len(r.progress.Attempts[module]))
	return hex.EncodeToString(mac.Sum(nil))
}

// A token always produces the same display order on GET and POST.
// Remap the answer keys alongside the options, only in this private copy.
func (q StudioQuiz) ordered(token string) []StudioQuestion {
	hash := sha256.Sum256([]byte(token))
	rng := rand.New(rand.NewPCG(binary.BigEndian.Uint64(hash[:8]), binary.BigEndian.Uint64(hash[8:16])))
	questions := slices.Clone(q.Questions)
	if q.ShuffleQuestions {
		rng.Shuffle(len(questions), func(i, j int) { questions[i], questions[j] = questions[j], questions[i] })
	}
	if q.ShuffleOptions {
		for i, src := range questions {
			dst := &questions[i]
			dst.Correct = nil
			dst.Options = make([]string, len(src.Options))
			for j, k := range rng.Perm(len(src.Options)) {
				dst.Options[j] = src.Options[k]
				if slices.Contains(src.Correct, k) {
					dst.Correct = append(dst.Correct, j)
				}
			}
		}
	}
	return questions
}

func (r studioRecord) test(q StudioQuiz, n int, open bool, key string) StudyQuiz {
	test := StudyQuiz{Questions: []StudyQuestion{}}
	if len(q.Questions) == 0 {
		return test
	}
	test.Threshold = q.Threshold
	test.Attempts = q.limit()
	test.Remaining = test.Attempts - len(r.progress.Attempts[n])
	if !open || test.Remaining <= 0 || r.progress.passed(r.draft, n) {
		return test
	}
	test.Submission = r.token(key, n)
	for _, question := range q.ordered(test.Submission) {
		test.Questions = append(test.Questions, StudyQuestion{question.Type, question.Text, question.Options, question.Points})
	}
	return test
}

func (s *Store) StudioStudy(u User, id int, key string) (StudioStudy, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return StudioStudy{}, err
	}
	defer tx.Rollback()
	r, err := learnerRecord(tx, u, id)
	if err != nil {
		return StudioStudy{}, err
	}
	study := StudioStudy{Assignment: r.assignment}
	for i, m := range r.draft.Modules {
		n := i + 1
		item := StudyModule{Title: m.Title, Lessons: []StudioLesson{}, Open: i <= r.assignment.Passed, Passed: r.progress.passed(r.draft, n), Read: r.progress.Read[n], Scores: r.progress.scores(n)}
		if item.Open {
			item.Lessons = m.Lessons
		}
		item.Quiz = r.test(m.Quiz, n, item.Open && item.Read, key)
		study.Modules = append(study.Modules, item)
	}
	study.Exam = r.test(r.draft.Exam, 0, r.assignment.Passed == r.assignment.Total, key)
	return study, nil
}

func (r studioRecord) persist(tx *sql.Tx, u User) error {
	progress, err := json.Marshal(r.progress)
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE studio_assignments SET progress=? WHERE org=? AND id=? AND learner=?", string(progress), u.Org, r.assignment.ID, u.ID)
	return err
}

func (s *Store) ReadStudio(u User, id, module int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	r, err := learnerRecord(tx, u, id)
	if err != nil {
		return err
	}
	if module < 1 || module > r.assignment.Total || module > r.assignment.Passed+1 {
		return ErrLocked
	}
	if r.progress.Read[module] {
		return nil
	}
	r.progress.Read[module] = true
	if err := r.persist(tx, u); err != nil {
		return err
	}
	return tx.Commit()
}

func (q StudioQuiz) grade(token string, answers []StudioChoices) (studioAttempt, error) {
	invalid := StudioInvalid("Проверьте ответы на все вопросы")
	var earned, total int
	if len(answers) != len(q.Questions) || len(answers) == 0 {
		return studioAttempt{}, invalid
	}
	for i, question := range q.ordered(token) {
		choices := answers[i]
		if !validChoices(choices, len(question.Options)) || question.Type != "multiple" && len(choices) != 1 {
			return studioAttempt{}, invalid
		}
		total += question.Points
		// Both sets are unique, so matching cardinality and membership suffice.
		if len(choices) == len(question.Correct) && !slices.ContainsFunc(choices, func(choice int) bool { return !slices.Contains(question.Correct, choice) }) {
			earned += question.Points
		}
	}
	score := earned * 100 / total
	return studioAttempt{token, score, score >= q.Threshold}, nil
}

func (q StudioQuiz) result(a studioAttempt) StudioResult {
	result := StudioResult{a.Score, a.Passed, []string{}}
	if q.ShowExplanations {
		for _, question := range q.ordered(a.Submission) {
			result.Explanations = append(result.Explanations, question.Explanation)
		}
	}
	return result
}

func (s *Store) GradeStudio(u User, id, module int, token string, answers []StudioChoices, key string) (StudioResult, error) {
	var empty StudioResult
	tx, err := s.db.Begin()
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	r, err := learnerRecord(tx, u, id)
	if err != nil {
		return empty, err
	}
	if module < 0 || module > r.assignment.Total {
		return empty, ErrLocked
	}
	q := r.draft.Exam
	if module != 0 {
		q = r.draft.Modules[module-1].Quiz
	}
	attempts := r.progress.Attempts[module]
	for _, a := range attempts {
		if a.Submission == token && token != "" {
			return q.result(a), nil
		}
	}
	if module == 0 && r.assignment.Passed != r.assignment.Total || module > r.assignment.Passed+1 || len(q.Questions) == 0 {
		return empty, ErrLocked
	}
	if module != 0 && !r.progress.Read[module] {
		return empty, ErrUnread
	}
	if r.progress.passed(r.draft, module) || len(attempts) >= q.limit() {
		return empty, ErrStudioAttempts
	}
	if !hmac.Equal([]byte(token), []byte(r.token(key, module))) {
		return empty, StudioInvalid("Попытка устарела. Обновите страницу")
	}
	attempt, err := q.grade(token, answers)
	if err != nil {
		return empty, err
	}
	r.progress.Attempts[module] = append(attempts, attempt)
	if err := r.persist(tx, u); err != nil {
		return empty, err
	}
	if module == 0 && attempt.Passed {
		if err := notify(tx, u.Org, u.ID, fmt.Sprintf("Вы завершили курс «%s» с результатом %d%%", r.draft.Title, attempt.Score)); err != nil {
			return empty, err
		}
		// Re-evaluate the assigner's scope after a department or role change.
		if _, err := tx.Exec(`INSERT INTO notifications(org,user_id,message)
 SELECT a.org,a.user_id,? FROM members a JOIN members m ON m.org=a.org
 WHERE a.org=? AND a.user_id=? AND a.active AND m.user_id=?
 AND (a.role IN ('owner','admin') OR (a.role='mentor' AND (m.mentor=a.user_id OR m.department IN
 (SELECT id FROM departments WHERE org=a.org AND lead=a.user_id AND NOT archived))))`,
			fmt.Sprintf("%s завершил(а) курс «%s»", r.assignment.Name, r.draft.Title), u.Org, r.assignedBy, u.ID); err != nil {
			return empty, err
		}
		if err := audit(tx, u, "Обучение завершено", id); err != nil {
			return empty, err
		}
	}
	return q.result(attempt), tx.Commit()
}

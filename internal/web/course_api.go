package web

import (
	"database/sql"
	"net/http"
	"strconv"

	"employee-training/internal/store"
	"employee-training/internal/training"
)

type progressResponse struct {
	Passed    int    `json:"passed"`
	Total     int    `json:"total"`
	Completed bool   `json:"completed"`
	Attempts  []int  `json:"attempts"`
	First     *int64 `json:"first"`
	Best      *int64 `json:"best"`
	Remaining int    `json:"remaining"`
	FinalOpen bool   `json:"finalOpen"`
}
type moduleResponse struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Open   bool   `json:"open"`
	Read   bool   `json:"read"`
	Passed bool   `json:"passed"`
	Score  *int64 `json:"score"`
}
type courseResponse struct {
	ID          int               `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Modules     []moduleResponse  `json:"modules"`
	Progress    *progressResponse `json:"progress"`
}

func (a *app) learningRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/courses", a.api("legacy", a.listCourses))
	mux.HandleFunc("GET /api/v1/courses/{course}", a.api("legacy", a.showCourse))
	mux.HandleFunc("GET /api/v1/courses/{course}/progress", a.api("employee", a.showProgress))
	mux.HandleFunc("GET /api/v1/courses/{course}/modules/{number}", a.api("employee", a.showModule))
	mux.HandleFunc("POST /api/v1/courses/{course}/modules/{number}/read", a.api("employee", a.readModule))
	mux.HandleFunc("POST /api/v1/courses/{course}/modules/{number}/quiz", a.api("employee", a.gradeModule))
	mux.HandleFunc("GET /api/v1/courses/{course}/final", a.api("employee", a.showFinal))
	mux.HandleFunc("POST /api/v1/courses/{course}/final", a.api("employee", a.gradeFinal))
}

func numberParam(w http.ResponseWriter, r *http.Request, key string) int {
	value, err := strconv.Atoi(r.PathValue(key))
	if err != nil || value < 1 {
		apiError(w, 400, "Некорректный номер")
		return 0
	}
	return value
}

func optionalScore(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func progressData(p store.Progress, total int) *progressResponse {
	scores := append([]int{}, p.Scores...)
	return &progressResponse{
		Passed: p.Passed(), Total: total, Completed: p.Final.Completed(), Attempts: scores,
		First: optionalScore(p.Final.First), Best: optionalScore(p.Final.Best),
		Remaining: training.FinalLimit - p.Final.Attempts, FinalOpen: p.FinalOpen(),
	}
}

func courseData(c training.Course, p store.Progress) courseResponse {
	result := courseResponse{ID: c.ID, Title: c.Title, Description: c.Description}
	if p.Assigned {
		result.Progress = progressData(p, len(c.Modules))
	}
	for i, m := range c.Modules {
		number := i + 1
		step, read := p.Module(number)
		result.Modules = append(result.Modules, moduleResponse{
			Number: number, Title: m.Title, Open: p.Allows(number), Read: read, Passed: step.Passed(), Score: optionalScore(step.LastScore),
		})
	}
	return result
}

// Employee ID zero selects the mentor's catalog without any personal results.
func (a *app) coursesFor(catalog []training.Course, employeeID int) ([]courseResponse, error) {
	result := make([]courseResponse, 0, len(catalog))
	for _, course := range catalog {
		var p store.Progress
		if employeeID != 0 {
			var err error
			p, err = a.store.ProgressFor(employeeID, course.ID)
			if err != nil {
				return nil, err
			}
			if !p.Assigned {
				continue
			}
		}
		result = append(result, courseData(course, p))
	}
	return result, nil
}

func (a *app) listCourses(w http.ResponseWriter, r *http.Request, s session) {
	catalog, err := a.store.Courses()
	if err != nil {
		apiFailure(w, err)
		return
	}
	employeeID := s.user.ID
	if s.user.Role == "mentor" {
		employeeID = 0
	}
	result, err := a.coursesFor(catalog, employeeID)
	if err != nil {
		apiFailure(w, err)
		return
	}
	jsonResponse(w, 200, result)
}

type courseState struct {
	course   training.Course
	progress store.Progress
}

func (a *app) loadCourse(w http.ResponseWriter, r *http.Request, s session) *courseState {
	id := numberParam(w, r, "course")
	if id == 0 {
		return nil
	}
	c, err := a.store.Course(id)
	if err != nil {
		apiFailure(w, err)
		return nil
	}
	state := &courseState{course: c}
	if s.user.Role == "employee" {
		state.progress, err = a.store.ProgressFor(s.user.ID, id)
		if err != nil {
			apiFailure(w, err)
			return nil
		}
		if !state.progress.Assigned {
			apiError(w, 403, "Курс вам не назначен")
			return nil
		}
	}
	return state
}

func (a *app) showCourse(w http.ResponseWriter, r *http.Request, s session) {
	if state := a.loadCourse(w, r, s); state != nil {
		jsonResponse(w, 200, courseData(state.course, state.progress))
	}
}
func (a *app) showProgress(w http.ResponseWriter, r *http.Request, s session) {
	if state := a.loadCourse(w, r, s); state != nil {
		jsonResponse(w, 200, progressData(state.progress, len(state.course.Modules)))
	}
}

func (a *app) loadModule(w http.ResponseWriter, r *http.Request, s session) (*courseState, int) {
	state := a.loadCourse(w, r, s)
	if state == nil {
		return nil, 0
	}
	number := numberParam(w, r, "number")
	if number == 0 {
		return nil, 0
	}
	if number > len(state.course.Modules) {
		apiError(w, 404, "Модуль не найден")
		return nil, 0
	}
	if !state.progress.Allows(number) {
		apiFailure(w, store.ErrLocked)
		return nil, 0
	}
	return state, number
}

type publicQuestion struct {
	Text    string    `json:"text"`
	Options [3]string `json:"options"`
}

func publicQuestions(questions []training.Question) []publicQuestion {
	result := make([]publicQuestion, len(questions))
	for i, q := range questions {
		result[i] = publicQuestion{q.Text, q.Options}
	}
	return result
}

func (a *app) showModule(w http.ResponseWriter, r *http.Request, s session) {
	state, n := a.loadModule(w, r, s)
	if state == nil {
		return
	}
	m := state.course.Modules[n-1]
	summary := courseData(state.course, state.progress).Modules[n-1]
	var questions []training.Question
	if summary.Read && !summary.Passed {
		questions = m.Questions
	}
	jsonResponse(w, 200, struct {
		moduleResponse
		Material  []string         `json:"material"`
		Questions []publicQuestion `json:"questions"`
	}{summary, m.Material, publicQuestions(questions)})
}

func (a *app) readModule(w http.ResponseWriter, r *http.Request, s session) {
	state, n := a.loadModule(w, r, s)
	if state == nil {
		return
	}
	if err := a.store.ConfirmReadFor(s.user.ID, state.course.ID, n); err != nil {
		apiFailure(w, err)
		return
	}
	w.WriteHeader(204)
}

// A null answer must not silently become option zero during JSON decoding.
func scoreAnswers(w http.ResponseWriter, questions []training.Question, answers []*int) (int, bool) {
	values := make([]int, len(answers))
	for i, answer := range answers {
		if answer == nil {
			apiError(w, 400, "Ответьте на все вопросы")
			return 0, false
		}
		values[i] = *answer
	}
	score, err := training.Score(questions, values)
	if err != nil {
		apiError(w, 400, err.Error())
		return 0, false
	}
	return score, true
}

func (a *app) gradeModule(w http.ResponseWriter, r *http.Request, s session) {
	state, n := a.loadModule(w, r, s)
	if state == nil {
		return
	}
	var input struct{ Answers []*int }
	if !decodeJSON(w, r, &input) {
		return
	}
	score, ok := scoreAnswers(w, state.course.Modules[n-1].Questions, input.Answers)
	if !ok {
		return
	}
	if err := a.store.RecordModuleFor(s.user.ID, state.course.ID, n, score); err != nil {
		apiFailure(w, err)
		return
	}
	saved, err := a.store.ProgressFor(s.user.ID, state.course.ID)
	if err != nil {
		apiFailure(w, err)
		return
	}
	step, _ := saved.Module(n)
	jsonResponse(w, 200, map[string]any{"score": step.LastScore.Int64, "passed": step.Passed()})
}

func (a *app) showFinal(w http.ResponseWriter, r *http.Request, s session) {
	state := a.loadCourse(w, r, s)
	if state == nil {
		return
	}
	p := state.progress
	if !p.FinalOpen() {
		apiFailure(w, store.ErrLocked)
		return
	}
	var questions []training.Question
	var submission string
	if !p.Final.Completed() && !p.Final.Exhausted() {
		questions = state.course.Final
		submission = s.newSubmission(state.course.ID)
	}
	jsonResponse(w, 200, map[string]any{"progress": progressData(p, len(state.course.Modules)), "submission": submission, "questions": publicQuestions(questions)})
}

func (a *app) gradeFinal(w http.ResponseWriter, r *http.Request, s session) {
	state := a.loadCourse(w, r, s)
	if state == nil {
		return
	}
	if !state.progress.FinalOpen() {
		apiFailure(w, store.ErrLocked)
		return
	}
	var input struct {
		Submission string
		Answers    []*int
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	nonce, ok := s.verifySubmission(state.course.ID, input.Submission)
	if !ok {
		apiError(w, 400, "Обновите форму экзамена")
		return
	}
	score, ok := scoreAnswers(w, state.course.Final, input.Answers)
	if !ok {
		return
	}
	if err := a.store.RecordFinalFor(s.user.ID, state.course.ID, nonce, score); err != nil {
		apiFailure(w, err)
		return
	}
	saved, err := a.store.FinalScore(s.user.ID, state.course.ID, nonce)
	if err != nil {
		apiFailure(w, err)
		return
	}
	jsonResponse(w, 200, map[string]any{"score": saved, "passed": saved >= training.FinalPass})
}

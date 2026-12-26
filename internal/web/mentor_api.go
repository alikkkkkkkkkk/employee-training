package web

import (
	"math"
	"net/http"

	"employee-training/internal/store"
)

func (a *app) mentorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/mentor/employees", a.api("mentor", a.roster))
	mux.HandleFunc("GET /api/v1/mentor/employees/{id}", a.api("mentor", a.roster))
	mux.HandleFunc("POST /api/v1/mentor/assignments", a.api("mentor", a.assignCourse))
	mux.HandleFunc("GET /api/v1/mentor/stats", a.api("mentor", a.stats))
}

type employeeResponse struct {
	userResponse
	Courses []courseResponse `json:"courses"`
}

func (a *app) roster(w http.ResponseWriter, r *http.Request, _ session) {
	id := 0
	if r.PathValue("id") != "" {
		id = numberParam(w, r, "id")
		if id == 0 {
			return
		}
	}
	team, err := a.store.Roster(id)
	if err != nil {
		apiFailure(w, err)
		return
	}
	if id != 0 && len(team) == 0 {
		apiFailure(w, store.ErrEmployee)
		return
	}
	catalog, err := a.store.Courses()
	if err != nil {
		apiFailure(w, err)
		return
	}
	employees := make([]employeeResponse, 0, len(team))
	for _, learner := range team {
		row := employeeResponse{profile(learner.User), []courseResponse{}}
		for _, c := range catalog {
			if p, assigned := learner.Courses[c.ID]; assigned {
				row.Courses = append(row.Courses, courseData(c, p))
			}
		}
		employees = append(employees, row)
	}
	if id != 0 {
		jsonResponse(w, 200, employees[0])
		return
	}
	jsonResponse(w, 200, employees)
}

func (a *app) assignCourse(w http.ResponseWriter, r *http.Request, _ session) {
	var request struct {
		EmployeeID int `json:"employeeId"`
		CourseID   int `json:"courseId"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.EmployeeID <= 0 || request.CourseID <= 0 {
		apiError(w, 400, "Выберите сотрудника и курс")
		return
	}
	if err := a.store.AssignCourse(request.EmployeeID, request.CourseID); err != nil {
		apiFailure(w, err)
		return
	}
	w.WriteHeader(204)
}

type statistics struct {
	Employees       int      `json:"employees"`
	Assignments     int      `json:"assignments"`
	AverageProgress float64  `json:"averageProgress"`
	Completed       int      `json:"completed"`
	AverageScore    *float64 `json:"averageScore"`
}

func (a *app) stats(w http.ResponseWriter, r *http.Request, _ session) {
	team, err := a.store.Roster(0)
	if err != nil {
		apiFailure(w, err)
		return
	}
	catalog, err := a.store.Courses()
	if err != nil {
		apiFailure(w, err)
		return
	}
	result := statistics{Employees: len(team)}
	var progress, sum float64
	var graded int
	for _, learner := range team {
		for _, course := range catalog {
			p, assigned := learner.Courses[course.ID]
			if !assigned {
				continue
			}
			result.Assignments++
			progress += float64(p.Passed()) / float64(len(course.Modules))
			if p.Final.Completed() {
				result.Completed++
			}
			if p.Final.Best.Valid {
				graded++
				sum += float64(p.Final.Best.Int64)
			}
		}
	}
	if graded > 0 {
		average := math.Round(sum*10/float64(graded)) / 10
		result.AverageScore = &average
	}
	if result.Assignments > 0 {
		result.AverageProgress = math.Round(progress * 100 / float64(result.Assignments))
	}
	jsonResponse(w, 200, result)
}

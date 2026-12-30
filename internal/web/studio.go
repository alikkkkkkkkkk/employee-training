package web

import (
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"employee-training/internal/store"
)

func (a *app) studioRoutes(mux *http.ServeMux) {
	register := func(method, path string, handler func(http.ResponseWriter, *http.Request, session)) {
		mux.HandleFunc(method+" /api/v1/studio/"+path, a.api("workspace", handler))
	}
	register("GET", "courses", func(w http.ResponseWriter, r *http.Request, s session) {
		data, err := a.store.StudioCourses(s.user)
		studioReply(w, data, err)
	})
	register("POST", "courses", func(w http.ResponseWriter, r *http.Request, s session) {
		var body struct {
			ID, Revision int
			Draft        *store.StudioDraft
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Draft == nil {
			apiFailure(w, store.ErrFields)
			return
		}
		data, err := a.store.ChangeStudioCourse(s.user, "save", body.ID, body.Revision, *body.Draft)
		studioReply(w, data, err)
	})
	for _, action := range []string{"publish", "archive", "duplicate"} {
		register("POST", "courses/{id}/"+action, func(w http.ResponseWriter, r *http.Request, s session) {
			id := numberParam(w, r, "id")
			var body struct{ Revision int }
			if id == 0 || !decodeJSON(w, r, &body) {
				return
			}
			data, err := a.store.ChangeStudioCourse(s.user, action, id, body.Revision, store.StudioDraft{})
			studioReply(w, data, err)
		})
	}
	register("GET", "assignments", func(w http.ResponseWriter, r *http.Request, s session) {
		data, err := a.store.StudioAssignments(s.user)
		studioReply(w, data, err)
	})
	register("POST", "assignments", func(w http.ResponseWriter, r *http.Request, s session) {
		var body store.StudioRecipients
		if !decodeJSON(w, r, &body) {
			return
		}
		count, err := a.store.AssignStudio(s.user, body)
		studioReply(w, map[string]int{"created": count}, err)
	})
	register("GET", "assignments/{id}", func(w http.ResponseWriter, r *http.Request, s session) {
		id := numberParam(w, r, "id")
		if id == 0 {
			return
		}
		data, err := a.store.StudioStudy(s.user, id, s.signingKey)
		studioReply(w, data, err)
	})
	register("POST", "assignments/{id}/read", func(w http.ResponseWriter, r *http.Request, s session) {
		id := numberParam(w, r, "id")
		var body struct{ Module int }
		if id == 0 || !decodeJSON(w, r, &body) {
			return
		}
		studioReply(w, nil, a.store.ReadStudio(s.user, id, body.Module))
	})
	register("POST", "assignments/{id}/quiz", func(w http.ResponseWriter, r *http.Request, s session) {
		id := numberParam(w, r, "id")
		var body struct {
			Module     *int
			Submission string
			Answers    []store.StudioChoices
		}
		if id == 0 || !decodeJSON(w, r, &body) {
			return
		}
		if body.Module == nil || body.Submission == "" {
			apiFailure(w, store.ErrFields)
			return
		}
		data, err := a.store.GradeStudio(s.user, id, *body.Module, body.Submission, body.Answers, s.signingKey)
		studioReply(w, data, err)
	})
	register("GET", "analytics", func(w http.ResponseWriter, r *http.Request, s session) {
		data, err := a.store.StudioAnalytics(s.user)
		studioReply(w, data, err)
	})
	register("GET", "export", a.studioExport)
}

func studioReply(w http.ResponseWriter, data any, err error) {
	var invalid store.StudioInvalid
	switch {
	case errors.As(err, &invalid):
		apiError(w, 400, err.Error())
	case errors.Is(err, store.ErrStudioDenied):
		apiError(w, 403, err.Error())
	case errors.Is(err, store.ErrStudioConflict), errors.Is(err, store.ErrStudioAttempts):
		apiError(w, 409, err.Error())
	case err != nil:
		apiFailure(w, err)
	case data == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		jsonResponse(w, 200, data)
	}
}

// CSV quoting alone does not stop spreadsheets evaluating formula cells.
func studioCell(value string) string {
	trimmed := strings.TrimLeftFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) })
	if strings.ContainsAny(value[:len(value)-len(trimmed)], "\t\n\r") || strings.IndexAny(trimmed, "=+-@＝＋－＠") == 0 {
		return "'" + value
	}
	return value
}

func (a *app) studioExport(w http.ResponseWriter, r *http.Request, s session) {
	if s.user.Role == "employee" {
		apiFailure(w, store.ErrAccess)
		return
	}
	list, err := a.store.StudioAssignments(s.user)
	if err != nil {
		apiFailure(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="results.csv"`)
	w.Write([]byte("\ufeff"))
	writer := csv.NewWriter(w)
	writer.UseCRLF = true
	defer writer.Flush()
	writer.Write([]string{"Назначение", "ID сотрудника", "Сотрудник", "ID отдела", "Курс", "Версия", "Дата назначения", "Дедлайн", "Обязательный", "Статус", "Модулей пройдено", "Модулей всего", "Попыток экзамена", "Первый результат, %", "Лучший результат, %", "Комментарий"})
	status := map[string]string{"assigned": "Назначен", "progress": "В процессе", "overdue": "Просрочен", "completed": "Завершён", "exhausted": "Попытки исчерпаны"}
	score := func(value *int) string {
		if value == nil {
			return ""
		}
		return strconv.Itoa(*value)
	}
	for _, item := range list {
		required := "Нет"
		if item.Required {
			required = "Да"
		}
		if err := writer.Write([]string{
			strconv.Itoa(item.ID), strconv.Itoa(item.UserID), studioCell(item.Name), strconv.Itoa(item.Department),
			studioCell(item.Title), strconv.Itoa(item.Version), item.Assigned, item.Deadline, required, status[item.Status],
			strconv.Itoa(item.Passed), strconv.Itoa(item.Total), strconv.Itoa(len(item.Scores)), score(item.First), score(item.Best), studioCell(item.Comment),
		}); err != nil {
			return
		}
	}
}

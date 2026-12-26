package web

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"

	"employee-training/internal/store"
)

func (a *app) apiRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/me", a.me)
	mux.HandleFunc("POST /api/v1/login", a.api("", a.apiLogin))
	mux.HandleFunc("POST /api/v1/logout", a.api("user", a.apiLogout))
	a.documentRoutes(mux)
	a.learningRoutes(mux)
	a.mentorRoutes(mux)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern == "" {
			probe := r.Clone(r.Context())
			for _, method := range []string{"GET", "POST", "DELETE"} {
				probe.Method = method
				if _, match := mux.Handler(probe); match != "" {
					w.Header().Add("Allow", method)
					if method == "GET" {
						w.Header().Add("Allow", "HEAD")
					}
				}
			}
			if w.Header().Get("Allow") != "" {
				apiError(w, 405, "Метод запроса не поддерживается")
			} else {
				apiError(w, 404, "Адрес не найден")
			}
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func jsonResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Print(err)
	}
}

func apiError(w http.ResponseWriter, status int, message string) {
	code := strings.ToLower(strings.ReplaceAll(http.StatusText(status), " ", "_"))
	jsonResponse(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func apiFailure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrEmployee), errors.Is(err, sql.ErrNoRows):
		apiError(w, 404, "Запись не найдена")
	case errors.Is(err, store.ErrLocked):
		apiError(w, 403, "Этот шаг пока закрыт")
	case errors.Is(err, store.ErrUnread):
		apiError(w, 403, "Подтвердите прочтение материала")
	case errors.Is(err, store.ErrFinalLimit):
		apiError(w, 409, "Все три попытки использованы")
	case errors.Is(err, store.ErrCompleted):
		apiError(w, 409, "Курс уже завершён")
	default:
		log.Print(err)
		apiError(w, 500, "Ошибка приложения")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dest any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		apiError(w, 415, "Требуется формат JSON")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(dest)
	if err == nil {
		if err = decoder.Decode(new(any)); errors.Is(err, io.EOF) {
			return true
		}
	}
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		apiError(w, 413, "Запрос слишком большой")
	} else {
		apiError(w, 400, "Проверьте поля запроса")
	}
	return false
}

// An empty role permits the anonymous login form. "user" accepts both signed-in roles.
func (a *app) api(role string, next func(http.ResponseWriter, *http.Request, session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := a.current(r)
		if role != "" && s.user.ID == 0 {
			apiError(w, 401, "Войдите в систему")
			return
		}
		if role != "" && role != "user" && s.user.Role != role {
			apiError(w, 403, "Доступ запрещён")
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			if s.csrf == "" || subtle.ConstantTimeCompare([]byte(s.csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
				apiError(w, 403, "Сессия формы устарела. Обновите страницу.")
				return
			}
		}
		next(w, r, s)
	}
}

type userResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Login string `json:"login"`
	Role  string `json:"role"`
}

func profile(u store.User) userResponse { return userResponse{u.ID, u.Name, u.Login, u.Role} }

func sendSession(w http.ResponseWriter, s session) {
	var user *userResponse
	if s.user.ID != 0 {
		u := profile(s.user)
		user = &u
	}
	jsonResponse(w, 200, map[string]any{"csrf": s.csrf, "user": user})
}

func (a *app) me(w http.ResponseWriter, r *http.Request) {
	s := a.current(r)
	if s.id == "" {
		s = a.start(w, r, s, store.User{})
	}
	sendSession(w, s)
}

func (a *app) apiLogin(w http.ResponseWriter, r *http.Request, s session) {
	var body struct{ Login, Password string }
	if !decodeJSON(w, r, &body) {
		return
	}
	body.Login = strings.TrimSpace(body.Login)
	if body.Login == "" || body.Password == "" {
		apiError(w, 400, "Укажите логин и пароль")
		return
	}
	user, err := a.store.Login(body.Login, body.Password)
	if errors.Is(err, store.ErrLogin) {
		apiError(w, 401, "Проверьте логин и пароль")
		return
	}
	if err != nil {
		apiFailure(w, err)
		return
	}
	sendSession(w, a.start(w, r, s, user))
}

func (a *app) apiLogout(w http.ResponseWriter, r *http.Request, s session) {
	a.endSession(w, r, s)
	w.WriteHeader(204)
}

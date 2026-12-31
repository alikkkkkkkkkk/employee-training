package web

import (
	"net"
	"net/http"
	"time"

	"employee-training/internal/store"
)

type loginWindow struct {
	until time.Time
	count int
}

func (a *app) allowLogin(r *http.Request) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for k, v := range a.attempts {
		if !now.Before(v.until) {
			delete(a.attempts, k)
		}
	}
	v := a.attempts[host]
	if v.count >= 30 {
		return false
	}
	if v.count == 0 {
		v.until = now.Add(time.Minute)
	}
	v.count++
	a.attempts[host] = v
	return true
}

func allowed(u store.User, role string) bool {
	switch role {
	case "", "user":
		return true
	case "account":
		return u.SaaS
	case "workspace":
		return u.SaaS && u.Org > 1
	case "library":
		return !u.SaaS || u.Org > 1
	case "librarian":
		return u.Role == "mentor" || u.Role == "owner" || u.Role == "admin"
	case "legacy":
		return !u.SaaS
	default:
		return !u.SaaS && u.Role == role
	}
}

func (a *app) activate(w http.ResponseWriter, r *http.Request, s session, u store.User, initial bool) {
	u, _, err := a.store.Refresh(u, initial)
	if err != nil {
		apiFailure(w, err)
		return
	}
	a.sendSession(w, a.start(w, r, s, u))
}

func (a *app) accountRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/register", a.api("", func(w http.ResponseWriter, r *http.Request, s session) {
		var b struct{ Email, Name, Password string }
		if !decodeJSON(w, r, &b) {
			return
		}
		if !a.allowLogin(r) {
			apiError(w, 429, "Повторите через минуту")
			return
		}
		u, err := a.store.Register(b.Email, b.Name, b.Password)
		if err != nil {
			apiFailure(w, err)
			return
		}
		a.activate(w, r, s, u, false)
	}))
	for _, path := range []string{"organizations", "organization", "switch", "accept", "profile"} {
		mux.HandleFunc("POST /api/v1/"+path, a.api("account", func(w http.ResponseWriter, r *http.Request, s session) {
			u := s.user
			var err error
			switch path {
			case "switch":
				var b struct{ ID int }
				if !decodeJSON(w, r, &b) {
					return
				}
				if b.ID <= 1 {
					apiFailure(w, store.ErrAccess)
					return
				}
				u.Org = b.ID
			case "accept":
				var b struct{ Token string }
				if !decodeJSON(w, r, &b) {
					return
				}
				u, err = a.store.Accept(u, b.Token)
			case "profile":
				var b struct{ Name, Password, NewPassword string }
				if !decodeJSON(w, r, &b) {
					return
				}
				if b.NewPassword != "" && !a.allowLogin(r) {
					apiError(w, 429, "Повторите через минуту")
					return
				}
				u, err = a.store.EditProfile(u, b.Name, b.Password, b.NewPassword)
			default:
				var b struct{ Name, Description, Logo string }
				if !decodeJSON(w, r, &b) {
					return
				}
				u, err = a.store.Organization(u, b.Name, b.Description, b.Logo, path == "organizations")
			}
			if err != nil {
				apiFailure(w, err)
				return
			}
			if path == "organization" {
				w.WriteHeader(204)
				return
			}
			a.activate(w, r, s, u, false)
		}))
	}
}

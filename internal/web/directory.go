package web

import (
	"net/http"
	"slices"

	"employee-training/internal/store"
)

func (a *app) directoryRoutes(mux *http.ServeMux) {
	for path, read := range map[string]func(store.User) (map[string]any, error){"directory": a.store.Directory, "events": a.store.Events} {
		mux.HandleFunc("GET /api/v1/"+path, a.api("workspace", func(w http.ResponseWriter, _ *http.Request, s session) {
			data, err := read(s.user)
			if err != nil {
				apiFailure(w, err)
				return
			}
			jsonResponse(w, 200, data)
		}))
	}
	for _, path := range []string{"members", "departments", "invite", "revoke", "read", "transfer"} {
		mux.HandleFunc("POST /api/v1/"+path, a.api("workspace", func(w http.ResponseWriter, r *http.Request, s session) {
			var err error
			switch path {
			case "members":
				var b store.MemberEdit
				if !decodeJSON(w, r, &b) {
					return
				}
				err = a.store.Members(s.user, b)
				if err == nil && b.Active != nil && !*b.Active {
					a.mu.Lock()
					for key, other := range a.sessions {
						if other.user.Org == s.user.Org && slices.Contains(b.IDs, other.user.ID) {
							delete(a.sessions, key)
						}
					}
					a.mu.Unlock()
				}
			case "departments":
				var b store.DepartmentEdit
				if !decodeJSON(w, r, &b) {
					return
				}
				err = a.store.Department(s.user, b)
			case "invite":
				var b store.Invite
				if !decodeJSON(w, r, &b) {
					return
				}
				var token string
				token, err = a.store.Invite(s.user, b)
				if err == nil {
					jsonResponse(w, 200, map[string]string{"token": token})
					return
				}
			default:
				var b struct{ ID int }
				if !decodeJSON(w, r, &b) {
					return
				}
				cmd := map[string]func(store.User, int) error{"revoke": a.store.Revoke, "read": a.store.Read, "transfer": a.store.Transfer}
				err = cmd[path](s.user, b.ID)
			}
			if err != nil {
				apiFailure(w, err)
				return
			}
			w.WriteHeader(204)
		}))
	}
}

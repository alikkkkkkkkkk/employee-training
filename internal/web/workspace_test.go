package web

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"employee-training/internal/store"
)

func TestOrganizationBoundary(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := New(db)
	type body = map[string]any
	register := func(email string) *browser {
		b := newBrowser(t, h)
		b.sessionData("/me", nil)
		b.sessionData("/register", body{"name": "Иван Петров", "email": email, "password": "password-123"})
		b.call("GET", "/documents", nil, 403)
		return b
	}
	a, b, c := register("a@example.org"), register("b@example.org"), register("c@example.org")
	org := body{"name": "Первая"}
	if a.sessionData("/organizations", org).Role != "owner" {
		t.Fatal("owner")
	}
	c.sessionData("/organizations", body{"name": "Вторая"})
	c.call("POST", "/switch", body{"id": 2}, 403)
	a.call("POST", "/departments", body{"name": "Продажи"}, 204)
	a.call("GET", "/courses", nil, 403)
	a.request("/mentor", nil, 403)
	c.call("POST", "/departments", body{"id": 1, "name": "X"}, 404)
	invite := body{"email": "b@example.org", "department": 1, "role": "employee"}
	c.call("POST", "/invite", invite, 400)
	var token map[string]string
	if err = json.Unmarshal(a.call("POST", "/invite", invite, 200), &token); err != nil {
		t.Fatal(err)
	}
	c.call("POST", "/accept", token, 400)
	member := b.sessionData("/accept", token)
	if member.Role != "employee" {
		t.Fatal(member)
	}
	b.call("POST", "/accept", token, 400)
	b.call("GET", "/directory", nil, 403)
	b.call("POST", "/members", body{"ids": []int{member.ID}, "role": "admin"}, 403)
	a.call("POST", "/members", body{"ids": []int{member.ID, 3}, "role": "mentor"}, 404)
	if b.sessionData("/me", nil).Role != "employee" {
		t.Fatal("partial bulk change")
	}
	a.call("POST", "/members", body{"ids": []int{member.ID}, "role": "mentor"}, 204)
	b.call("GET", "/directory", nil, 200)
	a.upload("secret.txt", []byte("Конфиденциальная инструкция"), 201)
	b.call("GET", "/documents/1", nil, 200)
	for _, path := range []string{"/documents", "/search?q=инструкция", "/directory", "/events"} {
		if raw := string(c.call("GET", path, nil, 200)); strings.Contains(raw, "b@example.org") || strings.Contains(raw, "Продажи") || strings.Contains(raw, "secret.txt") || strings.Contains(raw, "Приглашение") {
			t.Fatal(path)
		}
	}
	if string(c.call("GET", "/search?q=инструкция", nil, 200)) != "[]\n" {
		t.Fatal("FTS leaked")
	}
	c.call("GET", "/documents/1", nil, 404)
	c.call("DELETE", "/documents/1", nil, 404)
	a.call("POST", "/transfer", body{"id": 3}, 404)
	a.call("POST", "/members", body{"ids": []int{1}, "active": false}, 403)
	a.call("POST", "/members", body{"ids": []int{member.ID}, "active": false}, 204)
	b.call("GET", "/documents", nil, 401)
	a.call("POST", "/members", body{"ids": []int{member.ID}, "active": true}, 204)
	b.call("GET", "/documents", nil, 401)
	a.call("POST", "/transfer", body{"id": member.ID}, 204)
	if a.sessionData("/me", nil).Role != "admin" {
		t.Fatal("owner transfer failed")
	}
	a.call("POST", "/transfer", body{"id": 1}, 403)
	a.call("POST", "/invite", body{"email": "other@example.org", "role": "admin"}, 403)
	a.sessionData("/organizations", body{"name": "Третья"})
	a.call("GET", "/documents/1", nil, 404)
	if a.sessionData("/switch", body{"id": 2}).Role != "admin" {
		t.Fatal("role not restored")
	}
	old := newBrowser(t, h)
	old.apiSignIn("a@example.org", "password-123")
	a.sessionData("/profile", body{"name": "Антон Петров", "password": "password-123", "newPassword": "changed-password"})
	old.call("GET", "/documents", nil, 401)
}

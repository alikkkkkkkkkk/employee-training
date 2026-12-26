package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"testing"
)

func (b *browser) jsonCall(method, path string, body any) (int, []byte, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	if body == nil {
		data = nil
	}
	req, err := http.NewRequest(method, b.base+"/api/v1"+path, bytes.NewReader(data))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", b.csrf)
	resp, err := b.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return resp.StatusCode, raw, err
}

func (b *browser) call(method, path string, body any, want int) []byte {
	b.t.Helper()
	status, raw, err := b.jsonCall(method, path, body)
	if err != nil || status != want {
		b.t.Fatalf("%s %s: %v status %d want %d: %s", method, path, err, status, want, raw)
	}
	if want >= 400 {
		var response struct {
			Error struct{ Code, Message string }
		}
		if json.Unmarshal(raw, &response) != nil || response.Error.Code == "" || response.Error.Message == "" {
			b.t.Fatalf("invalid error: %s", raw)
		}
	}
	return raw
}

func (b *browser) sessionData(path string, body any) *userResponse {
	b.t.Helper()
	method := "GET"
	if body != nil {
		method = "POST"
	}
	var result struct {
		User *userResponse
		CSRF string
	}
	raw := b.call(method, path, body, 200)
	if json.Unmarshal(raw, &result) != nil || result.CSRF == "" {
		b.t.Fatalf("invalid session response")
	}
	b.csrf = result.CSRF
	return result.User
}

func (b *browser) apiSignIn(login, password string) *userResponse {
	b.t.Helper()
	b.sessionData("/me", nil)
	before := b.csrf
	user := b.sessionData("/login", map[string]string{"login": login, "password": password})
	if user == nil || user.Login != login || before == b.csrf {
		b.t.Fatal("login or session rotation failed")
	}
	return user
}

func TestJSONSessions(t *testing.T) {
	db := openDemo(t, filepath.Join(t.TempDir(), "auth.db"))
	defer db.Close()
	b := newBrowser(t, New(db))
	b.call("POST", "/login", map[string]string{}, 403)
	b.call("POST", "/logout", nil, 401)
	b.call("GET", "/unknown", nil, 404)
	b.call("GET", "/login", nil, 405)
	if b.sessionData("/me", nil) != nil {
		t.Fatal("unexpected session")
	}
	b.call("POST", "/login", map[string]string{"login": "employee", "password": "bad"}, 401)
	b.call("POST", "/login", map[string]string{"role": "mentor"}, 400)
	u := b.apiSignIn("employee", "Employee-demo-26")
	if u.Role != "employee" || *b.sessionData("/me", nil) != *u {
		t.Fatal("session mismatch")
	}
	token := b.csrf
	b.csrf = "invalid"
	b.call("POST", "/logout", nil, 403)
	b.csrf = token
	b.call("POST", "/logout", nil, 204)
	if b.sessionData("/me", nil) != nil {
		t.Fatal("session survived logout")
	}
}

package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"employee-training/internal/documents"
)

func (b *browser) upload(name string, data []byte, want int) []byte {
	b.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		b.t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		b.t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		b.t.Fatal(err)
	}
	req, err := http.NewRequest("POST", b.base+"/api/v1/documents", &body)
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", b.csrf)
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != want || !json.Valid(raw) {
		b.t.Fatalf("upload: %v, got %d want %d: %s", err, resp.StatusCode, want, raw)
	}
	return raw
}

type fakeModel struct{}

func (fakeModel) Generate(_ context.Context, _, _ string) (string, error) {
	return `{"claims":[{"text":"Сверьте накладную.","source":1,"quote":"Проверьте накладную."}]}`, nil
}

func TestAssistantAPI(t *testing.T) {
	t.Setenv("OLLAMA_URL", "")
	t.Setenv("OLLAMA_MODEL", "")
	db := openDemo(t, filepath.Join(t.TempDir(), "assistant.db"))
	defer db.Close()
	b := newBrowser(t, New(db))
	b.call("GET", "/assistant", nil, 401)
	b.apiSignIn("employee", "Employee-demo-26")
	if !bytes.Contains(b.call("GET", "/assistant", nil, 200), []byte(`"enabled":false`)) {
		t.Fatal("expected assistant disabled by default")
	}
	b.call("POST", "/assistant", map[string]string{"question": "Приёмка"}, 503)
	t.Setenv("OLLAMA_URL", "http://127.0.0.1:11434")
	t.Setenv("OLLAMA_MODEL", "test")
	b = newBrowser(t, New(db))
	b.apiSignIn("employee", "Employee-demo-26")
	if !bytes.Contains(b.call("GET", "/assistant", nil, 200), []byte(`"enabled":true`)) {
		t.Fatal("local assistant should be enabled")
	}
	b.call("POST", "/assistant", map[string]string{"question": "?"}, 400)
	b.call("POST", "/assistant", map[string]string{"question": strings.Repeat("я", 501)}, 400)
	raw := b.call("POST", "/assistant", map[string]string{"question": "Приёмка"}, 200)
	if !bytes.Contains(raw, []byte(`"sources":[]`)) {
		t.Fatal("expected refusal without documents")
	}
	b.csrf = ""
	b.call("POST", "/assistant", map[string]string{"question": "Приёмка"}, 403)

	// Use a stand-in model even if an actual Ollama instance is running.
	if _, err := db.AddDocument(t.Context(), 1, "Товар.txt", []byte("Приёмка товара. Проверьте накладную.")); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddDocument(t.Context(), 1, "Тара.txt", []byte("Приёмка тары.")); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/v1/assistant", strings.NewReader(`{"question":"Как проверить накладную при приемке?"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	a := &app{store: db}
	a.askAssistant(rec, req, documents.GroundedGenerator{Model: fakeModel{}}, session{})
	var answer documents.Answer
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &answer) != nil ||
		answer.Text != "Сверьте накладную. [1]" || len(answer.Sources) != 1 || answer.Sources[0].Name != "Товар.txt" {
		t.Fatalf("unexpected grounded response: %s", rec.Body.String())
	}
}

func TestDocumentAPI(t *testing.T) {
	db := openDemo(t, filepath.Join(t.TempDir(), "knowledge.db"))
	defer db.Close()
	handler := New(db)
	mentor, employee := newBrowser(t, handler), newBrowser(t, handler)
	search := "/search?q=" + url.QueryEscape("накладн")
	for _, path := range []string{"/documents", "/documents/1", search} {
		employee.call("GET", path, nil, 401)
	}
	mentor.apiSignIn("mentor", "Mentor-demo-26")
	employee.apiSignIn("employee", "Employee-demo-26")
	data := []byte("Перед приёмкой проверьте накладную.\n<script>alert(1)</script>")
	name := "Инструкция.txt"
	employee.upload(name, data, 403)
	token := mentor.csrf
	mentor.csrf = ""
	mentor.upload(name, data, 403)
	mentor.csrf = token
	mentor.call("POST", "/documents", nil, 415)
	mentor.upload("fake.pdf", data, 415)
	mentor.upload("file.exe", data, 415)
	mentor.upload(name, nil, 422)
	mentor.upload(name, make([]byte, documents.MaxFileSize+1), 413)
	if len(bytes.TrimSpace(mentor.call("GET", "/documents", nil, 200))) != 2 {
		t.Fatal("expected empty array after failed uploads")
	}
	var doc documents.Document
	raw := mentor.upload(name, data, 201)
	if json.Unmarshal(raw, &doc) != nil || doc.ID < 1 || doc.Size != len(data) || doc.Chunks != 1 || doc.Name != name {
		t.Fatalf("bad metadata: %s", raw)
	}
	if _, err := time.Parse(time.RFC3339, doc.CreatedAt); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/documents/%d", doc.ID)
	var full documents.Document
	raw = employee.call("GET", path, nil, 200)
	if json.Unmarshal(raw, &full) != nil || len(full.Fragments) != 1 ||
		full.Fragments[0].Text != string(data) || bytes.Contains(raw, []byte("<script>")) {
		t.Fatalf("untrusted text handling: %s", raw)
	}
	var results []documents.Fragment
	raw = employee.call("GET", search, nil, 200)
	if json.Unmarshal(raw, &results) != nil || len(results) != 1 || results[0] != full.Fragments[0] {
		t.Fatalf("missing source reference: %s", raw)
	}
	employee.call("GET", "/search?q=*", nil, 400)
	employee.call("GET", "/documents/abc", nil, 400)
	employee.call("DELETE", path, nil, 403)
	mentor.csrf = "wrong"
	mentor.call("DELETE", path, nil, 403)
	mentor.csrf = token
	mentor.call("DELETE", path, nil, 204)
	mentor.call("DELETE", path, nil, 404)
	employee.call("GET", path, nil, 404)
	if got := strings.TrimSpace(string(employee.call("GET", search, nil, 200))); got != "[]" {
		t.Fatalf("stale search result: %s", got)
	}
}

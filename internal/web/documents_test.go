package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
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

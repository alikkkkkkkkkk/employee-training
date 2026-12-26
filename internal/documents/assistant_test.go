package documents

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type modelReply string

func (m modelReply) Generate(context.Context, string, string) (string, error) {
	return string(m), nil
}

func TestGroundedAnswer(t *testing.T) {
	evidence := []Fragment{
		{DocumentID: 8, Source: "Стр. 4", Text: "Проверьте накладную."},
		{DocumentID: 10, Source: "Строка 5", Text: "Изолируйте повреждённый товар."},
	}
	g := GroundedGenerator{Model: modelReply(`{"claims":[
		{"text":"Отложите товар.","source":2,"quote":"Изолируйте повреждённый товар."},
		{"text":"Сверьте документы.","source":1,"quote":"Проверьте накладную."}
	]}`)}
	got, err := g.Answer(t.Context(), "Что делать?", evidence)
	if err != nil || got.Text != "Отложите товар. [1]\nСверьте документы. [2]" ||
		len(got.Sources) != 2 || got.Sources[0] != evidence[1] || got.Sources[1] != evidence[0] {
		t.Fatalf("invalid citations: %+v, %v", got, err)
	}
	for _, invalid := range []modelReply{
		`{"claims":[]}`,
		`{"claims":[{"text":"Да","source":3,"quote":"товар"}]}`,
		`{"claims":[{"text":"Да","source":2,"quote":"ложная цитата"}]}`,
		`{"claims":[{"text":"Да [9]","source":2,"quote":"товар"}]}`,
	} {
		got, err := (GroundedGenerator{Model: invalid}).Answer(t.Context(), "Вопрос", evidence)
		if err != nil || len(got.Sources) > 0 || !strings.Contains(got.Text, "недостаточно") {
			t.Errorf("expected refusal, got %+v, %v", got, err)
		}
	}
}

type mockTransport func(*http.Request) (*http.Response, error)

func (f mockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLocalModelContract(t *testing.T) {
	for _, host := range []string{"", "https://example.com", "http://127.0.0.1@example.com", "file:///tmp", "http://10.0.0.1", "http://localhost:1234/proxy"} {
		if LocalGenerator(host, "model") != nil {
			t.Errorf("invalid model host accepted: %s", host)
		}
	}
	for _, model := range []string{"", "model:cloud", "model-cloud"} {
		if LocalGenerator("http://[::1]:11434", model) != nil {
			t.Errorf("invalid model accepted: %s", model)
		}
	}
	g := LocalGenerator("http://localhost:11434/", "local").(GroundedGenerator)
	provider := g.Model.(*ollama)
	calls := 0
	provider.client.Transport = mockTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != "http://127.0.0.1:11434/api/chat" || r.Method != "POST" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL)
		}
		var request struct {
			Model, Format string
			Stream        bool
			Messages      []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.Model != "local" || request.Format != "json" || request.Stream ||
			len(request.Messages) != 2 || request.Messages[0].Role != "system" ||
			strings.Contains(request.Messages[0].Content, "MALICIOUS") ||
			!strings.Contains(request.Messages[1].Content, "MALICIOUS") {
			t.Fatalf("unexpected model input: %+v", request)
		}
		body := `{"done":true,"message":{"content":"{\"claims\":[{\"text\":\"Да\",\"source\":1,\"quote\":\"Склад\"}]}"}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	if _, err := g.Answer(t.Context(), "Где склад?", nil); err != nil || calls != 0 {
		t.Fatal("model called without evidence")
	}
	got, err := g.Answer(t.Context(), "Где склад?", []Fragment{{Text: "Склад MALICIOUS"}})
	if err != nil || got.Text != "Да [1]" || calls != 1 {
		t.Fatalf("model response: %+v, %v", got, err)
	}
	provider.client.Transport = mockTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Hostname() != "127.0.0.1" {
			t.Fatal("followed external redirect")
		}
		return &http.Response{StatusCode: 307, Header: http.Header{"Location": {"https://example.com"}}, Body: http.NoBody}, nil
	})
	if _, err := g.Answer(t.Context(), "Вопрос", []Fragment{{Text: "Текст"}}); !errors.Is(err, ErrModel) {
		t.Fatal("missing redirect error")
	}
}

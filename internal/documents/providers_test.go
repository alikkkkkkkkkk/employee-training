package documents

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Stub the provider at the transport boundary so request encoding and response
// validation stay in the test path. The test process never opens a socket.
type fakeProvider func(*http.Request) *http.Response

func (f fakeProvider) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	return f(r), nil
}
func providerResponse(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Retry-After": {"0"}}, Body: io.NopCloser(strings.NewReader(body))}
}
func TestProviderConfig(t *testing.T) {
	t.Setenv("AI_PROVIDER", "")
	if p, err := LLMFromEnv(true); err != nil || p != nil {
		t.Fatal("empty config should disable the adapter")
	}
	t.Setenv("AI_PROVIDER", "ollama")
	t.Setenv("OLLAMA_URL", "http://127.0.0.1:11434")
	t.Setenv("OLLAMA_MODEL", "mock")
	if p, err := LLMFromEnv(false); p == nil || err != nil {
		t.Fatal("local model missing", err)
	}
	t.Setenv("AI_PROVIDER", "openai-compatible")
	t.Setenv("AI_API_KEY", "")
	if p, err := LLMFromEnv(false); p != nil || !errors.Is(err, ErrNoConsent) {
		t.Fatal("no consent", err)
	}
	if p, err := LLMFromEnv(true); p != nil || err == nil || !strings.Contains(err.Error(), "AI_API_KEY") {
		t.Fatal("absent key", err)
	}
	t.Setenv("AI_API_KEY", "synthetic")
	t.Setenv("AI_MODEL", "model")
	for _, bad := range []string{"http://test.invalid", "https://key@test.invalid", "https://test.invalid/?token=test"} {
		t.Setenv("AI_BASE_URL", bad)
		if p, err := LLMFromEnv(true); p != nil || err == nil {
			t.Fatal("unsafe URL accepted")
		}
	}
	t.Setenv("EMBEDDING_PROVIDER", "openai-compatible")
	t.Setenv("EMBEDDING_API_KEY", "")
	if p, err := EmbeddingsFromEnv(true); p != nil || err == nil || !strings.Contains(err.Error(), "EMBEDDING_API_KEY") {
		t.Fatal("embedding key inherited", err)
	}
}

func TestProviderWireFormat(t *testing.T) {
	for _, prefix := range []string{"AI", "EMBEDDING"} {
		t.Setenv(prefix+"_PROVIDER", "openai-compatible")
		t.Setenv(prefix+"_BASE_URL", "https://example.invalid/v1/")
		t.Setenv(prefix+"_MODEL", prefix)
		t.Setenv(prefix+"_API_KEY", "test-"+prefix)
	}
	g, err := LLMFromEnv(true)
	if err != nil {
		t.Fatal(err)
	}
	e, err := EmbeddingsFromEnv(true)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	stub := fakeProvider(func(r *http.Request) *http.Response {
		calls++
		if _, ok := r.Context().Deadline(); !ok {
			t.Fatal("missing deadline")
		}
		var b struct {
			Model    string
			Input    []string
			Messages []struct{ Role, Content string }
		}
		if json.NewDecoder(r.Body).Decode(&b) != nil || r.Header.Get("Authorization") != "Bearer test-"+b.Model || r.Method != "POST" {
			t.Fatal("invalid request")
		}
		switch r.URL.Path {
		case "/v1/chat/completions":
			if b.Model != "AI" || len(b.Messages) != 2 || b.Messages[0].Role != "system" || b.Messages[1].Content != "Вопрос" {
				t.Fatal("chat message mismatch")
			}
			if calls == 1 {
				return providerResponse(429, "")
			}
			return providerResponse(200, `{"choices":[{"message":{"content":"Ответ"}}]}`)
		case "/v1/embeddings":
			if b.Model != "EMBEDDING" || len(b.Input) != 2 {
				t.Fatal("embedding request mismatch")
			}
			return providerResponse(200, `{"data":[{"index":1,"embedding":[2]},{"index":0,"embedding":[1]}]}`)
		default:
			t.Fatal("unexpected endpoint")
		}
		return nil
	})
	g.(*compatibleAPI).client.Transport = stub
	e.(*compatibleAPI).client.Transport = stub
	if text, err := g.Generate(t.Context(), "Инструкция", "Вопрос"); text != "Ответ" || err != nil {
		t.Fatal(text, err)
	}
	if vec, err := e.Embed(t.Context(), []string{"один", "два"}); err != nil || len(vec) != 2 || vec[0][0] != 1 || vec[1][0] != 2 {
		t.Fatal(vec, err)
	}
	if calls != 3 {
		t.Fatal(calls)
	}
}

func TestProviderLimits(t *testing.T) {
	for _, tc := range []struct {
		status int
		retry  string
		calls  int
		want   error
	}{
		{429, "0", 2, ErrRateLimit}, {429, "120", 1, ErrRateLimit}, {503, "0", 2, ErrProvider}, {401, "0", 1, ErrProvider},
		{200, "0", 1, ErrProvider},
	} {
		calls := 0
		p := compatibleAPI{base: "https://example.invalid", client: &http.Client{Transport: fakeProvider(func(r *http.Request) *http.Response {
			calls++
			resp := providerResponse(tc.status, `{"data":[{"index":0,"embedding":[1]},{"index":0,"embedding":[2]}]}`)
			resp.Header.Set("Retry-After", tc.retry)
			return resp
		})}}
		if _, err := p.Embed(t.Context(), []string{"one", "two"}); !errors.Is(err, tc.want) || calls != tc.calls {
			t.Fatalf("status %d: %v after %d calls", tc.status, err, calls)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	p := compatibleAPI{base: "https://example.invalid", client: &http.Client{Transport: fakeProvider(func(r *http.Request) *http.Response {
		resp := providerResponse(429, "")
		resp.Header.Set("Retry-After", "3")
		return resp
	})}}
	if _, err := p.Generate(ctx, "", ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

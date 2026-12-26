package documents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ollama struct {
	endpoint string
	model    string
	client   *http.Client
}

// LocalGenerator returns nil unless both settings select a local instance.
// Use a literal loopback address, no proxy and no redirects for private documents.
func LocalGenerator(address, model string) AnswerGenerator {
	u, err := url.Parse(strings.TrimSpace(address))
	model = strings.TrimSpace(model)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Path != "" && u.Path != "/") || model == "" || strings.Contains(strings.ToLower(model), "cloud") {
		return nil
	}
	if u.Hostname() == "localhost" {
		port := u.Port()
		u.Host = "127.0.0.1"
		if port != "" {
			u.Host = net.JoinHostPort(u.Host, port)
		}
	}
	if !net.ParseIP(u.Hostname()).IsLoopback() {
		return nil
	}
	u.Path = "/api/chat"
	client := &http.Client{
		Timeout:       45 * time.Second,
		Transport:     &http.Transport{IdleConnTimeout: 30 * time.Second},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return GroundedGenerator{Model: &ollama{u.String(), model, client}}
}

func (m *ollama) Generate(ctx context.Context, instruction, untrustedContext string) (string, error) {
	data, err := json.Marshal(map[string]any{
		"model": m.model, "stream": false, "format": "json",
		"messages": []map[string]string{
			{"role": "system", "content": instruction},
			{"role": "user", "content": untrustedContext},
		},
		"options": map[string]int{"temperature": 0, "num_predict": 1024},
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(data))
	if err != nil {
		return "", ErrModel
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", context.DeadlineExceeded
		}
		return "", ErrModel
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", ErrModel
	}
	const limit = 64 << 10
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if errors.Is(err, context.DeadlineExceeded) {
		return "", context.DeadlineExceeded
	}
	var response struct {
		Message struct{ Content string }
		Done    bool
	}
	if err != nil || len(raw) > limit || json.Unmarshal(raw, &response) != nil || !response.Done || response.Message.Content == "" {
		return "", ErrModel
	}
	return response.Message.Content, nil
}

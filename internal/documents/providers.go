package documents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Preserve compatibility with the local generation and retrieval contracts.
type LLMProvider = LanguageModel
type EmbeddingProvider = Embedder

var (
	ErrProvider  = errors.New("Сервис ИИ не смог обработать запрос")
	ErrRateLimit = errors.New("Превышена квота сервиса ИИ. Повторите позже")
	ErrNoConsent = errors.New("Организация не разрешила внешнюю обработку данных")
)

// LLMFromEnv and EmbeddingsFromEnv never perform network I/O.
// Future callers must resolve consent server-side for the current organization.
func LLMFromEnv(allowExternal bool) (LLMProvider, error) {
	switch os.Getenv("AI_PROVIDER") {
	case "":
		return nil, nil
	case "ollama":
		local, ok := LocalGenerator(os.Getenv("OLLAMA_URL"), os.Getenv("OLLAMA_MODEL")).(GroundedGenerator)
		if !ok {
			return nil, errors.New("Проверьте OLLAMA_URL и OLLAMA_MODEL")
		}
		return local.Model, nil
	case "openai-compatible":
		p, err := compatible("AI", allowExternal)
		if err != nil {
			return nil, err
		}
		return p, nil
	default:
		return nil, errors.New("Неизвестный AI_PROVIDER")
	}
}

func EmbeddingsFromEnv(allowExternal bool) (EmbeddingProvider, error) {
	switch os.Getenv("EMBEDDING_PROVIDER") {
	case "":
		return nil, nil
	case "openai-compatible":
		p, err := compatible("EMBEDDING", allowExternal)
		if err != nil {
			return nil, err
		}
		return p, nil
	default:
		return nil, errors.New("Неизвестный EMBEDDING_PROVIDER")
	}
}

type compatibleAPI struct {
	base, model, key string
	client           *http.Client
}

func compatible(prefix string, allowed bool) (*compatibleAPI, error) {
	if !allowed {
		return nil, ErrNoConsent
	}
	get := func(suffix string) string { return strings.TrimSpace(os.Getenv(prefix + "_" + suffix)) }
	key, model, base := get("API_KEY"), get("MODEL"), get("BASE_URL")
	if key == "" {
		return nil, fmt.Errorf("Задайте %s_API_KEY на сервере", prefix)
	}
	if model == "" {
		return nil, fmt.Errorf("Задайте %s_MODEL", prefix)
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, fmt.Errorf("Укажите HTTPS-адрес API в %s_BASE_URL", prefix)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &compatibleAPI{strings.TrimRight(base, "/"), model, key, client}, nil
}

func (p *compatibleAPI) Generate(ctx context.Context, instruction, content string) (string, error) {
	body := map[string]any{"model": p.model, "messages": []map[string]string{
		{"role": "system", "content": instruction}, {"role": "user", "content": content},
	}}
	var result struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if err := p.post(ctx, "/chat/completions", body, &result); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		return "", ErrProvider
	}
	return result.Choices[0].Message.Content, nil
}

func (p *compatibleAPI) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}
	body := map[string]any{"model": p.model, "input": texts}
	var result struct {
		Data []struct {
			Index     *int
			Embedding []float32
		}
	}
	if err := p.post(ctx, "/embeddings", body, &result); err != nil {
		return nil, err
	}
	if len(result.Data) != len(texts) {
		return nil, ErrProvider
	}
	vectors := make([][]float32, len(texts))
	dim := len(result.Data[0].Embedding)
	for _, item := range result.Data {
		i := item.Index
		if i == nil || *i < 0 || *i >= len(vectors) || vectors[*i] != nil || dim == 0 || len(item.Embedding) != dim {
			return nil, ErrProvider
		}
		vectors[*i] = item.Embedding
	}
	return vectors, nil
}

// Retry only explicit rejections. Never replay a request with an ambiguous
// outcome or surface the upstream response, which may contain private data.
func (p *compatibleAPI) post(ctx context.Context, path string, body, output any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	raw, err := json.Marshal(body)
	if err != nil {
		return ErrProvider
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base+path, bytes.NewReader(raw))
		if err != nil {
			return ErrProvider
		}
		req.Header.Set("Authorization", "Bearer "+p.key)
		req.Header.Set("Content-Type", "application/json")
		resp, err := p.client.Do(req)
		if err != nil {
			return providerFailure(ctx)
		}
		if resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			const maxResponse = 4 << 20
			data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
			if err != nil || len(data) > maxResponse || json.Unmarshal(data, output) != nil {
				return providerFailure(ctx)
			}
			return nil
		}
		resp.Body.Close()
		failure := ErrProvider
		if resp.StatusCode == http.StatusTooManyRequests {
			failure = ErrRateLimit
		} else if resp.StatusCode != http.StatusServiceUnavailable {
			return failure
		}
		wait := retryDelay(resp.Header.Get("Retry-After"))
		if attempt > 0 || wait < 0 || wait > 5*time.Second {
			return failure
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func providerFailure(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return ErrProvider
}

func retryDelay(value string) time.Duration {
	if value == "" {
		return time.Second
	}
	if n, err := strconv.ParseUint(value, 10, 32); err == nil {
		return time.Duration(n) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(0, time.Until(at))
	}
	return -1
}

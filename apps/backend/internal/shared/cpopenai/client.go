// Package cpopenai sends structured requests to OpenAI's Responses API.
package cpopenai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultModel = "gpt-6-luna"
	maxBodyBytes = 2 << 20
)

var (
	ErrNoKey          = errors.New("no OPENAI_API_KEY")
	ErrInvalidRequest = errors.New("invalid OpenAI request")
	ErrNoAnswer       = errors.New("OpenAI gave no usable answer")
)

type Config struct {
	APIKey string
	// Empty in production. A test points it at its fake API.
	BaseURL string
}
type Client struct {
	key, endpoint string
	http          *http.Client
}

func NewClient(config Config) (*Client, error) {
	if strings.TrimSpace(config.APIKey) == "" {
		return nil, ErrNoKey
	}
	if config.BaseURL == "" {
		config.BaseURL = "https://api.openai.com"
	}
	return &Client{key: config.APIKey, endpoint: strings.TrimRight(config.BaseURL, "/") + "/v1/responses", http: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

type (
	Block   struct{ Text, ImageURL string }
	Request struct {
		Model, Instructions, Effort string
		CacheInstructions           bool
		Content                     []Block
		Schema                      map[string]any
		MaxTokens                   int64
		Timeout                     time.Duration
		Retries                     int
	}
)

func (r Request) encode() ([]byte, error) {
	if !strings.HasPrefix(r.Model, "gpt-") || r.Timeout <= 0 || r.Retries < 0 || r.MaxTokens <= 0 || len(r.Content) == 0 || len(r.Schema) == 0 {
		return nil, ErrInvalidRequest
	}
	content := make([]map[string]string, 0, len(r.Content))
	for _, part := range r.Content {
		if part.ImageURL != "" {
			content = append(content, map[string]string{"type": "input_image", "image_url": part.ImageURL})
		} else {
			content = append(content, map[string]string{"type": "input_text", "text": part.Text})
		}
	}
	body := map[string]any{
		"model": r.Model, "store": false, "max_output_tokens": r.MaxTokens,
		"reasoning": map[string]string{"effort": r.Effort},
		"text":      map[string]any{"format": map[string]any{"type": "json_schema", "name": "result", "strict": true, "schema": r.Schema}},
	}
	var input []map[string]any
	if r.CacheInstructions {
		// Cache only the stable policy. Never mark the report or its pictures for reuse.
		marker := map[string]string{"mode": "explicit"}
		body["prompt_cache_options"] = marker
		input = append(input, map[string]any{"role": "developer", "content": []map[string]any{
			{"type": "input_text", "text": r.Instructions, "prompt_cache_breakpoint": marker},
		}})
	} else {
		body["instructions"] = r.Instructions
	}
	body["input"] = append(input, map[string]any{"role": "user", "content": content})
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, ErrInvalidRequest
	}
	return encoded, nil
}

// Generate retries only transient failures, never refusals, malformed replies, or a permanent rejection.
// Logs can be public. No returned error contains a URL, a response body or the original HTTP error.
func (c *Client) Generate(ctx context.Context, r Request) (Response, error) {
	body, err := r.encode()
	if err != nil {
		return Response{}, err
	}
	for attempt := 0; ; attempt++ {
		result, retry, err := c.send(ctx, body, r.Timeout)
		if !retry || attempt >= r.Retries {
			return result, err
		}
		select {
		case <-ctx.Done():
			return Response{}, fmt.Errorf("OpenAI retry canceled: %w", ctx.Err())
		case <-time.After(250 * time.Millisecond << min(attempt, 4)):
		}
	}
}

func (c *Client) send(ctx context.Context, body []byte, timeout time.Duration) (Response, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return Response{}, false, ErrInvalidRequest
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return Response{}, errors.Is(ctx.Err(), context.DeadlineExceeded), fmt.Errorf("OpenAI request stopped: %w", ctx.Err())
		}
		return Response{}, true, errors.New("could not reach OpenAI")
	}
	defer func() { _ = res.Body.Close() }()
	if status := res.StatusCode; status != http.StatusOK {
		retry := status == http.StatusRequestTimeout || status == http.StatusConflict || status == http.StatusTooManyRequests || status >= 500
		if !retry && status >= 400 {
			return Response{}, false, fmt.Errorf("%w: OpenAI HTTP %d", ErrInvalidRequest, status)
		}
		return Response{}, retry, fmt.Errorf("OpenAI HTTP %d", status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxBodyBytes+1))
	if err != nil || len(data) > maxBodyBytes {
		return Response{}, false, ErrNoAnswer
	}
	reply, err := decode(data)
	return reply, false, err
}

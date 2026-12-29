package cpopenai_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

func sampleRequest() cpopenai.Request {
	return cpopenai.Request{Model: cpopenai.DefaultModel, Effort: "medium", Timeout: time.Second, Retries: 1, MaxTokens: 200, Content: []cpopenai.Block{{Text: "hello"}}, Schema: map[string]any{"type": "object"}}
}

func TestAStatusThatCanBeRetriedUsesOnlyThisProvider(t *testing.T) {
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/responses", r.URL.Path)
		if count.Add(1) == 1 {
			http.Error(w, "busy", http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"status":"completed","output":[{"type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"{}"}]}]}`))
	}))
	t.Cleanup(server.Close)
	client, err := cpopenai.NewClient(cpopenai.Config{APIKey: "test-key", BaseURL: server.URL})
	require.NoError(t, err)
	result, err := client.Generate(t.Context(), sampleRequest())
	require.NoError(t, err)
	assert.Equal(t, "{}", result.Text)
	assert.EqualValues(t, 2, count.Load())
}

func TestCancellationDuringBackoffEndsTheCall(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		count.Add(1)
		cancel()
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(server.Close)
	client, err := cpopenai.NewClient(cpopenai.Config{APIKey: "test-key", BaseURL: server.URL})
	require.NoError(t, err)
	_, err = client.Generate(ctx, sampleRequest())
	require.ErrorIs(t, err, context.Canceled)
	assert.EqualValues(t, 1, count.Load())
}

func TestNoKeyAndAnIncompatibleModelFailBeforeSending(t *testing.T) {
	_, err := cpopenai.NewClient(cpopenai.Config{APIKey: " "})
	require.ErrorIs(t, err, cpopenai.ErrNoKey)
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") }))
	t.Cleanup(server.Close)
	client, err := cpopenai.NewClient(cpopenai.Config{APIKey: "test-key", BaseURL: server.URL})
	require.NoError(t, err)
	request := sampleRequest()
	request.Model = "claude-haiku-5-5"
	_, err = client.Generate(t.Context(), request)
	require.ErrorIs(t, err, cpopenai.ErrInvalidRequest)
}

func TestLongInputPricingIncludesCacheHitsAndWritesInTheThreshold(t *testing.T) {
	u := cpopenai.Usage{Input: 270000, CacheRead: 1000, CacheWrite: 1000, Output: 1000}
	assert.InDelta(t, (27000+10+125+500)/1e6, u.Dollars(), 1e-10)
	u.CacheWrite++
	assert.InDelta(t, (2*(27000+10+125.125)+750)/1e6, u.Dollars(), 1e-10)
}

package openai_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration/script_prompt"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/openai"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/editor_prompt"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

const (
	key     = "sk-test-secret"
	message = `{"type":"message","role":"assistant","status":"completed","content":[%s]}`
	answer  = `{"type":"output_text","text":"{\"title\":\"A battle\"}"}`
)

func clientOf(t *testing.T, handler http.HandlerFunc) *openai.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := openai.NewClient(cpopenai.Config{APIKey: key, BaseURL: server.URL + "/"}, narration.Luna)
	require.NoError(t, err)
	return client
}

func response(status, output string) string {
	return fmt.Sprintf(`{"status":%q,"output":[%s],"usage":{
		"input_tokens":1500,"input_tokens_details":{"cached_tokens":1000,"cache_write_tokens":200},
		"output_tokens":400,"output_tokens_details":{"reasoning_tokens":200}
	}}`, status, output)
}

func TestOneStructuredAnswerAndItsCost(t *testing.T) {
	offer := posts.Offer{Count: 1, Findings: posts.Findings{Fronts: []posts.Front{{
		Flags: []posts.FrontFlag{{Fighters: []posts.Fighter{{Number: 7, Name: "BraveFox42", Took: 123}}}},
	}}}}
	prompt, err := editor_prompt.NumbersOnly.PromptOf(offer)
	require.NoError(t, err)
	facts, err := editor_prompt.NumbersOnly.FactsOf(offer.Findings, posts.Story{Front: 1})
	require.NoError(t, err)
	for _, text := range []string{prompt, facts} {
		assert.NotContains(t, text, "BraveFox42")
		assert.Contains(t, text, `"fighters":[{"number":7,"took":123}]`)
	}
	client := clientOf(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/responses", r.URL.Path)
		assert.Equal(t, "Bearer "+key, r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		checkRequest(t, r, "gpt-6-luna", 16000, editor_prompt.Instructions, prompt, editor_prompt.ResponsesSchema(offer))
		_, _ = io.WriteString(w, response("completed", `{"type":"reasoning","summary":[]},`+fmt.Sprintf(message, `{"type":"output_text","text":"{\"why\":\"A battle\",\"stories\":[],\"lab\":[]}"}`)))
	})

	edition, spend, err := client.Edit(t.Context(), offer)
	require.NoError(t, err)
	assert.Equal(t, "A battle", edition.Why)
	assert.Equal(t, cpopenai.DefaultModel, spend.Model)
	assert.Equal(t, int64(300), spend.InputTokens)
	assert.Equal(t, int64(1000), spend.CacheReadTokens)
	assert.Equal(t, int64(200), spend.CacheWriteTokens)
	assert.Equal(t, int64(400), spend.OutputTokens)
	assert.InDelta(t, 0.000265, spend.USD, 1e-10)
}

func checkRequest(t *testing.T, r *http.Request, model string, tokens int, instructions, prompt string, schema map[string]any) {
	t.Helper()
	actual, err := io.ReadAll(r.Body)
	if err != nil {
		t.Errorf("cannot read the request: %v", err)
		return
	}
	expected, err := json.Marshal(map[string]any{
		"model": model, "store": false, "instructions": instructions, "input": []any{map[string]any{"role": "user", "content": []any{map[string]any{"type": "input_text", "text": prompt}}}},
		"max_output_tokens": tokens, "reasoning": map[string]string{"effort": "medium"},
		"text": map[string]any{"format": map[string]any{"name": "result", "type": "json_schema", "strict": true, "schema": schema}},
	})
	if err != nil {
		t.Errorf("cannot encode expected request: %v", err)
		return
	}
	assert.JSONEq(t, string(expected), string(actual))
}

func TestBenchUsesSelectedWriterAndCountsCacheReadsAndWrites(t *testing.T) {
	request := narration.Request{Facts: "{}", Tone: narration.Tone{Brief: "Tell a story"}, Phases: []posts.FrontPhase{{Leader: "fr"}}}
	prompt, err := script_prompt.PromptOf(request)
	require.NoError(t, err)
	instructions := strings.Join([]string{script_prompt.Instructions, request.Tone.Brief, script_prompt.Phases}, "\n\n")
	client := clientOf(t, func(w http.ResponseWriter, r *http.Request) {
		checkRequest(t, r, "gpt-6.1-terra", 8000, instructions, prompt, script_prompt.Schema)
		_, _ = io.WriteString(w, response("completed", fmt.Sprintf(message, `{"type":"output_text","text":"{\"title\":\"A battle\",\"lines\":[{\"phase\":1,\"text\":\"France held.\"}]}"}`)))
	})
	script, spend, err := client.Write(t.Context(), narration.Terra, request)
	require.NoError(t, err)
	assert.Equal(t, []string{"France held."}, script.Lines)
	assert.Equal(t, []int{1}, script.Phases)
	assert.Equal(t, "gpt-6.1-terra", spend.Model)
	assert.InDelta(t, 0.0026, spend.USD, 1e-10)
}

func TestUnusableAnswersKeepTheirCostAndRevealNoContent(t *testing.T) {
	valid := fmt.Sprintf(message, answer)
	for _, test := range []struct {
		name, status, output string
		want                 error
	}{
		{"refusal", "completed", fmt.Sprintf(message, `{"type":"refusal","refusal":"secret"}`), openai.ErrRefused},
		{"no message", "completed", `{"type":"reasoning"}`, openai.ErrNoAnswer},
		{"no content", "completed", fmt.Sprintf(message, ""), openai.ErrNoAnswer},
		{"no text", "completed", fmt.Sprintf(message, `{"type":"output_text","text":" "}`), openai.ErrNoAnswer},
		{"not JSON", "completed", fmt.Sprintf(message, `{"type":"output_text","text":"secret"}`), openai.ErrNoAnswer},
		{"not an object", "completed", fmt.Sprintf(message, `{"type":"output_text","text":"null"}`), openai.ErrNoAnswer},
		{"two answers", "completed", valid + "," + valid, openai.ErrNoAnswer},
		{"two parts", "completed", fmt.Sprintf(message, answer+","+answer), openai.ErrNoAnswer},
		{"refusal with text", "completed", fmt.Sprintf(message, answer+`,{"type":"refusal","refusal":"secret"}`), openai.ErrNoAnswer},
		{"incomplete message", "completed", `{"type":"message","role":"assistant","status":"incomplete","content":[` + answer + `]}`, openai.ErrNoAnswer},
		{"unexpected output", "completed", `{"type":"function_call"},` + valid, openai.ErrNoAnswer},
		{"incomplete response", "incomplete", valid, openai.ErrNoAnswer},
		{"failed response", "failed", valid, openai.ErrNoAnswer},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := clientOf(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, response(test.status, test.output))
			})

			text, spend, err := client.Edit(t.Context(), posts.Offer{})

			require.ErrorIs(t, err, test.want)
			assert.NotContains(t, err.Error(), "secret")
			assert.Empty(t, text)
			assert.InDelta(t, 0.000265, spend.USD, 1e-10)
		})
	}
}

func TestNoRetryRedirectOrLeakedErrorBody(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusTemporaryRedirect, http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusBadGateway} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			client := clientOf(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				assert.Equal(t, "/v1/responses", r.URL.Path)
				w.Header().Set("Location", "/elsewhere")
				w.WriteHeader(status)
				_, _ = io.WriteString(w, key+" secret details")
			})

			text, spend, err := client.Edit(t.Context(), posts.Offer{})

			require.Error(t, err)
			assert.Equal(t, int32(1), calls.Load())
			assert.NotContains(t, err.Error(), "secret")
			assert.Empty(t, text)
			assert.Equal(t, posts.Spend{Model: cpopenai.DefaultModel}, spend)
			if status == http.StatusOK {
				require.ErrorIs(t, err, openai.ErrNoAnswer)
			} else {
				assert.Contains(t, err.Error(), fmt.Sprintf("HTTP %d", status))
			}
		})
	}
}

func TestMissingKeyAndCancellation(t *testing.T) {
	_, err := openai.NewClient(cpopenai.Config{}, narration.Luna)
	require.ErrorIs(t, err, cpopenai.ErrNoKey)

	client := clientOf(t, func(http.ResponseWriter, *http.Request) { t.Error("a cancelled call reached the API") })
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, _, err = client.Edit(ctx, posts.Offer{})
	require.ErrorIs(t, err, context.Canceled)
}

package openai_model_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/openai_model"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

const key = "test-key"

var settings = decisions.Settings{Model: "gpt-6-luna", Effort: "medium", MaxTokens: 4000, Timeout: 5 * time.Second}

type fake struct {
	status   int
	answer   string
	requests []string
}

func (f *fake) model(t *testing.T) *openai_model.Model {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/responses", r.URL.Path)
		assert.Equal(t, "Bearer "+key, r.Header.Get("Authorization"))
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		f.requests = append(f.requests, string(body))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.status)
		_, err = w.Write([]byte(f.answer))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	client, err := cpopenai.NewClient(cpopenai.Config{APIKey: key, BaseURL: server.URL})
	require.NoError(t, err)
	return openai_model.New(client)
}

func question() decisions.Question {
	return decisions.Question{
		Task: decisions.Task("example.report"), Subject: "report-1",
		Instructions: []decisions.Instruction{{Text: "Judge it."}, {Text: "# The policy", Cached: true}},
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{
			{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}},
			{Kind: &arbitrationv1.Block_Picture{Picture: &arbitrationv1.Picture{MediaType: "image/png", Data: []byte("png")}}},
			{Kind: &arbitrationv1.Block_PictureLink{PictureLink: &arbitrationv1.PictureLink{Url: "https://example.com/a.webp"}}},
		}},
		Schema: `{"type":"object","properties":{"ok":{"type":"boolean"}},"required":["ok"],"additionalProperties":false}`,
	}
}

const answered = `{"id":"resp_1","status":"completed","model":"gpt-6-luna",
	"output":[{"type":"reasoning","summary":[]},{"type":"message","role":"assistant","status":"completed",
	"content":[{"type":"output_text","text":"{\"ok\":true}"}]}],
	"usage":{"input_tokens":5510,"input_tokens_details":{"cache_write_tokens":10,"cached_tokens":2500},
	"output_tokens":300,"output_tokens_details":{"reasoning_tokens":260}}}`

func TestTheReplyKeepsTheWholeAnswerItsTextAndItsTokens(t *testing.T) {
	api := &fake{status: http.StatusOK, answer: answered}

	reply, err := api.model(t).Ask(t.Context(), settings, question())
	require.NoError(t, err)

	assert.JSONEq(t, answered, reply.Raw)
	assert.Equal(t, "end_turn", reply.StopReason)
	assert.True(t, reply.Texted)
	assert.JSONEq(t, `{"ok":true}`, reply.Text)
	assert.Equal(t, decisions.Usage{Input: 3000, CacheWrite: 10, CacheRead: 2500, Output: 300}, reply.Usage)
	require.Len(t, api.requests, 1)
	assert.JSONEq(t, `{
		"model":"gpt-6-luna","store":false,"max_output_tokens":4000,"reasoning":{"effort":"medium"},
		"prompt_cache_options":{"mode":"explicit"},
		"input":[
			{"role":"developer","content":[{"type":"input_text","text":"Judge it.\n\n# The policy","prompt_cache_breakpoint":{"mode":"explicit"}}]},
			{"role":"user","content":[
				{"type":"input_text","text":"Report 1."},
				{"type":"input_image","image_url":"data:image/png;base64,cG5n"},
				{"type":"input_image","image_url":"https://example.com/a.webp"}
			]}
		],
		"text":{"format":{"name":"result","type":"json_schema","strict":true,"schema":`+question().Schema+`}}
	}`, api.requests[0])
}

func TestTheCacheNeverExtendsToAnUnmarkedInstruction(t *testing.T) {
	api := &fake{status: http.StatusOK, answer: answered}
	asked := question()
	asked.Instructions = append(asked.Instructions, decisions.Instruction{Text: "Only for this case."})

	_, err := api.model(t).Ask(t.Context(), settings, asked)
	require.NoError(t, err)

	require.Len(t, api.requests, 1)
	assert.NotContains(t, api.requests[0], "prompt_cache_breakpoint")
	assert.Contains(t, api.requests[0], `Judge it.\n\n# The policy\n\nOnly for this case.`)
}

func TestARefusedOrIncompleteAnswerIsRecordedWithoutUsableText(t *testing.T) {
	for _, test := range []struct {
		stop   string
		ending decisions.Ending
		answer string
	}{
		{"refusal", decisions.Refused, `{"status":"completed","output":[{"type":"message","role":"assistant","status":"completed",
			"content":[{"type":"refusal","refusal":"No."}]}],"usage":{"input_tokens":7,"output_tokens":3}}`},
		{"max_tokens", decisions.Stopped, `{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},
			"output":[{"type":"message","role":"assistant","status":"incomplete","content":[{"type":"output_text","text":"{"}]}],
			"usage":{"input_tokens":7,"output_tokens":3}}`},
		{"content_filter", decisions.Stopped, `{"status":"incomplete","incomplete_details":{"reason":"content_filter"},
			"output":[],"usage":{"input_tokens":7,"output_tokens":3}}`},
	} {
		t.Run(test.stop, func(t *testing.T) {
			api := &fake{status: http.StatusOK, answer: test.answer}

			reply, err := api.model(t).Ask(t.Context(), settings, question())
			require.NoError(t, err)

			assert.Equal(t, test.ending, reply.Ending())
			assert.Equal(t, test.stop, reply.StopReason)
			assert.Empty(t, reply.Category)
			assert.False(t, reply.Texted)
			assert.Empty(t, reply.Text)
			assert.Equal(t, test.answer, reply.Raw)
			assert.Equal(t, decisions.Usage{Input: 7, Output: 3}, reply.Usage)
		})
	}
}

func TestInvalidQuestionsNeverReachTheAPI(t *testing.T) {
	api := &fake{status: http.StatusOK, answer: answered}
	model := api.model(t)
	asked := question()
	for _, schema := range []string{"{", "null", "[]"} {
		asked.Schema = schema
		_, err := model.Ask(t.Context(), settings, asked)
		require.ErrorIs(t, err, decisions.ErrBadSchema)
	}
	asked = question()
	for _, invalid := range []*arbitrationv1.Block{
		{},
		{Kind: &arbitrationv1.Block_Picture{}},
		{Kind: &arbitrationv1.Block_PictureLink{}},
	} {
		asked.Content.Blocks[0] = invalid
		_, err := model.Ask(t.Context(), settings, asked)
		require.ErrorIs(t, err, decisions.ErrNoContent)
	}
	assert.Empty(t, api.requests)
}

func TestARequestTheAPIRefusesIsInvalidRequestOnceAndNamesNoKey(t *testing.T) {
	api := &fake{
		status: http.StatusBadRequest,
		answer: `{"error":{"type":"invalid_request_error","message":"could not fetch the image"}}`,
	}
	retried := settings
	retried.Retries = 2

	_, err := api.model(t).Ask(t.Context(), retried, question())

	require.ErrorIs(t, err, decisions.ErrInvalidRequest)
	assert.Len(t, api.requests, 1)
	assert.NotContains(t, err.Error(), key)
	assert.NotContains(t, err.Error(), "could not fetch the image")
}

func TestAnOverloadedAPIIsUnavailable(t *testing.T) {
	api := &fake{
		status: http.StatusInternalServerError,
		answer: `{"error":{"type":"api_error","message":"overloaded"}}`,
	}

	_, err := api.model(t).Ask(t.Context(), settings, question())

	require.ErrorIs(t, err, decisions.ErrUnavailable)
	assert.NotErrorIs(t, err, decisions.ErrInvalidRequest)
	assert.NotContains(t, err.Error(), key)
}

func TestWithNoKeyNothingIsSent(t *testing.T) {
	_, err := openai_model.Unkeyed{}.Ask(t.Context(), settings, question())

	require.ErrorIs(t, err, cpopenai.ErrNoKey)
}

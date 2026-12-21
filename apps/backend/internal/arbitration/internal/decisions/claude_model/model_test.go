package claude_model_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/claude_model"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

const key = "sk-ant-test-key"

var settings = decisions.Settings{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: 5 * time.Second}

type fake struct {
	status   int
	answer   string
	requests []map[string]any
}

func (f *fake) model(t *testing.T) *claude_model.Model {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		var request map[string]any
		assert.NoError(t, json.Unmarshal(body, &request))
		f.requests = append(f.requests, request)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.status)
		_, err = w.Write([]byte(f.answer))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	client, err := cpanthropic.NewClient(cpanthropic.Config{APIKey: key, BaseURL: server.URL})
	require.NoError(t, err)
	return claude_model.New(client)
}

func question() decisions.Question {
	return decisions.Question{
		Task: decisions.Task("example.report"), Subject: "report-1",
		Instructions: []decisions.Instruction{{Text: "Judge it."}, {Text: "# The policy", Cached: true}},
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{
			{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}},
			{Kind: &arbitrationv1.Block_Picture{Picture: &arbitrationv1.Picture{MediaType: "image/png", Data: []byte("png")}}},
		}},
		Schema: `{"type":"object"}`,
	}
}

const answered = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
	"content":[{"type":"thinking","thinking":"","signature":"sig"},{"type":"text","text":"{\"ok\":true}"}],
	"stop_reason":"end_turn",
	"usage":{"input_tokens":3000,"cache_creation_input_tokens":10,"cache_read_input_tokens":2500,"output_tokens":300}}`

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
	assert.Equal(t, "claude-haiku-5-5", api.requests[0]["model"])
}

func TestARefusalTellsItsCategory(t *testing.T) {
	api := &fake{status: http.StatusOK, answer: `{"id":"msg_1","type":"message","role":"assistant",
		"model":"claude-haiku-5-5","content":[],"stop_reason":"refusal",
		"stop_details":{"type":"refusal","category":"general_harms","explanation":""},
		"usage":{"input_tokens":3000,"output_tokens":0}}`}

	reply, err := api.model(t).Ask(t.Context(), settings, question())
	require.NoError(t, err)

	assert.Equal(t, decisions.Refused, reply.Ending())
	assert.Equal(t, "general_harms", reply.Category)
	assert.False(t, reply.Texted)
}

func TestARequestTheAPIRefusesIsInvalidRequestOnceAndNamesNoKey(t *testing.T) {
	api := &fake{
		status: http.StatusBadRequest,
		answer: `{"type":"error","error":{"type":"invalid_request_error","message":"could not fetch the image"}}`,
	}
	retried := settings
	retried.Retries = 2

	_, err := api.model(t).Ask(t.Context(), retried, question())

	require.ErrorIs(t, err, decisions.ErrInvalidRequest)
	assert.Len(t, api.requests, 1)
	assert.NotContains(t, err.Error(), key)
}

func TestAnOverloadedAPIIsUnavailable(t *testing.T) {
	api := &fake{
		status: http.StatusInternalServerError,
		answer: `{"type":"error","error":{"type":"api_error","message":"overloaded"}}`,
	}

	_, err := api.model(t).Ask(t.Context(), settings, question())

	require.ErrorIs(t, err, decisions.ErrUnavailable)
	assert.NotErrorIs(t, err, decisions.ErrInvalidRequest)
	assert.NotContains(t, err.Error(), key)
}

func TestWithNoKeyNothingIsSent(t *testing.T) {
	_, err := claude_model.Unkeyed{}.Ask(t.Context(), settings, question())

	require.ErrorIs(t, err, cpanthropic.ErrNoKey)
}

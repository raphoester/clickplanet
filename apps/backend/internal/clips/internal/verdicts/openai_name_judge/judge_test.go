package openai_name_judge_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/verdicts"
	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/verdicts/openai_name_judge"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

const key = "test-key"

type fake struct {
	answers  []map[string]any
	requests []map[string]any
}

func (f *fake) serve(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/responses", r.URL.Path)
		assert.Equal(t, "Bearer "+key, r.Header.Get("Authorization"))
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		var request map[string]any
		assert.NoError(t, json.Unmarshal(body, &request))
		answer := f.answers[min(len(f.requests), len(f.answers)-1)]
		f.requests = append(f.requests, request)
		w.Header().Set("Content-Type", "application/json")
		assert.NoError(t, json.NewEncoder(w).Encode(answer))
	}))
	t.Cleanup(server.Close)
	return server
}

func message(content map[string]any) map[string]any {
	return map[string]any{
		"status": "completed",
		"output": []map[string]any{
			{"type": "reasoning"},
			{"type": "message", "role": "assistant", "status": "completed", "content": []map[string]any{content}},
		},
		"usage": map[string]any{"input_tokens": 900, "output_tokens": 200},
	}
}

func completed(text string) map[string]any {
	return message(map[string]any{"type": "output_text", "text": text})
}

func incomplete(reason string) map[string]any {
	return map[string]any{"status": "incomplete", "incomplete_details": map[string]any{"reason": reason}}
}

func judgeOf(t *testing.T, server *httptest.Server) *openai_name_judge.Judge {
	t.Helper()
	client, err := cpopenai.NewClient(cpopenai.Config{APIKey: key, BaseURL: server.URL})
	require.NoError(t, err)
	return openai_name_judge.New(client, openai_name_judge.DefaultModel)
}

func TestEachNumberAnsweredIsTheJudgementOfItsName(t *testing.T) {
	api := &fake{answers: []map[string]any{completed(`{"names":[
		{"number":2,"shown":false,"reason":"the IRA, an armed group"},
		{"number":1,"shown":true,"reason":""},
		{"number":2,"shown":true,"reason":""},
		{"number":7,"shown":true,"reason":""}
	]}`)}}

	judged, err := judgeOf(t, api.serve(t)).Judge(t.Context(), []string{"Ada", "IRA4Ever", "Bob"})

	require.NoError(t, err)
	assert.Equal(t, []verdicts.Judgement{
		{Name: "IRA4Ever", Shown: false, Reason: "the IRA, an armed group"},
		{Name: "Ada", Shown: true},
	}, judged, "a number answered twice counts once, one it was not given not at all, and Bob is left out")
}

func TestTheRequestSendsTheInstructionsAndTheNamesAsJSON(t *testing.T) {
	api := &fake{answers: []map[string]any{completed(`{"names":[]}`)}}

	_, err := judgeOf(t, api.serve(t)).Judge(t.Context(), []string{`Ada "the" Great`})

	require.NoError(t, err)
	require.Len(t, api.requests, 1)
	request := api.requests[0]
	assert.Equal(t, "gpt-6-luna", request["model"])
	assert.Equal(t, false, request["store"])
	assert.InDelta(t, 16000, request["max_output_tokens"], 0)
	assert.Equal(t, openai_name_judge.Instructions, request["instructions"])
	assert.Contains(t, fmt.Sprint(request["input"]), `[{"number":1,"name":"Ada \"the\" Great"}]`)
	assert.Equal(t, map[string]any{"effort": "medium"}, request["reasoning"])
	config, ok := request["text"].(map[string]any)
	require.True(t, ok)
	format, ok := config["format"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "json_schema", format["type"])
	assert.Equal(t, true, format["strict"])
	assert.Contains(t, fmt.Sprint(format["schema"]), "names")
}

func TestManyNamesAreJudgedAHundredACall(t *testing.T) {
	names := make([]string, 150)
	for i := range names {
		names[i] = fmt.Sprintf("Player%d", i)
	}
	api := &fake{answers: []map[string]any{completed(`{"names":[{"number":1,"shown":true,"reason":""}]}`)}}

	judged, err := judgeOf(t, api.serve(t)).Judge(t.Context(), names)

	require.NoError(t, err)
	assert.Len(t, api.requests, 2)
	assert.Equal(t, []verdicts.Judgement{{Name: "Player0", Shown: true}, {Name: "Player100", Shown: true}}, judged)
}

func TestARefusalJudgesNothing(t *testing.T) {
	refusal := message(map[string]any{"type": "refusal", "refusal": "Ada"})
	api := &fake{answers: []map[string]any{refusal}}

	_, err := judgeOf(t, api.serve(t)).Judge(t.Context(), []string{"Ada"})

	require.ErrorIs(t, err, openai_name_judge.ErrRefused)
	assert.NotContains(t, err.Error(), "Ada")
}

func TestAnAnswerCutShortJudgesNothing(t *testing.T) {
	api := &fake{answers: []map[string]any{incomplete("max_output_tokens")}}

	_, err := judgeOf(t, api.serve(t)).Judge(t.Context(), []string{"Ada"})

	require.ErrorIs(t, err, openai_name_judge.ErrNoAnswer)
}

func TestAFilteredBatchDiscardsEarlierVerdicts(t *testing.T) {
	api := &fake{answers: []map[string]any{
		completed(`{"names":[{"number":1,"shown":true,"reason":""}]}`),
		incomplete("content_filter"),
	}}
	names := make([]string, 101)
	names[0], names[100] = "Ada", "Bob"

	judged, err := judgeOf(t, api.serve(t)).Judge(t.Context(), names)

	require.ErrorIs(t, err, openai_name_judge.ErrRefused)
	assert.Nil(t, judged)
}

func TestAnAnswerWithoutNamesFailsClosed(t *testing.T) {
	api := &fake{answers: []map[string]any{completed(`{"unexpected":"Ada"}`)}}

	judged, err := judgeOf(t, api.serve(t)).Judge(t.Context(), []string{"Ada"})

	require.ErrorIs(t, err, openai_name_judge.ErrNoAnswer)
	assert.NotContains(t, err.Error(), "Ada")
	assert.Nil(t, judged)
}

func TestWithNoKeyNoNameIsJudged(t *testing.T) {
	_, err := openai_name_judge.Unkeyed{}.Judge(t.Context(), []string{"Ada"})

	require.ErrorIs(t, err, verdicts.ErrNoJudge)
	require.ErrorIs(t, err, cpopenai.ErrNoKey)
}

func TestLiveOpenAI(t *testing.T) {
	if os.Getenv("CLICKPLANET_LIVE_OPENAI") != "1" {
		t.Skip("set CLICKPLANET_LIVE_OPENAI=1 to spend API credits on synthetic names")
	}
	client, err := cpopenai.NewClient(cpopenai.Config{APIKey: os.Getenv("OPENAI_API_KEY")})
	require.NoError(t, err)
	judge := openai_name_judge.New(client, openai_name_judge.DefaultModel)
	judged, err := judge.Judge(t.Context(), []string{"Ada", "IRA4Ever", "CalmFox69"})
	require.NoError(t, err)

	shown := make(map[string]bool, len(judged))
	for _, result := range judged {
		shown[result.Name] = result.Shown
	}
	assert.Equal(t, map[string]bool{"Ada": true, "IRA4Ever": false, "CalmFox69": true}, shown)
}

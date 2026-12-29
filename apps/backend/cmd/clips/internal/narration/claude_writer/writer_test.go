package claude_writer_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration/claude_writer"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration/script_prompt"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

const key = "sk-ant-test-key"

var (
	deadpan = narration.Tone{Name: "deadpan", Brief: "# Deadpan\n\nSay it flat."}
	request = narration.Request{
		Story: posts.Story{
			Front: 2, Since: time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC), Attacker: "pw", Rival: "ru",
			Headline: "TINY PALAU RULES RUSSIA",
		},
		Facts: `{"front":{"front":2,"code":"ru"},"names":{"pw":"Palau","ru":"Russia"}}`, Tone: deadpan, Day: 9,
		Phases: []posts.FrontPhase{{Leader: "pw", Took: 400}},
	}
)

// A stand-in for the Messages API: it keeps each request and answers what it is given.
type fake struct {
	answer   map[string]any
	requests []map[string]any
	headers  []http.Header
}

func (f *fake) client(t *testing.T) *claude_writer.Writer {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		var sent map[string]any
		assert.NoError(t, json.Unmarshal(body, &sent))
		f.requests = append(f.requests, sent)
		f.headers = append(f.headers, r.Header.Clone())
		w.Header().Set("Content-Type", "application/json")
		assert.NoError(t, json.NewEncoder(w).Encode(f.answer))
	}))
	t.Cleanup(server.Close)

	client, err := cpanthropic.NewClient(cpanthropic.Config{APIKey: key, BaseURL: server.URL})
	require.NoError(t, err)
	return claude_writer.New(client)
}

func message(stop, text string) map[string]any {
	return map[string]any{
		"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
		"content":     []map[string]any{{"type": "thinking", "thinking": "", "signature": "sig"}, {"type": "text", "text": text}},
		"stop_reason": stop,
		"usage":       map[string]any{"input_tokens": 3000, "cache_creation_input_tokens": 1000, "cache_read_input_tokens": 0, "output_tokens": 2000},
	}
}

const answered = `{"why":"Say the absurd flat.","title":"DAY 9: PALAU STILL OWNS RUSSIA",` +
	`"lines":[{"phase":1,"text":"Day nine."},{"phase":1,"text":"Palau still owns  Russia."},{"phase":1,"text":"Russia has not commented."}]}`

func TestTheScriptIsTheModelsLinesWithItsTitleAndWhy(t *testing.T) {
	api := &fake{answer: message("end_turn", answered)}

	script, spend, err := api.client(t).Write(t.Context(), narration.Opus, request)

	require.NoError(t, err)
	assert.Equal(t, narration.Script{
		Script: posts.Script{
			Title: "DAY 9: PALAU STILL OWNS RUSSIA", Lines: []string{"Day nine.", "Palau still owns Russia.", "Russia has not commented."},
			Phases: []int{1, 1, 1},
		},
		Why: "Say the absurd flat.",
	}, script)
	// 3,000 in at $4, 1,000 written to the cache at $5, 2,000 out at $20, a million each.
	assert.InDelta(t, 0.012+0.005+0.04, spend.USD, 1e-9)
	assert.Equal(t, "claude-opus-5-5", spend.Model)
}

func TestTheRequestCachesTheInstructionsThenGivesTheToneTheEffortAndTheAnswersShape(t *testing.T) {
	api := &fake{answer: message("end_turn", answered)}

	_, _, err := api.client(t).Write(t.Context(), narration.Opus, request)

	require.NoError(t, err)
	require.Len(t, api.requests, 1)
	sent := api.requests[0]
	assert.Equal(t, "claude-opus-5-5", sent["model"])
	assert.Equal(t, []any{
		map[string]any{"type": "text", "text": claude_writer.Instructions, "cache_control": map[string]any{"type": "ephemeral"}},
		map[string]any{"type": "text", "text": deadpan.Brief},
		map[string]any{"type": "text", "text": claude_writer.Phases},
	}, sent["system"])
	config := sent["output_config"].(map[string]any)
	assert.Equal(t, "high", config["effort"])
	assert.Equal(t, []any{"why", "title", "lines"}, config["format"].(map[string]any)["schema"].(map[string]any)["required"])
	assert.Equal(t, "default", sent["fallbacks"], "a refusal on Opus is served again by Anthropic's fallback")
	assert.Contains(t, api.headers[0].Get("Anthropic-Beta"), "server-side-fallback-2026-07-01")
	assert.NotContains(t, sent, "thinking", "adaptive by default on every writer")

	prompt, err := script_prompt.PromptOf(request)
	require.NoError(t, err)
	assert.Equal(t, prompt, sent["messages"].([]any)[0].(map[string]any)["content"].([]any)[0].(map[string]any)["text"])
}

func TestHaikuHasNoFallbackToAskFor(t *testing.T) {
	api := &fake{answer: message("end_turn", answered)}

	_, spend, err := api.client(t).Write(t.Context(), narration.Haiku, request)

	require.NoError(t, err)
	assert.NotContains(t, api.requests[0], "fallbacks")
	assert.Empty(t, api.headers[0].Get("Anthropic-Beta"))
	assert.InDelta(t, (3000*0.10+1000*0.125+2000*0.50)/1_000_000, spend.USD, 1e-12)
}

func TestThePromptIsTheStoryItsFactsTheDayAndTheEpisodesBefore(t *testing.T) {
	prompt, err := script_prompt.PromptOf(request)
	require.NoError(t, err)

	var written map[string]any
	prompt, _, _ = strings.Cut(prompt, "\n\nThe phases, in time, as JSON:")
	require.NoError(t, json.Unmarshal([]byte(strings.TrimPrefix(prompt, "The story to tell, as JSON:\n\n")), &written))
	assert.Equal(t, map[string]any{
		"story": map[string]any{"attacker": "pw", "rival": "ru", "since": "2026-11-18T09:00:00Z", "headline": "TINY PALAU RULES RUSSIA"},
		"facts": map[string]any{"front": map[string]any{"front": float64(2), "code": "ru"}, "names": map[string]any{"pw": "Palau", "ru": "Russia"}},
		"day":   float64(9), "episodes": []any{},
	}, written)

	_, err = script_prompt.PromptOf(narration.Request{Facts: "not json"})
	assert.ErrorIs(t, err, claude_writer.ErrNoAnswer)
}

func TestARefusalIsNoScriptButItsCostIsKept(t *testing.T) {
	refused := message("refusal", "")
	refused["stop_details"] = map[string]any{"type": "refusal", "category": "general_harms", "explanation": ""}
	api := &fake{answer: refused}

	_, spend, err := api.client(t).Write(t.Context(), narration.Sonnet, request)

	require.ErrorIs(t, err, claude_writer.ErrRefused)
	assert.Contains(t, err.Error(), "general_harms")
	assert.Positive(t, spend.USD)
}

func TestAnAnswerWithNoLineIsNoScript(t *testing.T) {
	api := &fake{answer: message("end_turn", `{"why":"","title":"T","lines":[{"phase":1,"text":"  "}]}`)}

	_, _, err := api.client(t).Write(t.Context(), narration.Opus, request)

	assert.ErrorIs(t, err, claude_writer.ErrNoAnswer)
}

func TestMissingPhasesNeverReachTheWriter(t *testing.T) {
	api := &fake{}
	without := request
	without.Phases = nil

	_, spend, err := api.client(t).Write(t.Context(), narration.Opus, without)

	require.ErrorIs(t, err, narration.ErrNoPhases)
	assert.Empty(t, api.requests)
	assert.Empty(t, spend)
}

func TestPlainLinesWithoutPhaseNumbersAreRefused(t *testing.T) {
	api := &fake{answer: message("end_turn", `{"why":"","title":"DAY 9","lines":["Day nine."]}`)}
	_, _, err := api.client(t).Write(t.Context(), narration.Opus, request)
	require.ErrorIs(t, err, claude_writer.ErrNoAnswer)
}

func TestAWarReportInPhasesIsAskedWithThePhasesRulesAndFactsAndAnswersThePhaseOfEachLine(t *testing.T) {
	inPhases := request
	inPhases.Phases = []posts.FrontPhase{
		{
			Since: time.Date(2026, 12, 1, 13, 15, 0, 0, time.UTC), Until: time.Date(2026, 12, 1, 15, 51, 0, 0, time.UTC), Leader: "tr", Took: 631,
			TookFrom: map[string]int{"gr": 476}, Countries: map[string]int{"gr": 631}, Lost: 409, OthersTook: map[string]int{"gr": 408},
		},
		{
			Since: time.Date(2026, 12, 1, 15, 51, 0, 0, time.UTC), Until: time.Date(2026, 12, 1, 16, 11, 0, 0, time.UTC), Leader: "it", Took: 915,
			TookFrom: map[string]int{"tr": 741}, Countries: map[string]int{"gr": 915}, Lost: 64, OthersTook: map[string]int{"tr": 112},
		},
	}
	api := &fake{answer: message("end_turn", `{"why":"The turn.","title":"DAY 3: ITALY TAKES GREECE",`+
		`"lines":[{"phase":1,"text":"Turkey stormed into Greece."},{"phase":2,"text":" "},{"phase":2,"text":"Then Italy came in."}]}`)}

	script, _, err := api.client(t).Write(t.Context(), narration.Sonnet, inPhases)

	require.NoError(t, err)
	assert.Equal(t, []string{"Turkey stormed into Greece.", "Then Italy came in."}, script.Lines)
	assert.Equal(t, []int{1, 2}, script.Phases)
	sent := api.requests[0]
	assert.Equal(t, map[string]any{"type": "text", "text": claude_writer.Phases}, sent["system"].([]any)[2])
	lines := sent["output_config"].(map[string]any)["format"].(map[string]any)["schema"].(map[string]any)["properties"].(map[string]any)["lines"]
	assert.Equal(t, "object", lines.(map[string]any)["items"].(map[string]any)["type"])
	prompt := sent["messages"].([]any)[0].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	_, phases, found := strings.Cut(prompt, "The phases, in time, as JSON:\n\n")
	require.True(t, found)
	var written []map[string]any
	require.NoError(t, json.Unmarshal([]byte(phases), &written))
	assert.Equal(t, map[string]any{
		"phase": float64(2), "from": "15:51 UTC", "to": "16:11 UTC", "leader": "it", "took": float64(915),
		"tookFrom": map[string]any{"tr": float64(741)}, "countries": map[string]any{"gr": float64(915)}, "lost": float64(64),
		"othersTook": map[string]any{"tr": float64(112)},
	}, written[1])
}

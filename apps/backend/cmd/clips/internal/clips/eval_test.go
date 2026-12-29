package clips_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/clips"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
)

const (
	evalFindings = "testdata/findings.json"
	evalHistory  = "testdata/history.json"
	evalStory    = `{"front":1,"kind":"battle","attacker":"de","rival":"fr","takenFrom":["fr"],"countries":["fr"],` +
		`"headline":"FRANCE FIGHTS BACK","teasers":["THE BATTLE FOR FRANCE"],"call":"PICK A SIDE","look":"flags"}`
	evalLab    = `{"stories":[],"lab":[` + evalStory + `]}`
	evalScript = `{"title":"THE FIGHT FOR FRANCE","lines":[{"phase":1,"text":"Germany took the lead."},{"phase":2,"text":"France took it back."}]}`
)

// Both APIs receive the prompts that production would send. An empty reply stands in for a billing failure.
func evaluationModels(t *testing.T, answer func(provider, prompt string) string) clips.Config {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Input    []struct{ Content []struct{ Text string } }
			Messages []struct {
				Content []struct{ Text string }
			}
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		var reply string
		switch r.URL.Path {
		case "/v1/messages":
			if assert.Len(t, request.Messages, 1) && assert.Len(t, request.Messages[0].Content, 1) {
				reply = answer("anthropic", request.Messages[0].Content[0].Text)
			}
		case "/v1/responses":
			if assert.Len(t, request.Input, 1) && assert.Len(t, request.Input[0].Content, 1) {
				reply = answer("openai", request.Input[0].Content[0].Text)
			}
		default:
			t.Errorf("unexpected call to %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		if reply == "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprint(w, `{"type":"error","error":{"type":"invalid_request_error","message":"private billing details"}}`)
			return
		}
		if r.URL.Path == "/v1/messages" {
			_, _ = fmt.Fprintf(w, `{"type":"message","role":"assistant","content":[{"type":"text","text":%q}],`+
				`"stop_reason":"end_turn","usage":{"input_tokens":1000,"output_tokens":200}}`, reply)
			return
		}
		_, _ = fmt.Fprintf(w, `{"status":"completed","output":[{"type":"message","role":"assistant","status":"completed",`+
			`"content":[{"type":"output_text","text":%q}]}],"usage":{"input_tokens":1000,"output_tokens":200}}`, reply)
	}))
	t.Cleanup(server.Close)

	var config clips.Config
	config.Replay.SSH = "-invalid-host"
	config.Anthropic.APIKey, config.Anthropic.BaseURL = "private-anthropic", server.URL
	config.OpenAI.APIKey, config.OpenAI.BaseURL = "private-openai", server.URL
	return config
}

func TestEvaluationReplaysTheSameRunAndEpisodesThroughBothProviders(t *testing.T) {
	prompts := make(chan string, 4)
	config := evaluationModels(t, func(_, prompt string) string {
		select {
		case prompts <- prompt:
		default:
			t.Error("unexpected extra request during comparison")
		}
		if strings.Contains(prompt, "The phases, in time") {
			assert.Contains(t, prompt, "Germany has a foothold in France.")
			assert.Contains(t, prompt, `"day":9`)
			return evalScript
		}
		assert.Contains(t, prompt, `"now":"2026-11-25T18:00:00Z"`)
		assert.Contains(t, prompt, `"slots":2`)
		assert.Contains(t, prompt, "GERMANY INVADES FRANCE")
		return evalLab
	})
	config.Experiment = "war-report-phased"
	providers := []string{"anthropic", "openai"}
	models := []clips.WriterModel{narration.Sonnet, clips.Luna}

	results, err := clips.Evaluate(t.Context(), evalFindings, evalHistory, config, models)

	require.NoError(t, err)
	require.Len(t, results, 2)
	require.Len(t, prompts, 4)
	editor, writer := <-prompts, <-prompts
	assert.Equal(t, editor, <-prompts)
	assert.Equal(t, writer, <-prompts)
	for i, result := range results {
		assert.Equal(t, providers[i], result.Provider)
		assert.Equal(t, time.Date(2026, 11, 25, 18, 0, 0, 0, time.UTC), result.At)
		assert.True(t, result.Expected)
		assert.False(t, result.Failed(), "%+v", result)
		assert.True(t, result.Editor.Asked)
		assert.True(t, result.Narrator.Asked)
		assert.True(t, result.LabTold)
		assert.Equal(t, 1, result.ValidPicks)
		require.Len(t, result.Picks, 1)
		assert.Contains(t, string(result.Picks[0]), "France took it back.")
		assert.Empty(t, result.Skipped)
		assert.InDelta(t, result.Editor.USD+result.Narrator.USD, result.USD, 1e-10)
		assert.Positive(t, result.USD)
	}
	assert.Equal(t, "claude-haiku-5-5", results[0].Editor.Model)
	assert.Equal(t, "claude-sonnet-5-5", results[0].Narrator.Model)
	assert.Equal(t, "gpt-6-luna", results[1].Editor.Model)
	assert.Equal(t, "gpt-6-luna", results[1].Narrator.Model)
	assert.JSONEq(t, string(results[0].Picks[0]), string(results[1].Picks[0]))
}

func TestEvaluationContinuesAfterABillingErrorAndLeavesPrivateDataOut(t *testing.T) {
	config := evaluationModels(t, func(provider, _ string) string {
		if provider == "anthropic" {
			return ""
		}
		return `{"stories":[` + evalStory + `]}`
	})

	results, err := clips.Evaluate(t.Context(), evalFindings, "", config, []clips.WriterModel{narration.Sonnet, clips.Luna})

	require.NoError(t, err)
	require.Len(t, results, 2)
	assert.True(t, results[0].Failed())
	assert.Contains(t, results[0].Editor.Error, "HTTP 400")
	assert.False(t, results[1].Failed())
	assert.Equal(t, 1, results[1].ValidPicks)
	raw, err := json.Marshal(results)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "private")
}

func TestEvaluationComparesBothOpenAIModelsWithoutContactingClaude(t *testing.T) {
	config := evaluationModels(t, func(provider, prompt string) string {
		assert.Equal(t, "openai", provider)
		if strings.Contains(prompt, "The phases, in time") {
			return evalScript
		}
		return evalLab
	})
	config.Experiment = "war-report-phased"
	models := []clips.WriterModel{clips.Luna, clips.Terra}
	results, err := clips.Evaluate(t.Context(), evalFindings, evalHistory, config, models)
	require.NoError(t, err)
	require.Len(t, results, 2)
	for i, result := range results {
		assert.False(t, result.Failed())
		assert.Equal(t, "openai", result.Provider)
		assert.Equal(t, models[i], result.Model)
		assert.Equal(t, string(models[i]), result.Editor.Model)
		assert.Equal(t, string(models[i]), result.Narrator.Model)
	}
	assert.InDelta(t, 10*results[0].USD, results[1].USD, 1e-10)
}

func TestEvaluationRejectsAHeadlineRepeatedFromHistory(t *testing.T) {
	config := evaluationModels(t, func(_, _ string) string {
		return `{"stories":[` + strings.ReplaceAll(evalStory, "FRANCE FIGHTS BACK", "GERMANY INVADES FRANCE") + `]}`
	})

	results, err := clips.Evaluate(t.Context(), evalFindings, evalHistory, config, []clips.WriterModel{clips.Luna})

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.True(t, results[0].Failed())
	assert.Zero(t, results[0].ValidPicks)
	require.Len(t, results[0].Skipped, 1)
	assert.Contains(t, results[0].Skipped[0], "headline of the last week")
}

func TestEvaluationChecksACarouselsRanksWithoutCallingANarrator(t *testing.T) {
	config := evaluationModels(t, func(_, prompt string) string {
		assert.Contains(t, prompt, "biggest-empires")
		return `{"stories":[],"lab":[{"list":"biggest-empires","hook":"WHO OWNS MOST OF THE WORLD?","ranks":[` +
			`{"code":"fr","line":"OF THE WORLD"},{"code":"de","line":"OF THE WORLD"},{"code":"it","line":"OF THE WORLD"},` +
			`{"code":"pl","line":"OF THE WORLD"},{"code":"es","line":"OF THE WORLD"}]}]}`
	})
	config.Experiment = "carousel"

	results, err := clips.Evaluate(t.Context(), evalFindings, evalHistory, config, []clips.WriterModel{clips.Luna})

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.False(t, results[0].Failed())
	assert.True(t, results[0].LabTold)
	assert.False(t, results[0].Narrator.Asked)
	assert.Equal(t, 1, results[0].ValidPicks)
}

func TestEvaluationFailsForALostExperimentEvenWhenTheControlCanPost(t *testing.T) {
	for name, edition := range map[string]string{
		"omitted":       `{"stories":[` + evalStory + `],"lab":[]}`,
		"missing phase": `{"stories":[` + evalStory + `],"lab":[` + evalStory + `]}`,
	} {
		t.Run(name, func(t *testing.T) {
			config := evaluationModels(t, func(_, prompt string) string {
				if strings.Contains(prompt, "The phases, in time") {
					return `{"title":"THE FIGHT FOR FRANCE","lines":[{"phase":1,"text":"Germany took the lead."}]}`
				}
				return edition
			})
			config.Experiment = "war-report-phased"

			results, err := clips.Evaluate(t.Context(), evalFindings, "", config, []clips.WriterModel{clips.Luna})

			require.NoError(t, err)
			require.Len(t, results, 1)
			assert.True(t, results[0].Failed())
			assert.False(t, results[0].LabTold)
			assert.Equal(t, 1, results[0].ValidPicks)
			if name == "missing phase" {
				assert.Contains(t, results[0].Narrator.Error, "phases are not all told")
				assert.Positive(t, results[0].Narrator.USD)
			}
		})
	}
}

func TestEvaluationDistinguishesSeasonalPicksFromAnEditorsSuccess(t *testing.T) {
	file := filepath.Join(t.TempDir(), "seasonal.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"until":"2026-11-25T18:00:00Z","fronts":[{}],"seasonal":[
		{"title":"FRANCE WINS DAY 8","key":{"flag":"fr","continent":"the world","angle":"round","round":"0.8"}}]}`), 0o600))
	config := evaluationModels(t, func(_, _ string) string { return `{"stories":[],"lab":[]}` })
	for _, count := range []int{1, 2} {
		config.PerRun = count
		results, err := clips.Evaluate(t.Context(), file, "", config, []clips.WriterModel{clips.Luna})
		require.NoError(t, err)
		require.Len(t, results, 1)
		if count == 1 {
			assert.False(t, results[0].Expected)
			assert.False(t, results[0].Editor.Asked)
			assert.False(t, results[0].Failed())
		} else {
			assert.True(t, results[0].Expected)
			assert.True(t, results[0].Editor.Asked)
			assert.True(t, results[0].Failed())
		}
		assert.Zero(t, results[0].ValidPicks)
		assert.Len(t, results[0].Picks, 1)
	}
	config.PerRun, config.Experiment = 1, "war-report-phased"
	_, err := clips.Evaluate(t.Context(), file, "", config, []clips.WriterModel{clips.Luna})
	require.ErrorContains(t, err, "no model slot")
}

func TestInvalidEvaluationInputsMakeNoAPICalls(t *testing.T) {
	config := evaluationModels(t, func(_, _ string) string {
		t.Error("asked a model with invalid inputs")
		return ""
	})
	providers := []clips.WriterModel{clips.Luna}
	_, err := clips.Evaluate(t.Context(), findings(t), "", config, providers)
	require.ErrorContains(t, err, "until")
	for _, raw := range []string{"null", "[] []", "[{}]", `[{"typo":1}]`} {
		path := filepath.Join(t.TempDir(), "history.json")
		require.NoError(t, os.WriteFile(path, []byte(raw), 0o600))
		_, err := clips.Evaluate(t.Context(), evalFindings, path, config, providers)
		require.ErrorContains(t, err, "history")
	}
}

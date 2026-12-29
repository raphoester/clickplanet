package clips_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/clips"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
)

func TestSwitchingProvidersNeverRetriesOrFallsBackToAnotherAccount(t *testing.T) {
	config := evaluationModels(t, func(provider, _ string) string {
		assert.Equal(t, "openai", provider)
		return ""
	})
	config.Replay = serve(t, time.Now()).config().Replay
	config.PerRun, config.LabOff = 3, true
	logger := slog.New(slog.DiscardHandler)
	result, err := clips.Choose(t.Context(), findings(t), config, logger)
	require.NoError(t, err)
	assert.Len(t, result.Chosen, 2)
	assert.Equal(t, "gpt-6-luna", result.Editorial.Spend.Model)
	assert.Contains(t, result.Editorial.Failed, "HTTP 400")

	config.OpenAI.APIKey = ""
	result, err = clips.Choose(t.Context(), findings(t), config, logger)
	require.NoError(t, err)
	assert.Len(t, result.Chosen, 2)
	assert.False(t, result.Editorial.Asked)
	assert.Equal(t, "no OPENAI_API_KEY", result.Editorial.Failed)
}

func TestOnlyAnExplicitInjectionSwitchesTheJobToClaude(t *testing.T) {
	config := evaluationModels(t, func(provider, _ string) string {
		assert.Equal(t, "anthropic", provider)
		return `{"stories":[` + evalStory + `]}`
	})
	config.Replay = clips.ReplayConfig{}
	logger := slog.New(slog.DiscardHandler)
	config.Provider = "typo"
	_, err := clips.Edit(t.Context(), evalFindings, false, config, logger)
	require.ErrorContains(t, err, "unknown clips provider")

	config.Provider = "anthropic"
	trial, err := clips.Edit(t.Context(), evalFindings, false, config, logger)
	require.NoError(t, err)
	assert.Equal(t, "claude-haiku-5-5", trial.Choice.Editorial.Spend.Model)
	require.Len(t, trial.Choice.Chosen, 1)

	config.Anthropic.APIKey = ""
	unkeyed, err := clips.Edit(t.Context(), evalFindings, false, config, logger)
	require.NoError(t, err)
	assert.False(t, unkeyed.Choice.Editorial.Asked)
	assert.Equal(t, "no ANTHROPIC_API_KEY", unkeyed.Choice.Editorial.Failed)
}

func TestPromptOnlyNeverCallsAnAPI(t *testing.T) {
	config := evaluationModels(t, func(_, _ string) string {
		t.Error("asked a model for a dry run")
		return ""
	})
	config.Replay = clips.ReplayConfig{}
	for _, provider := range []string{"", "openai", "anthropic"} {
		config.Provider = provider
		trial, err := clips.Edit(t.Context(), evalFindings, true, config, slog.New(slog.DiscardHandler))
		require.NoError(t, err)
		assert.NotEmpty(t, trial.Prompt)
		assert.NotEmpty(t, trial.Instructions)
		assert.False(t, trial.Choice.Editorial.Asked)
	}
}

func TestTheBenchCanRunWithoutClaudeOrCompareWritersOnTheSameFront(t *testing.T) {
	config := evaluationModels(t, func(provider, prompt string) string {
		if strings.Contains(prompt, "The phases, in time") {
			return evalScript
		}
		assert.Equal(t, "openai", provider)
		return `{"stories":[` + evalStory + `]}`
	})
	bench := clips.BenchConfig{AI: clips.AI{OpenAI: config.OpenAI}, Tones: []string{"storyteller"}}
	single, err := clips.Bench(t.Context(), evalFindings, bench)
	require.NoError(t, err)
	require.Len(t, single.Entries, 1)
	assert.Equal(t, narration.Luna, single.Entries[0].Model)

	bench.Models = []clips.WriterModel{clips.Luna, clips.Terra}
	compared, err := clips.Bench(t.Context(), evalFindings, bench)
	require.NoError(t, err)
	require.Len(t, compared.Entries, 2)
	assert.Equal(t, "gpt-6-luna", compared.Entries[0].Spend.Model)
	assert.Equal(t, "gpt-6.1-terra", compared.Entries[1].Spend.Model)

	bench.Models = []clips.WriterModel{narration.Sonnet, clips.Luna}
	_, err = clips.Bench(t.Context(), evalFindings, bench)
	require.ErrorContains(t, err, "no ANTHROPIC_API_KEY")
	bench.Anthropic = config.Anthropic
	mixed, err := clips.Bench(t.Context(), evalFindings, bench)
	require.NoError(t, err)
	require.Len(t, mixed.Entries, 2)
	assert.Equal(t, mixed.Entries[0].Story, mixed.Entries[1].Story)
	assert.Equal(t, "claude-sonnet-5-5", mixed.Entries[0].Spend.Model)
	assert.Equal(t, "gpt-6-luna", mixed.Entries[1].Spend.Model)
	for _, entry := range mixed.Entries {
		assert.Empty(t, entry.Failed)
		assert.Empty(t, entry.ValidationWarning)
	}
}

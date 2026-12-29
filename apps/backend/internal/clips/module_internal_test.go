package clips

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/verdicts/claude_name_judge"
	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/verdicts/openai_name_judge"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

func TestNameJudgeBuildsOnlyTheSelectedAdapter(t *testing.T) {
	config := NameJudgeConfig{
		OpenAI:    cpopenai.Config{APIKey: "test", BaseURL: "http://127.0.0.1:1"},
		Anthropic: cpanthropic.Config{APIKey: "test", BaseURL: "http://127.0.0.1:1"},
	}
	for _, provider := range []string{"", "openai", "anthropic"} {
		config.Provider = provider
		judge, err := nameJudgeOf(config)
		require.NoError(t, err)
		model, err := config.model()
		require.NoError(t, err)
		if provider == "anthropic" {
			assert.IsType(t, &claude_name_judge.Judge{}, judge)
			assert.Equal(t, claude_name_judge.DefaultModel, model)
		} else {
			assert.IsType(t, &openai_name_judge.Judge{}, judge)
			assert.Equal(t, openai_name_judge.DefaultModel, model)
		}
	}
}

func TestNameJudgeNeverUsesTheOtherKey(t *testing.T) {
	for _, config := range []NameJudgeConfig{
		{Anthropic: cpanthropic.Config{APIKey: "test"}},
		{Provider: "openai", Anthropic: cpanthropic.Config{APIKey: "test"}},
		{Provider: "anthropic", OpenAI: cpopenai.Config{APIKey: "test"}},
	} {
		assert.False(t, config.keyed())
		judge, err := nameJudgeOf(config)
		require.NoError(t, err)
		if config.Provider == "anthropic" {
			assert.IsType(t, claude_name_judge.Unkeyed{}, judge)
		} else {
			assert.IsType(t, openai_name_judge.Unkeyed{}, judge)
		}
	}
}

func TestNameJudgeRejectsUnknownProvidersAndMismatchedModels(t *testing.T) {
	for _, config := range []NameJudgeConfig{
		{Provider: "unknown"},
		{Model: claude_name_judge.DefaultModel},
		{Provider: "openai", Model: claude_name_judge.DefaultModel},
		{Provider: "anthropic", Model: openai_name_judge.DefaultModel},
	} {
		require.ErrorContains(t, ModuleConfig{Judge: config}.Validate(), "clips.judge.")
		_, err := nameJudgeOf(config)
		require.Error(t, err)
	}
}

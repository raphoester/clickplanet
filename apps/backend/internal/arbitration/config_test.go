package arbitration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/claude_model"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/openai_model"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

func TestTheProviderMustMatchTheDefaultAndEveryNamedTask(t *testing.T) {
	luna := TaskConfig{Model: "gpt-6-luna", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute}
	haiku := TaskConfig{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute}
	config := Config{
		Database: cppg.Config{Host: "localhost", Port: "5432", User: "test", DBName: "test", Schema: "arbitration", SSLMode: "disable"},
		Redis:    cpredis.Config{Address: "localhost:6379"},
		Defaults: luna, Tasks: TasksConfig{"example.report": luna},
	}
	require.NoError(t, config.Validate())
	config.Provider = "other"
	require.ErrorContains(t, config.Validate(), "unknown arbitration provider")
	config.Provider = "openai"
	config.Tasks["example.report"] = haiku
	require.ErrorContains(t, config.Validate(), "arbitration.tasks.example.report")
	config.Provider = "anthropic"
	require.ErrorContains(t, config.Validate(), "arbitration.defaults")
	config.Defaults = haiku
	require.NoError(t, config.Validate())
	config.Tasks["example.report"] = luna
	require.ErrorContains(t, config.Validate(), "arbitration.tasks.example.report")
	config.Provider = ""
	require.ErrorContains(t, config.Validate(), "arbitration.defaults")
}

func TestOnlyTheSelectedProviderIsWiredEvenWhenItsKeyIsMissing(t *testing.T) {
	both := Config{
		OpenAI:    cpopenai.Config{APIKey: "test-key"},    //nolint:gosec // test client only.
		Anthropic: cpanthropic.Config{APIKey: "test-key"}, //nolint:gosec // test client only.
	}
	for _, provider := range []string{"", "openai", "anthropic"} {
		config := both
		config.Provider = provider
		keyed, err := modelOf(config)
		require.NoError(t, err)
		want := cpopenai.ErrNoKey
		if provider == "anthropic" {
			require.IsType(t, &claude_model.Model{}, keyed)
			config.Anthropic = cpanthropic.Config{}
			want = cpanthropic.ErrNoKey
		} else {
			require.IsType(t, &openai_model.Model{}, keyed)
			config.OpenAI = cpopenai.Config{}
		}

		unkeyed, err := modelOf(config)
		require.NoError(t, err)
		_, err = unkeyed.Ask(t.Context(), decisions.Settings{}, decisions.Question{})
		require.ErrorIs(t, err, want)
	}
	_, err := modelOf(Config{Provider: "other"})
	require.Error(t, err)
}

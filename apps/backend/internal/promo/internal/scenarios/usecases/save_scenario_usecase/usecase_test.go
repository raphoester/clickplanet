package save_scenario_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/usecases/save_scenario_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func arrange(t *testing.T) (*scenarios.MemoryStore, save_scenario_usecase.UseCase) {
	t.Helper()
	store, running := scenarios.NewMemoryStore(scenarios.TestFlagWaiting()), sequences.NewMemoryStore()
	for i, step := range []int{0, 1, 1} {
		sequence := sequences.Start(sequences.SequenceID{15: byte(i + 1)}, sequences.AccountID{15: byte(i + 1)}, "flag-waiting",
			now, now)
		for range step {
			sequence = sequence.Moved(now, 2)
		}
		require.NoError(t, running.Save(t.Context(), sequence))
	}
	return store, save_scenario_usecase.New(store, running, cptime.NewFixedClock(now))
}

func TestADryRunSaysWhatChangesAndWhoItEndsSavingNothing(t *testing.T) {
	store, useCase := arrange(t)
	edited := scenarios.TestFlagWaiting()
	edited.Steps = edited.Steps[:1]
	edited.Steps[0].Wait = time.Hour

	out, err := useCase.Execute(t.Context(), save_scenario_usecase.In{Scenario: edited, DryRun: true})
	require.NoError(t, err)

	assert.Equal(t, []string{"step 1 wait: 2h0m0s → 1h0m0s", "step 2 removed"}, out.Changes)
	assert.Empty(t, out.Refusals)
	assert.Equal(t, 3, out.Running)
	assert.Equal(t, 2, out.Ending, "the two waiting on the second step")
	kept, err := store.Scenario(t.Context(), "flag-waiting")
	require.NoError(t, err)
	assert.Equal(t, scenarios.TestFlagWaiting(), kept.TakeSnapshot(), "nothing saved")
}

func TestASaveReplacesTheScenarioWhole(t *testing.T) {
	store, useCase := arrange(t)
	edited := scenarios.TestFlagWaiting()
	edited.On = false

	out, err := useCase.Execute(t.Context(), save_scenario_usecase.In{Scenario: edited})
	require.NoError(t, err)

	assert.Equal(t, []string{"on: on → off"}, out.Changes)
	kept, err := store.Scenario(t.Context(), "flag-waiting")
	require.NoError(t, err)
	assert.False(t, kept.On())
}

func TestARefusedScenarioIsNamedByADryRunAndRefusedByASave(t *testing.T) {
	store, useCase := arrange(t)
	broken := scenarios.TestFlagWaiting()
	broken.Name = "a-new-one"
	broken.Steps[0].Words = map[scenarios.Tag]scenarios.WordsSnapshot{}

	out, err := useCase.Execute(t.Context(), save_scenario_usecase.In{Scenario: broken, DryRun: true})
	require.NoError(t, err)
	assert.Equal(t, []string{"step 1: no words in English, which a player reads when its language has none"}, out.Refusals)
	assert.Equal(t, []string{"a new scenario, a-new-one, over flag-waiting, on, with 2 steps"}, out.Changes)

	_, err = useCase.Execute(t.Context(), save_scenario_usecase.In{Scenario: broken})
	require.ErrorIs(t, err, scenarios.ErrInvalidScenario)
	_, err = store.Scenario(t.Context(), "a-new-one")
	assert.ErrorIs(t, err, scenarios.ErrUnknownScenario, "nothing saved")
}

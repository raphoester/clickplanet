package schedule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
)

var modules = []schedule.Keeper{
	schedule.FakeKeeper{Module: "planet", Sets: []schedule.SetName{"default", "rush"}},
	schedule.FakeKeeper{Module: "the missions", Sets: []schedule.SetName{"default"}},
	schedule.FakeKeeper{Module: "the antibot", Err: schedule.ErrNoSets},
}

func TestASetOneModuleKeepsIsPlayable(t *testing.T) {
	assert.NoError(t, schedule.Playable(t.Context(), "rush", modules...))
}

func TestASetNoModuleKeepsIsATypoNamingEachModuleThatHasSets(t *testing.T) {
	err := schedule.Playable(t.Context(), "rusj", modules...)

	require.ErrorIs(t, err, schedule.ErrUnknownSet)
	assert.ErrorContains(t, err, `planet keeps no rule set of this name: "rusj"`)
	assert.ErrorContains(t, err, `the missions keeps no rule set of this name: "rusj"`)
	assert.NotErrorIs(t, err, schedule.ErrNoSets, "an antibot that is off keeps no set, and lacks none")
}

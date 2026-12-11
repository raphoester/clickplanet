package arrows_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
)

var before = arrows.Map{
	Modules: []string{"chat", "planet", "player", "support"},
	Arrows: []arrows.Arrow{
		{From: "chat", To: "planet", Kind: arrows.Calls, Items: []string{"InternalService/GetAllegianceOf"}},
		{From: "chat", To: "player", Kind: arrows.Hears, Items: []string{"PlayerForgotten", "PlayerNamed"}},
		{From: "support", To: "player", Kind: arrows.Calls, Items: []string{"InternalService/GetPlayers"}},
		{From: "planet", To: "player", Kind: arrows.Hears, Items: []string{"PlayerForgotten"}},
	},
}

var after = arrows.Map{
	Modules: []string{"chat", "planet", "player", "support", "vandalsquad"},
	Arrows: []arrows.Arrow{
		{From: "chat", To: "player", Kind: arrows.Hears, Items: []string{"PlayerForgotten", "PlayerLeaving"}},
		{From: "chat", To: "support", Kind: arrows.Calls, Items: []string{"InternalService/DecideReport"}},
		{From: "support", To: "player", Kind: arrows.Calls, Items: []string{"InternalService/GetPlayers"}},
		{From: "planet", To: "player", Kind: arrows.Hears, Items: []string{"PlayerForgotten"}},
	},
}

func TestAComparisonTellsEachArrowNewRemovedOrChanged(t *testing.T) {
	comparison := arrows.Compare(before, after)

	assert.Equal(t, []arrows.Change{
		{Arrow: before.Arrows[0], Status: arrows.Removed, Removed: []string{"InternalService/GetAllegianceOf"}},
		{Arrow: after.Arrows[0], Status: arrows.Changed, Added: []string{"PlayerLeaving"}, Removed: []string{"PlayerNamed"}},
		{Arrow: after.Arrows[1], Status: arrows.Added, Added: []string{"InternalService/DecideReport"}},
	}, comparison.Moved())
	assert.Equal(t, []string{"vandalsquad"}, comparison.ModulesAdded)
	assert.False(t, comparison.Empty())
}

func TestTheLocalMapKeepsTheModulesWhoseArrowsMovedAndWhatTheyPointTo(t *testing.T) {
	local := arrows.Compare(before, after).Local()

	assert.Equal(t, []string{"chat", "planet", "player", "support", "vandalsquad"}, local.Modules)
	for _, change := range local.Changes {
		assert.Contains(t, []string{"chat", "vandalsquad"}, change.Arrow.From)
	}
}

func TestTheSameMapTwiceChangesNothing(t *testing.T) {
	assert.True(t, arrows.Compare(after, after).Empty())
}

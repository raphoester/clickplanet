package arrows_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
)

func TestTheMapNamesEachPatternBetweenTheModules(t *testing.T) {
	m, err := arrows.Read("testdata/backend")

	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c"}, m.Modules)
	assert.Equal(t, []arrows.Arrow{
		{From: "a", To: "b", Kind: arrows.Calls, Items: []string{"InternalService/GetThing"}},
		{From: "a", To: "b", Kind: arrows.Commands, Items: []string{"DoIt"}},
		{From: "a", To: "b", Kind: arrows.Hears, Items: []string{"Happened"}},
		{From: "a", To: "flags", Kind: arrows.Shared, Items: []string{"cpflags"}},
		{From: "c", To: "b", Kind: arrows.Speaks, Items: []string{"Shape"}},
	}, m.Arrows)
}

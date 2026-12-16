package save_rules_usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules/usecases/save_rules_usecase"
)

type store struct{ saved []clash.Rules }

func (s *store) Save(_ context.Context, kept clash.Rules) error {
	s.saved = append(s.saved, kept)
	return nil
}

func TestRulesThatPlayAreKept(t *testing.T) {
	kept := &store{}
	in := &clashesv1.Rules{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 4, FreeOrganised: 3, FreeJoined: 10, StartDelayMs: 5000,
		Games: []minigamesv1.Game{minigamesv1.Game_GAME_FLAG, minigamesv1.Game_GAME_LOOP},
	}

	require.NoError(t, save_rules_usecase.New(kept).Execute(t.Context(), in))

	require.Len(t, kept.saved, 1)
	assert.Equal(t, uint32(1000), kept.saved[0].Snapshot().MostBet)
	assert.Equal(t, []clash.Game{clash.GameFlag, clash.GameLoop}, kept.saved[0].Snapshot().Games)
}

func TestRulesThatCannotPlayAreRefused(t *testing.T) {
	kept := &store{}

	err := save_rules_usecase.New(kept).Execute(t.Context(), &clashesv1.Rules{MostBet: 1000})

	require.ErrorIs(t, err, clash.ErrInvalidRules)
	assert.Empty(t, kept.saved)
}

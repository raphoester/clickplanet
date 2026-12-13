package save_rules_usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules/usecases/save_rules_usecase"
)

type store struct{ saved []lobby.Rules }

func (s *store) Save(_ context.Context, kept lobby.Rules) error {
	s.saved = append(s.saved, kept)
	return nil
}

func TestRulesThatPlayAreKept(t *testing.T) {
	kept := &store{}
	in := &lobbiesv1.Rules{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 4, FreeOrganised: 3, FreeJoined: 10, StartDelayMs: 5000,
	}

	require.NoError(t, save_rules_usecase.New(kept).Execute(t.Context(), in))

	require.Len(t, kept.saved, 1)
	assert.Equal(t, uint32(1000), kept.saved[0].Snapshot().MostBet)
}

func TestRulesThatCannotPlayAreRefused(t *testing.T) {
	kept := &store{}

	err := save_rules_usecase.New(kept).Execute(t.Context(), &lobbiesv1.Rules{MostBet: 1000})

	require.ErrorIs(t, err, lobby.ErrInvalidRules)
	assert.Empty(t, kept.saved)
}

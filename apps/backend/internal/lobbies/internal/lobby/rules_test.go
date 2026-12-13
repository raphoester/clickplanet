package lobby_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

func TestRulesThatCannotPlayAreRefused(t *testing.T) {
	good := rules(t).Snapshot()
	for name, change := range map[string]func(*lobby.RulesSnapshot){
		"a whole region":  func(s *lobby.RulesSnapshot) { s.RegionSharePercent = 100 },
		"an empty region": func(s *lobby.RulesSnapshot) { s.LeastRegionTiles = 0 },
		"no bet":          func(s *lobby.RulesSnapshot) { s.MostBet = 0 },
		"a huge bet":      func(s *lobby.RulesSnapshot) { s.MostBet = 1001 },
		"no team":         func(s *lobby.RulesSnapshot) { s.MostTeamSize = 0 },
		"one country":     func(s *lobby.RulesSnapshot) { s.MostCountries = 1 },
		"a long wait":     func(s *lobby.RulesSnapshot) { s.StartDelay = 2 * time.Minute },
	} {
		bad := good
		change(&bad)
		_, err := lobby.RulesOf(bad)
		require.ErrorIs(t, err, lobby.ErrInvalidRules, name)
	}
}

func TestOnlyALevelAtTheRuleOrganises(t *testing.T) {
	require.ErrorIs(t, rules(t).CheckOrganiser(11), lobby.ErrLevel)
	require.NoError(t, rules(t).CheckOrganiser(12))
}

func TestTheDaysFreeBattlesAreCounted(t *testing.T) {
	require.NoError(t, rules(t).CheckOrganise(lobby.Allowance{Organised: 2, Joined: 30}))
	require.ErrorIs(t, rules(t).CheckOrganise(lobby.Allowance{Organised: 3}), lobby.ErrDailyLimit)
	require.NoError(t, rules(t).CheckJoin(lobby.Allowance{Organised: 9, Joined: 9}))
	require.ErrorIs(t, rules(t).CheckJoin(lobby.Allowance{Joined: 10}), lobby.ErrDailyLimit)
}

func TestTheGameDayEndsAt21UTC(t *testing.T) {
	start, end := lobby.GameDay(time.Date(2026, 12, 13, 20, 59, 0, 0, time.UTC))
	assert.Equal(t, time.Date(2026, 12, 12, 21, 0, 0, 0, time.UTC), start)
	assert.Equal(t, time.Date(2026, 12, 13, 21, 0, 0, 0, time.UTC), end)

	start, end = lobby.GameDay(time.Date(2026, 12, 13, 21, 0, 0, 0, time.UTC))
	assert.Equal(t, time.Date(2026, 12, 13, 21, 0, 0, 0, time.UTC), start)
	assert.Equal(t, time.Date(2026, 12, 14, 21, 0, 0, 0, time.UTC), end)
}

func TestARegionsCentreIsItsTileNearestItsMiddle(t *testing.T) {
	region, err := lobby.RegionOf("earth-2", 173, []lobby.GroundTile{
		{Tile: 1, Point: lobby.Vec3{X: 1}, Inside: true},
		{Tile: 2, Point: lobby.Vec3{X: 0.8, Y: 0.6}, Inside: true},
		{Tile: 3, Point: lobby.Vec3{X: 0.6, Y: 0.8}, Inside: true},
		{Tile: 4, Point: lobby.Vec3{Y: 1}, Inside: false},
	}, 2)

	require.NoError(t, err)
	assert.Equal(t, lobby.Region{Board: "earth-2", Province: 173, Tiles: 3, Held: 2, Centre: 2}, region)
	_, err = lobby.RegionOf("earth-2", 173, nil, 0)
	require.ErrorIs(t, err, lobby.ErrRegion)
}

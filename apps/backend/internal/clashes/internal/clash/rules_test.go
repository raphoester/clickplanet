package clash_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

func TestRulesThatCannotPlayAreRefused(t *testing.T) {
	good := rules(t).Snapshot()
	for name, change := range map[string]func(*clash.RulesSnapshot){
		"a whole region":  func(s *clash.RulesSnapshot) { s.RegionSharePercent = 100 },
		"an empty region": func(s *clash.RulesSnapshot) { s.LeastRegionTiles = 0 },
		"no bet":          func(s *clash.RulesSnapshot) { s.MostBet = 0 },
		"a huge bet":      func(s *clash.RulesSnapshot) { s.MostBet = 1001 },
		"no team":         func(s *clash.RulesSnapshot) { s.MostTeamSize = 0 },
		"one country":     func(s *clash.RulesSnapshot) { s.MostCountries = 1 },
		"five countries":  func(s *clash.RulesSnapshot) { s.MostCountries = 5 },
		"a long wait":     func(s *clash.RulesSnapshot) { s.StartDelay = 2 * time.Minute },
		"no game":         func(s *clash.RulesSnapshot) { s.Games = nil },
		"a game twice":    func(s *clash.RulesSnapshot) { s.Games = []clash.Game{clash.GameLoop, clash.GameLoop} },
		"an unknown game": func(s *clash.RulesSnapshot) { s.Games = []clash.Game{clash.GamePlane, ""} },
	} {
		bad := good
		change(&bad)
		_, err := clash.RulesOf(bad)
		require.ErrorIs(t, err, clash.ErrInvalidRules, name)
	}
}

func TestOnlyALevelAtTheRuleOrganises(t *testing.T) {
	require.ErrorIs(t, rules(t).CheckOrganiser(11), clash.ErrLevel)
	require.NoError(t, rules(t).CheckOrganiser(12))
}

func TestTheDaysFreeClashesAreCounted(t *testing.T) {
	require.NoError(t, rules(t).CheckOrganise(clash.Allowance{Organised: 2, Joined: 30}))
	require.ErrorIs(t, rules(t).CheckOrganise(clash.Allowance{Organised: 3}), clash.ErrDailyLimit)
	require.NoError(t, rules(t).CheckJoin(clash.Allowance{Organised: 9, Joined: 9}))
	require.ErrorIs(t, rules(t).CheckJoin(clash.Allowance{Joined: 10}), clash.ErrDailyLimit)
}

func TestTheGameDayEndsAt21UTC(t *testing.T) {
	start, end := clash.GameDay(time.Date(2026, 12, 13, 20, 59, 0, 0, time.UTC))
	assert.Equal(t, time.Date(2026, 12, 12, 21, 0, 0, 0, time.UTC), start)
	assert.Equal(t, time.Date(2026, 12, 13, 21, 0, 0, 0, time.UTC), end)

	start, end = clash.GameDay(time.Date(2026, 12, 13, 21, 0, 0, 0, time.UTC))
	assert.Equal(t, time.Date(2026, 12, 13, 21, 0, 0, 0, time.UTC), start)
	assert.Equal(t, time.Date(2026, 12, 14, 21, 0, 0, 0, time.UTC), end)
}

func TestARegionsCentreIsItsTileNearestItsMiddle(t *testing.T) {
	region, err := clash.RegionOf("earth-2", 173, []clash.GroundTile{
		{Tile: 1, Point: clash.Vec3{X: 1}, Inside: true},
		{Tile: 2, Point: clash.Vec3{X: 0.8, Y: 0.6}, Inside: true},
		{Tile: 3, Point: clash.Vec3{X: 0.6, Y: 0.8}, Inside: true},
		{Tile: 4, Point: clash.Vec3{Y: 1}, Inside: false},
	}, 2)

	require.NoError(t, err)
	assert.Equal(t, clash.Region{Board: "earth-2", Province: 173, Tiles: 3, Held: 2, Centre: 2}, region)
	_, err = clash.RegionOf("earth-2", 173, nil, 0)
	require.ErrorIs(t, err, clash.ErrRegion)
}

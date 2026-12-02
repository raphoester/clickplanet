package get_flag_mission_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/days"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/days/inmemory_day_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/inmemory_flag_day_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/get_flag_mission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type fixedPlanet struct{}

func (fixedPlanet) World(context.Context) (flagmissions.World, error) {
	return flagmissions.World{
		Territories:  []flagmissions.Territory{{Flag: "dz", Tiles: 9_000}},
		CountrySizes: []flagmissions.Holding{{Country: "br", Tiles: 9_000}},
	}, nil
}

type pledges map[flagmissions.AccountID]string

func (p pledges) FlagOf(_ context.Context, account flagmissions.AccountID) (string, error) {
	return p[account], nil
}

var (
	now      = time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	ada      = flagmissions.AccountID{15: 1}
	bob      = flagmissions.AccountID{15: 2}
	standing = flagmissions.TestingStanding(map[string]uint32{"pl": 200, "fr": 100})
)

func setUp(allegiances flagmissions.Allegiances, standing flagmissions.Standing, clock cptime.Clock, told ...days.Day) *get_flag_mission_usecase.UseCase {
	calendar := inmemory_day_store.New(told...)
	return get_flag_mission_usecase.New(calendar, clock, flagmissions.NewBriefing(
		inmemory_flag_day_store.New(), calendar, fixedPlanet{}, flagmissions.NewFixedStandings(standing), allegiances,
		flagmissions.NewFixedSizings(flagmissions.TestingSizing()), clock,
	))
}

func TestThePlayersOfAFlagShareItsMission(t *testing.T) {
	useCase := setUp(pledges{ada: "fr", bob: "fr"}, standing, cptime.NewFixedClock(now), days.TestingDayAt(now))

	adas, err := useCase.Execute(t.Context(), get_flag_mission_usecase.In{Account: ada})
	require.NoError(t, err)
	bobs, err := useCase.Execute(t.Context(), get_flag_mission_usecase.In{Account: bob})
	require.NoError(t, err)

	world, err := fixedPlanet{}.World(t.Context())
	require.NoError(t, err)
	assert.Equal(t, flagmissions.Draw(days.TestingDayAt(now), "fr", world, standing, flagmissions.Day{}, flagmissions.TestingSizing()).Snapshot(), adas.Flag.Snapshot())
	assert.Equal(t, adas.Flag.Snapshot(), bobs.Flag.Snapshot())
}

func TestWithNoFlagPledgedThereIsNoFlagMission(t *testing.T) {
	useCase := setUp(pledges{}, standing, cptime.NewFixedClock(now), days.TestingDayAt(now))

	out, err := useCase.Execute(t.Context(), get_flag_mission_usecase.In{Account: ada})

	require.NoError(t, err)
	_, ok := out.Flag.Status()
	assert.False(t, ok)
}

func TestWhileTheSeasonsTableWaitsForARoundThereIsNoFlagMissionYet(t *testing.T) {
	unsettled := flagmissions.StandingOf(flagmissions.StandingSnapshot{Points: map[string]uint32{"fr": 100}})
	useCase := setUp(pledges{ada: "fr"}, unsettled,
		cptime.NewFixedClock(days.TestingDayAt(now).Snapshot().StartsAt.Add(time.Second)), days.TestingDayAt(now))

	out, err := useCase.Execute(t.Context(), get_flag_mission_usecase.In{Account: ada})

	require.NoError(t, err)
	assert.Equal(t, get_flag_mission_usecase.Out{}, out)
}

func TestNoFlagMissionWhenNoDayRuns(t *testing.T) {
	useCase := setUp(pledges{ada: "fr"}, standing, cptime.NewFixedClock(now))

	out, err := useCase.Execute(t.Context(), get_flag_mission_usecase.In{Account: ada})

	require.NoError(t, err)
	assert.Equal(t, get_flag_mission_usecase.Out{}, out)
}

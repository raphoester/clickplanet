package get_missions_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/inmemory_mission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/get_missions_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type fixedPlanet struct{}

func (fixedPlanet) World(context.Context) (missions.World, error) {
	return missions.World{
		Territories: []missions.Territory{{Flag: "dz", Tiles: 9_000}}, CountrySizes: []missions.Holding{{Country: "br", Tiles: 9_000}},
	}, nil
}

type pledges map[missions.AccountID]string

func (p pledges) FlagOf(_ context.Context, account missions.AccountID) (string, error) {
	return p[account], nil
}

var (
	now   = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	ada   = missions.AccountID{15: 1}
	bob   = missions.AccountID{15: 2}
	rules = missions.Rules{MaxDonePerDay: 5, Open: 3}
)

func setUp(allegiances missions.Allegiances, rules missions.Rules) (*get_missions_usecase.UseCase, *inmemory_mission_store.Store) {
	store := inmemory_mission_store.New()
	read := func() missions.Rules { return rules }
	return get_missions_usecase.New(cptime.NewFixedClock(now), missions.NewBriefing(store, fixedPlanet{}, allegiances, read), read), store
}

func TestTheFirstReadDrawsTheOpenMissionsForThePledgedFlag(t *testing.T) {
	useCase, _ := setUp(pledges{ada: "fr"}, rules)

	out, err := useCase.Execute(t.Context(), get_missions_usecase.In{Account: ada})

	require.NoError(t, err)
	world, err := fixedPlanet{}.World(t.Context())
	require.NoError(t, err)
	statuses := out.Slate.Statuses(now)
	require.Len(t, statuses, 3)
	first := missions.Draw(ada, 1, "fr", world, nil).Snapshot()
	assert.Equal(t, first, statuses[0].Mission)
	assert.Equal(t, now, out.At)
	assert.Equal(t, rules, out.Rules)
	kinds := cpcolls.NewSet[missions.Kind]()
	for _, status := range statuses {
		kinds.Add(missions.MissionOrderKind(status.Mission.Order))
	}
	assert.Equal(t, 3, kinds.Len(), "three of three kinds")
}

func TestTheMissionsStayTheOnesDrawnWhateverIsPledgedSince(t *testing.T) {
	pledged := pledges{ada: "fr"}
	useCase, _ := setUp(pledged, rules)
	first, err := useCase.Execute(t.Context(), get_missions_usecase.In{Account: ada})
	require.NoError(t, err)
	pledged[ada] = "de"

	out, err := useCase.Execute(t.Context(), get_missions_usecase.In{Account: ada})

	require.NoError(t, err)
	assert.Equal(t, first.Slate.Snapshot(), out.Slate.Snapshot())
}

func TestWithNoFlagPledgedThereAreNoMissions(t *testing.T) {
	useCase, _ := setUp(pledges{}, rules)

	out, err := useCase.Execute(t.Context(), get_missions_usecase.In{Account: ada})

	require.NoError(t, err)
	assert.Empty(t, out.Slate.Statuses(now))
}

func TestIneligiblePledgeHidesAnExistingSlateWithoutRerollingIt(t *testing.T) {
	eligible := pledges{ada: "fr"}
	useCase, _ := setUp(eligible, rules)
	read := func() missions.Slate {
		t.Helper()
		out, err := useCase.Execute(t.Context(), get_missions_usecase.In{Account: ada})
		require.NoError(t, err)
		return out.Slate
	}
	first := read()
	require.NotEmpty(t, first.Statuses(now))
	eligible[ada] = ""
	require.Empty(t, read().Statuses(now))
	eligible[ada] = "fr"
	require.Equal(t, first.Snapshot(), read().Snapshot())
}

func TestEachPlayerHasMissionsOfItsOwn(t *testing.T) {
	useCase, _ := setUp(pledges{ada: "fr", bob: "fr"}, rules)

	adas, err := useCase.Execute(t.Context(), get_missions_usecase.In{Account: ada})
	require.NoError(t, err)
	bobs, err := useCase.Execute(t.Context(), get_missions_usecase.In{Account: bob})
	require.NoError(t, err)

	assert.NotEqual(t, adas.Slate.Statuses(now), bobs.Slate.Statuses(now))
}

func TestNoMissionIsDrawnWhileTheRulesAreOff(t *testing.T) {
	paused := missions.Rules{Off: true, MaxDonePerDay: 5, Open: 3}
	useCase, _ := setUp(pledges{ada: "fr"}, paused)

	out, err := useCase.Execute(t.Context(), get_missions_usecase.In{Account: ada})

	require.NoError(t, err)
	assert.Empty(t, out.Slate.Statuses(now))
	assert.True(t, out.Rules.Off)
}

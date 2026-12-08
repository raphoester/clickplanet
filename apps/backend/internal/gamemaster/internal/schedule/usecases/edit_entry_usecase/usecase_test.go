package edit_entry_usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/inmemory_arena_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/inmemory_moment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/inmemory_entry_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/edit_entry_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/inmemory_season_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	madeAt = time.Date(2026, 10, 31, 19, 0, 0, 0, time.UTC)
	finale = madeAt.Add(2 * time.Hour)
	first  = schedule.EntryID(uuid.UUID{15: 1})
	all    = []schedule.Keeper{schedule.FakeKeeper{Module: "planet", Sets: []schedule.SetName{"rush", "calm"}}}
)

func kept(t *testing.T) *inmemory_entry_store.Store {
	t.Helper()

	store := inmemory_entry_store.New()
	entry, err := schedule.NewEntry(first, schedule.Draft{
		Set: "rush", Kind: schedule.Battle, StartsAt: finale, EndsAt: finale.Add(2 * time.Hour), Priority: 1, Times: 3,
	}, madeAt)
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), entry))
	return store
}

// planned is the planner at now, the use case's time.
func planned(seasons *inmemory_season_store.Store, entries *inmemory_entry_store.Store, now time.Time) moments.Planner {
	return moments.NewPlanner(seasons, entries, inmemory_moment_store.New(), inmemory_arena_store.New(), season.Cutoff(21*time.Hour),
		cptime.NewFixedClock(now))
}

var calm = schedule.Draft{
	Set: "calm", Kind: schedule.Plain, StartsAt: finale.Add(time.Hour), EndsAt: finale.Add(2 * time.Hour), Priority: 2,
}

func TestAnEntryToComeTakesTheNewValues(t *testing.T) {
	store := kept(t)

	require.NoError(t, edit_entry_usecase.New(store, planned(inmemory_season_store.New(), store, finale.Add(-time.Minute)), all, cptime.NewFixedClock(finale.Add(-time.Minute))).
		Execute(t.Context(), first, calm))

	entry, err := store.Entry(t.Context(), first)
	require.NoError(t, err)
	assert.Equal(t, schedule.EntrySnapshot{
		ID: first, Set: "calm", Kind: schedule.Plain, StartsAt: finale.Add(time.Hour), EndsAt: finale.Add(2 * time.Hour),
		Priority: 2, MadeAt: madeAt,
	}, entry.TakeSnapshot())
}

func TestAnEntryThatStartedRunsAsItIs(t *testing.T) {
	store := kept(t)

	err := edit_entry_usecase.New(store, planned(inmemory_season_store.New(), store, finale), all, cptime.NewFixedClock(finale)).Execute(t.Context(), first, calm)

	require.ErrorIs(t, err, schedule.ErrStarted)
	entry, err := store.Entry(t.Context(), first)
	require.NoError(t, err)
	assert.Equal(t, schedule.SetName("rush"), entry.TakeSnapshot().Set)
}

func TestASetNoModuleKeepsIsRefused(t *testing.T) {
	frozen := calm
	frozen.Set = "frozen"
	store := kept(t)

	err := edit_entry_usecase.New(store, planned(inmemory_season_store.New(), store, madeAt), all, cptime.NewFixedClock(madeAt)).Execute(t.Context(), first, frozen)

	require.ErrorIs(t, err, schedule.ErrUnknownSet)
}

func TestAnEntryNeverKeptIsUnknown(t *testing.T) {
	store := kept(t)

	err := edit_entry_usecase.New(store, planned(inmemory_season_store.New(), store, madeAt), all, cptime.NewFixedClock(madeAt)).
		Execute(t.Context(), schedule.EntryID(uuid.UUID{15: 9}), calm)

	require.ErrorIs(t, err, schedule.ErrUnknownEntry)
}

func TestABattleMovedOverASeasonsFinaleIsRefused(t *testing.T) {
	store := kept(t)
	seasons := inmemory_season_store.New()
	require.NoError(t, seasons.Save(t.Context(), season.Snapshot{
		Number: 0, Length: finale.Add(26 * time.Hour).Sub(season.Origin),
		Finale: season.Finale{Length: 2 * time.Hour, Set: "rush", Times: 3},
	}.Restore()))
	moved := schedule.Draft{
		Set: "rush", Kind: schedule.Battle, StartsAt: finale.Add(24 * time.Hour), EndsAt: finale.Add(25 * time.Hour), Priority: 1, Times: 3,
	}

	err := edit_entry_usecase.New(store, planned(seasons, store, madeAt), all, cptime.NewFixedClock(madeAt)).Execute(t.Context(), first, moved)

	require.ErrorIs(t, err, moments.ErrOverlap)
	entry, err := store.Entry(t.Context(), first)
	require.NoError(t, err)
	assert.Equal(t, finale.Add(2*time.Hour), entry.TakeSnapshot().EndsAt)
}

func TestAMovedBattleIsJudgedInPlaceOfTheOneKept(t *testing.T) {
	store := kept(t)
	seasons := inmemory_season_store.New()
	require.NoError(t, seasons.Save(t.Context(), season.Snapshot{Number: 0, Length: finale.Add(26 * time.Hour).Sub(season.Origin)}.Restore()))
	shorter := schedule.Draft{Set: "rush", Kind: schedule.Battle, StartsAt: finale, EndsAt: finale.Add(time.Hour), Priority: 1, Times: 3}

	err := edit_entry_usecase.New(store, planned(seasons, store, madeAt), all, cptime.NewFixedClock(madeAt)).Execute(t.Context(), first, shorter)

	require.NoError(t, err)
}

func TestARunningBattleEndsSooner(t *testing.T) {
	store := kept(t)
	seasons := inmemory_season_store.New()
	require.NoError(t, seasons.Save(t.Context(), season.Snapshot{Number: 0, Length: finale.Add(26 * time.Hour).Sub(season.Origin)}.Restore()))
	sooner := schedule.Draft{Set: "rush", Kind: schedule.Battle, StartsAt: finale, EndsAt: finale.Add(time.Hour), Priority: 1, Times: 3}

	err := edit_entry_usecase.New(store, planned(seasons, store, finale.Add(30*time.Minute)), all, cptime.NewFixedClock(finale.Add(30*time.Minute))).
		Execute(t.Context(), first, sooner)

	require.NoError(t, err)
	entry, err := store.Entry(t.Context(), first)
	require.NoError(t, err)
	assert.Equal(t, finale.Add(time.Hour), entry.TakeSnapshot().EndsAt)
}

package end_finished_battle_usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/inmemory_arena_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/end_finished_battle_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/inmemory_moment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/inmemory_entry_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/inmemory_season_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const grace = 30 * time.Second

var (
	starts   = time.Date(2026, 10, 30, 20, 0, 0, 0, time.UTC)
	ends     = starts.Add(time.Hour)
	finished = starts.Add(30 * time.Minute)
	battle   = schedule.EntryID(uuid.MustParse("0192f5a0-7c00-7000-8000-000000000032"))
	arena    = moments.BattleRoundOf(battle)
)

type game struct {
	clock   *cptime.FixedClock
	entries *inmemory_entry_store.Store
	planner moments.Planner
	battles *end_finished_battle_usecase.UseCase
}

func newGame(t *testing.T, endsAt time.Time) game {
	t.Helper()
	clock := cptime.NewFixedClock(finished.Add(time.Second))
	seasons, entries := inmemory_season_store.New(), inmemory_entry_store.New()
	require.NoError(t, seasons.Save(t.Context(), season.Snapshot{Number: 0, Length: 23*24*time.Hour + 23*time.Hour}.Restore()))
	require.NoError(t, entries.Save(t.Context(), schedule.EntrySnapshot{
		ID: battle, Set: "siege", Kind: schedule.Battle, StartsAt: starts, EndsAt: endsAt, Priority: 1, Times: 2,
		MadeAt: starts.Add(-24 * time.Hour),
	}.Restore()))
	planner := moments.NewPlanner(seasons, entries, inmemory_moment_store.New(), inmemory_arena_store.New(),
		season.Cutoff(21*time.Hour), clock)
	return game{
		clock: clock, entries: entries, planner: planner,
		battles: end_finished_battle_usecase.New(planner, entries, clock, grace),
	}
}

func (g game) endsAt(t *testing.T) time.Time {
	t.Helper()
	entry, err := g.entries.Entry(t.Context(), battle)
	require.NoError(t, err)
	return entry.TakeSnapshot().EndsAt
}

func TestAFinishedArenaEndsItsBattleAGraceLater(t *testing.T) {
	g := newGame(t, ends)

	ended, err := g.battles.Execute(t.Context(), arena, finished)

	require.NoError(t, err)
	assert.Equal(t, end_finished_battle_usecase.Ended{Entry: battle, EndsAt: finished.Add(grace), Moved: true}, ended)
	assert.Equal(t, finished.Add(grace), g.endsAt(t))
	plan, err := g.planner.Plan(t.Context())
	require.NoError(t, err)
	require.NoError(t, plan.Clashes(g.clock.Now()), "a battle ended early may lie inside its day")
}

func TestAFinishHeardTwiceChangesNothingTheSecondTime(t *testing.T) {
	g := newGame(t, ends)
	_, err := g.battles.Execute(t.Context(), arena, finished)
	require.NoError(t, err)
	g.clock.Advance(10 * time.Second)

	ended, err := g.battles.Execute(t.Context(), arena, finished)

	require.NoError(t, err)
	assert.False(t, ended.Moved)
	assert.Equal(t, finished.Add(grace), g.endsAt(t))
}

func TestABattleTheOperatorEndedSoonerKeepsItsEnd(t *testing.T) {
	sooner := finished.Add(10 * time.Second)
	g := newGame(t, sooner)

	ended, err := g.battles.Execute(t.Context(), arena, finished)

	require.NoError(t, err)
	assert.False(t, ended.Moved)
	assert.Equal(t, sooner, g.endsAt(t))
}

func TestAFinishHeardAfterItsGraceEndsTheBattleNow(t *testing.T) {
	g := newGame(t, ends)
	g.clock.Advance(5 * time.Minute)

	ended, err := g.battles.Execute(t.Context(), arena, finished)

	require.NoError(t, err)
	assert.True(t, ended.Moved)
	assert.Equal(t, g.clock.Now(), g.endsAt(t), "the earliest end the schedule allows")
}

func TestAFinishOfAnotherArenaChangesNothing(t *testing.T) {
	g := newGame(t, ends)

	ended, err := g.battles.Execute(t.Context(), moments.BattleRoundOf(schedule.EntryID(uuid.UUID{15: 9})), finished)

	require.NoError(t, err)
	assert.False(t, ended.Moved)
	assert.Equal(t, ends, g.endsAt(t))
}

func TestAFinishOfAnArenaWhoseBattleEndedChangesNothing(t *testing.T) {
	g := newGame(t, ends)
	g.clock.Advance(ends.Sub(g.clock.Now()))

	ended, err := g.battles.Execute(t.Context(), arena, finished)

	require.NoError(t, err, "a finish and a close at one moment: the arena closed")
	assert.False(t, ended.Moved)
	assert.Equal(t, ends, g.endsAt(t))
}

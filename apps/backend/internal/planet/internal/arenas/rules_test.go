package arenas_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rules/parts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

func TestDefaultNeverPlaysAnArena(t *testing.T) {
	sieging := rules.Named(cprules.Default, func(r *planetv1.Rules) { r.Arena.On = new(true) })

	_, err := sieging.Restore(parts.All(), sieging)

	require.ErrorIs(t, err, cprules.ErrInvalidSet)
	assert.ErrorContains(t, err, "arena.on: default never plays in an arena")
}

func TestASetPlaysAnArenaOverDefault(t *testing.T) {
	arena := cprules.Snapshot[*planetv1.Rules]{Name: "battle", Rules: &planetv1.Rules{Arena: &planetv1.ArenaRules{On: new(true)}}}

	set, err := arena.Restore(parts.All(), rules.Seeded())

	require.NoError(t, err)
	played := set.TakePlayedSnapshot().Rules.GetArena()
	assert.True(t, played.GetOn())
	assert.Equal(t, 8*time.Second, played.GetFreeze().AsDuration(), "default's freeze")
}

func TestAFreezePast30SecondsIsRefused(t *testing.T) {
	long := cprules.Snapshot[*planetv1.Rules]{Name: "battle", Rules: &planetv1.Rules{
		Arena: &planetv1.ArenaRules{Freeze: durationpb.New(31 * time.Second)},
	}}

	_, err := long.Restore(parts.All(), rules.Seeded())

	require.ErrorIs(t, err, cprules.ErrInvalidSet)
	assert.ErrorContains(t, err, "arena.freeze is 31s, outside 0s to 30s")
}

func TestASetPlaysAnArenaOnTheBoardItNamesAndDefaultNamesNone(t *testing.T) {
	sieging := rules.Named(cprules.Default, func(r *planetv1.Rules) { r.Arena.Board = new(cpboards.Fixture) })
	_, err := sieging.Restore(parts.All(), sieging)
	require.ErrorIs(t, err, cprules.ErrInvalidSet)
	assert.ErrorContains(t, err, "arena.board: default names none")

	arena := cprules.Snapshot[*planetv1.Rules]{Name: "battle", Rules: &planetv1.Rules{
		Arena: &planetv1.ArenaRules{On: new(true), Board: new(cpboards.Fixture)},
	}}
	set, err := arena.Restore(parts.All(), rules.Seeded())
	require.NoError(t, err)
	assert.Equal(t, clicks.BoardName(cpboards.Fixture), arenas.Part.Of(set).Board)

	plain := cprules.Snapshot[*planetv1.Rules]{Name: "battle", Rules: &planetv1.Rules{Arena: &planetv1.ArenaRules{On: new(true)}}}
	set, err = plain.Restore(parts.All(), rules.Seeded())
	require.NoError(t, err)
	assert.Empty(t, arenas.Part.Of(set).Board, "the world's board")
}

func TestASetOfABoardThisAppDoesNotCarryIsRefused(t *testing.T) {
	arena := cprules.Snapshot[*planetv1.Rules]{Name: "battle", Rules: &planetv1.Rules{
		Arena: &planetv1.ArenaRules{On: new(true), Board: new("moon-1")},
	}}

	_, err := arena.Restore(parts.All(), rules.Seeded())

	require.ErrorIs(t, err, cprules.ErrInvalidSet)
	assert.ErrorContains(t, err, `arena.board: this app carries no such board: "moon-1"`)
}

func TestTheLastFlagStandingNeedsAnArenaAndTheKnockOut(t *testing.T) {
	last := planetv1.ArenaEnd_ARENA_END_LAST_FLAG_STANDING.Enum()
	for name, change := range map[string]*planetv1.Rules{
		"no arena":    {Arena: &planetv1.ArenaRules{EndsWhen: last}, Capitals: &planetv1.CapitalRules{KnockOut: new(true)}},
		"no knockout": {Arena: &planetv1.ArenaRules{On: new(true), EndsWhen: last}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := cprules.Snapshot[*planetv1.Rules]{Name: "battle", Rules: change}.Restore(parts.All(), rules.Seeded())

			require.ErrorIs(t, err, cprules.ErrInvalidSet)
			assert.ErrorContains(t, err, "arena.endsWhen is lastFlagStanding, which needs arena.on and capitals.knockOut")
		})
	}

	siege := cprules.Snapshot[*planetv1.Rules]{Name: "battle", Rules: &planetv1.Rules{
		Arena: &planetv1.ArenaRules{On: new(true), EndsWhen: last}, Capitals: &planetv1.CapitalRules{KnockOut: new(true)},
	}}
	set, err := siege.Restore(parts.All(), rules.Seeded())
	require.NoError(t, err)
	assert.Equal(t, arenas.EndsWhenLastFlagStanding, arenas.Part.Of(set).EndsWhen)
}

func TestDefaultEndsAtTime(t *testing.T) {
	set, err := rules.Seeded().Restore(parts.All(), rules.Seeded())

	require.NoError(t, err)
	assert.Equal(t, arenas.EndsAtTime, arenas.Part.Of(set).EndsWhen)
}

func TestAnEndUnsetIsRefused(t *testing.T) {
	unset := rules.Named(cprules.Default, func(r *planetv1.Rules) { r.Arena.EndsWhen = nil })

	_, err := unset.Restore(parts.All(), unset)

	require.ErrorIs(t, err, cprules.ErrInvalidSet)
	assert.ErrorContains(t, err, "arena.endsWhen is unset")
}

func TestTheArenaIsOverOnceOneFlagOrNoneStandsAfterAKnockOut(t *testing.T) {
	last := arenas.Rules{On: true, KnockOut: true, EndsWhen: arenas.EndsWhenLastFlagStanding}
	timed := arenas.Rules{On: true, KnockOut: true, EndsWhen: arenas.EndsAtTime}

	assert.True(t, last.Over(clicks.Standing{Flags: 1, Out: 3}), "one flag stands")
	assert.True(t, last.Over(clicks.Standing{Flags: 0, Out: 2}), "none stands")
	assert.False(t, last.Over(clicks.Standing{Flags: 2, Out: 3}), "two flags stand")
	assert.False(t, last.Over(clicks.Standing{Flags: 1, Out: 0}), "a map that opened with one capital had no knock-out")
	assert.False(t, timed.Over(clicks.Standing{Flags: 1, Out: 3}), "an arena that plays to its end")
}

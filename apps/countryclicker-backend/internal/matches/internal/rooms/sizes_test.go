package rooms_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

// everyBoard is the ground of every map size, by name.
func everyBoard(t *testing.T) map[string]*ground.Ground {
	t.Helper()
	grounds := map[string]*ground.Ground{}
	for _, size := range rules.Sizes() {
		name, err := size.Board()
		require.NoError(t, err)
		board, err := cpboards.Named(cpboards.Files(), name)
		require.NoError(t, err)
		g, err := ground.Load(board)
		require.NoError(t, err)
		grounds[name] = g
	}
	return grounds
}

func listOf(grounds map[string]*ground.Ground) []*ground.Ground {
	all := make([]*ground.Ground, 0, len(grounds))
	for _, g := range grounds {
		all = append(all, g)
	}
	return all
}

func sized(size rules.Size) rules.Settings {
	settings := twelveSeats.Settings()
	settings.Length = 10 * time.Minute
	settings.Size = size
	return settings
}

func TestTheOwnersMapSizePlaysItsBoardWithItsShieldsAndTheRematchKeepsIt(t *testing.T) {
	grounds := everyBoard(t)
	heard := &milestones{}
	c := &clock{at: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	r := rooms.New(listOf(grounds), 10, c.now, heard, rooms.Observer{}, rooms.NewMemoryStore())
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	assert.Equal(t, "d100", stateOf(t, r, id).Board, "Play opens on the default board")

	require.NoError(t, r.Configure(id, guest(1).Guest, sized(rules.Tiny)))

	tiny := grounds["d150"]
	lobby := stateOf(t, r, id)
	assert.Equal(t, "d150", lobby.Board)
	assert.Equal(t, rules.Tiny, lobby.Settings.Size)
	assert.Len(t, lobby.Owners, int(tiny.Tiles()))
	paris, _ := tiny.Capital("fr")
	assert.Equal(t, paris, lobby.Nations[0].Capital, "the nation sits on the tiny board's capital")
	assert.InDelta(t, tiny.Radius(twelveSeats.Loot.BombRings), lobby.BombRadius, 1e-9, "a blast's rings are the same on every board")

	require.NoError(t, r.StartNow(id, guest(1).Guest, 11))
	playing := stateOf(t, r, id)
	assert.Contains(t, playing.Shields, match.Strike{Tile: paris, Shields: tiny.CapitalShields()})
	assert.Equal(t, []string{"d150"}, heard.played, "the funnel hears the board the match started on")

	c.pass(10 * time.Minute)
	r.Tick()
	_, err = r.Rematch(id, guest(1))
	require.NoError(t, err)
	assert.Equal(t, "d150", stateOf(t, r, id).Board, "a rematch keeps the room's board")

	other, err := r.Play(guest(2), "jp", twelveSeats)
	require.NoError(t, err)
	if other != id {
		assert.Equal(t, "d100", stateOf(t, r, other).Board, "a room Play opens plays the default board")
	}
}

func TestARoomOnAnotherBoardResumesOnItAfterARestart(t *testing.T) {
	grounds := everyBoard(t)
	c := &clock{at: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	store := rooms.NewMemoryStore()
	r := rooms.New(listOf(grounds), 10, c.now, &milestones{}, rooms.Observer{}, store)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	require.NoError(t, r.Configure(id, guest(1).Guest, sized(rules.Huge)))
	require.NoError(t, r.Keep(t.Context()))

	again := rooms.New(listOf(grounds), 10, c.now, &milestones{}, rooms.Observer{}, store)
	require.NoError(t, again.Load(t.Context(), slog.New(slog.DiscardHandler)))

	state := stateOf(t, again, id)
	assert.Equal(t, "d79", state.Board)
	assert.Equal(t, rules.Huge, state.Settings.Size)
}

func TestAMapSizeWhoseBoardHasNoGroundForASeatedFlagIsRefused(t *testing.T) {
	grounds := everyBoard(t)
	c := &clock{at: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	r := rooms.New(listOf(grounds), 10, c.now, &milestones{}, rooms.Observer{}, rooms.NewMemoryStore())
	tiny := grounds["d150"]
	var missing ground.Flag
	for _, flag := range grounds["d100"].Flags() {
		if _, ok := tiny.Capital(flag); !ok {
			missing = flag
			break
		}
	}
	if missing == "" {
		t.Skip("every flag of d100 has ground on d150")
	}
	id, err := r.Play(guest(1), missing, twelveSeats)
	require.NoError(t, err)

	require.ErrorIs(t, r.Configure(id, guest(1).Guest, sized(rules.Tiny)), match.ErrUnseated)
	assert.Equal(t, "d100", stateOf(t, r, id).Board)
}

func TestAnOwnerAloneTakesEveryOfferedSeatPlanOnEveryMapAndTheLastOneStays(t *testing.T) {
	c := &clock{at: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)}
	r := rooms.New(listOf(everyBoard(t)), 10, c.now, &milestones{}, rooms.Observer{}, rooms.NewMemoryStore())
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	offer := rules.TheOffer()
	seats := make([]int, 0, len(offer.Sizes)*len(offer.Plans))

	for _, size := range offer.Sizes {
		for _, plan := range offer.Plans {
			settings := sized(size)
			settings.Seats, settings.SeatsPerNation = plan.Seats, plan.SeatsPerNation

			require.NoErrorf(t, r.Configure(id, guest(1).Guest, settings), "%d seats, %d a nation, on a %s map", plan.Seats, plan.SeatsPerNation, size)

			assert.Equal(t, settings, stateOf(t, r, id).Settings, "the room plays the last settings it took")
			seats = append(seats, plan.Seats)
		}
	}
	assert.Subset(t, seats, []int{4, 6, 8, 12, 16}, "every seat count has a seats a nation")
}

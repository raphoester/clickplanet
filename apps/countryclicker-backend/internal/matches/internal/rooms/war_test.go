package rooms_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

var rival = match.Player{Guest: "guest-2", Name: "Guest 2000"}

// duel is France's host against Germany's rival, one seat each, so no bot plays: it plays once its countdown ends, its
// capitals with the board's shields.
func duel(t *testing.T, r *rooms.Rooms, c *clock) match.ID {
	t.Helper()
	in := shortRules
	in.Seats, in.SeatsPerNation, in.Length = 2, 1, 10*time.Minute
	id, err := r.Play(host, "fr", in)
	require.NoError(t, err)
	_, err = r.Join(id, rival, "de")
	require.NoError(t, err)
	r.Tick()
	require.Equal(t, match.Playing, stateOf(t, r, id).Phase)
	c.pass(time.Second)
	return id
}

func TestABombIsToldWholeAndItsBlankIsKept(t *testing.T) {
	r, store, g, c := keeping(t)
	id := duel(t, r, c)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	paris, _ := g.Capital("fr")
	for _, next := range g.Touching(paris)[:3] {
		c.pass(300 * time.Millisecond)
		require.NoError(t, click(r, id, host.Guest, next, match.Use{}))
	}
	r.Give(id, 0, match.Charges{Bombs: 1})

	blast, err := r.Drop(id, host.Guest, g.Touching(paris)[0])

	require.NoError(t, err)
	events := drain(subscription.Events)
	assert.Contains(t, events, rooms.Event{Seq: 6, Blast: &blast})
	assert.Len(t, blast.Cleared, 3)
	assert.Contains(t, blast.Struck, match.Strike{Tile: paris, Shields: g.CapitalShields() - 1})

	before := stateOf(t, r, id)
	require.NoError(t, r.Keep(t.Context()))
	c.pass(time.Hour)
	after := stateOf(t, resumed(t, store, g, c), id)
	assert.Equal(t, before.Owners, after.Owners)
	assert.Equal(t, before.Shields, after.Shields)
	assert.Equal(t, before.Seats, after.Seats)
}

func TestTheLastNationStandingEndsTheMatchAtOnce(t *testing.T) {
	steps := &milestones{}
	_, g, c := setup(t, 10)
	r := rooms.New([]*ground.Ground{g}, 10, c.now, steps, rooms.Observer{}, rooms.NewMemoryStore())
	id := duel(t, r, c)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	berlin, _ := g.Capital("de")

	for range 500 {
		path := way(g, stateOf(t, r, id).Owners, 1, berlin)
		require.NotEmpty(t, path)
		c.pass(300 * time.Millisecond)
		require.NoError(t, click(r, id, host.Guest, path[0], match.Use{}))
		if stateOf(t, r, id).Phase == match.Ended {
			break
		}
	}

	events := drain(subscription.Events)
	last := events[len(events)-1]
	require.NotNil(t, last.End)
	assert.Equal(t, match.LastStanding, last.End.Reason)
	assert.Equal(t, 0, last.End.Winner)
	assert.Equal(t, match.Ended, stateOf(t, r, id).Phase)
	assert.Contains(t, steps.seen, reached{guest: rival.Guest, milestone: rooms.KnockedOut})
	assert.Contains(t, steps.seen, reached{guest: rival.Guest, milestone: rooms.EndedLastStanding})
	assert.Contains(t, steps.seen, reached{guest: host.Guest, milestone: rooms.EndedLastStanding})
	assert.Contains(t, steps.seen, reached{guest: host.Guest, milestone: rooms.MatchFinished})
	assert.NotContains(t, steps.seen, reached{guest: host.Guest, milestone: rooms.KnockedOut})
}

func TestAKnockOutIsToldWholeAfterItsTakeAndItsBlankLandIsKept(t *testing.T) {
	r, store, g, c := keeping(t)
	id := duel(t, r, c)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	berlin, _ := g.Capital("de")
	for _, next := range g.Touching(berlin) {
		c.pass(300 * time.Millisecond)
		require.NoError(t, click(r, id, rival.Guest, next, match.Use{}))
	}

	for range 500 {
		path := way(g, stateOf(t, r, id).Owners, 1, berlin)
		require.NotEmpty(t, path)
		c.pass(300 * time.Millisecond)
		require.NoError(t, click(r, id, host.Guest, path[0], match.Use{}))
		if stateOf(t, r, id).Phase == match.Ended {
			break
		}
	}

	events := drain(subscription.Events)
	at := slices.IndexFunc(events, func(event rooms.Event) bool { return event.KnockOut != nil })
	require.Positive(t, at)
	knockOut := events[at].KnockOut
	require.NotNil(t, events[at-1].Take)
	assert.Equal(t, berlin, events[at-1].Take.Tile)
	assert.Equal(t, events[at-1].Take.Version+1, knockOut.Version)
	assert.Equal(t, 1, knockOut.Nation)
	assert.Equal(t, 0, knockOut.By)
	assert.Equal(t, rules.Blank, knockOut.Land, "Play's rooms blank the land")
	assert.NotEmpty(t, knockOut.Cleared)
	assert.Empty(t, knockOut.Taken)
	require.NotNil(t, events[len(events)-1].End)
	before := stateOf(t, r, id)
	for _, tile := range knockOut.Cleared {
		assert.Equal(t, match.Owner(0), before.Owners[tile-1])
	}
	require.NoError(t, r.Keep(t.Context()))
	c.pass(time.Minute)
	assert.Equal(t, before.Owners, stateOf(t, resumed(t, store, g, c), id).Owners)
}

func TestAGuestsFirstBombIsAStep(t *testing.T) {
	steps := &milestones{}
	_, g, c := setup(t, 10)
	r := rooms.New([]*ground.Ground{g}, 10, c.now, steps, rooms.Observer{}, rooms.NewMemoryStore())
	id := duel(t, r, c)
	r.Give(id, 0, match.Charges{Bombs: 1})
	paris, _ := g.Capital("fr")

	_, err := r.Drop(id, host.Guest, g.Touching(paris)[0])

	require.NoError(t, err)
	assert.Contains(t, steps.seen, reached{guest: host.Guest, milestone: rooms.BombDropped})
	_, err = r.Drop(id, host.Guest, paris)
	require.ErrorIs(t, err, match.ErrNoBomb)
}

func TestTheLootAndEachChargeAreToldAndAreSteps(t *testing.T) {
	steps := &milestones{}
	_, g, c := setup(t, 10)
	r := rooms.New([]*ground.Ground{g}, 10, c.now, steps, rooms.Observer{}, rooms.NewMemoryStore())
	id := duel(t, r, c)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	paris, _ := g.Capital("fr")
	near := g.Touching(paris)
	r.PutBox(id, near[0])
	r.Give(id, 0, match.Charges{Spreads: 1, Viruses: 1})

	require.NoError(t, click(r, id, host.Guest, near[0], match.Use{Spread: true}))
	c.pass(time.Second)
	var free ground.Tile
	for _, tile := range g.Disc(paris, 3)[6:] {
		if stateOf(t, r, id).Owners[tile-1] == 0 && slices.ContainsFunc(g.Touching(tile), func(next ground.Tile) bool {
			return stateOf(t, r, id).Owners[next-1] == 1
		}) {
			free = tile
			break
		}
	}
	require.NotZero(t, free)
	require.NoError(t, r.UseVirus(id, host.Guest, free))

	var loot, claims int
	for _, event := range drain(subscription.Events) {
		if event.Loot != nil {
			loot++
		}
		if event.Claim != nil {
			claims++
		}
	}
	assert.Equal(t, 1, loot)
	assert.Equal(t, 2, claims)
	for _, step := range []rooms.Milestone{rooms.BoxLooted, rooms.SpreadUsed, rooms.VirusUsed} {
		assert.Contains(t, steps.seen, reached{guest: host.Guest, milestone: step})
	}
}

// way is the tiles from owner's land to target, target last, its first one next to the land.
func way(g *ground.Ground, owners []match.Owner, owner match.Owner, target ground.Tile) []ground.Tile {
	from := map[ground.Tile]ground.Tile{}
	var queue []ground.Tile
	for i, held := range owners {
		if held == owner {
			tile := ground.Tile(i + 1)
			from[tile] = 0
			queue = append(queue, tile)
		}
	}
	for len(queue) > 0 {
		tile := queue[0]
		queue = queue[1:]
		if tile == target {
			var path []ground.Tile
			for ; owners[tile-1] != owner; tile = from[tile] {
				path = append([]ground.Tile{tile}, path...)
			}
			return path
		}
		for _, next := range g.Touching(tile) {
			if _, seen := from[next]; !seen {
				from[next] = tile
				queue = append(queue, next)
			}
		}
	}
	return nil
}

func TestAShieldPlacedIsToldToEveryListenerIsAStepAndIsKept(t *testing.T) {
	steps := &milestones{}
	_, g, c := setup(t, 10)
	store := rooms.NewMemoryStore()
	r := rooms.New([]*ground.Ground{g}, 10, c.now, steps, rooms.Observer{}, store)
	id := duel(t, r, c)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	require.NoError(t, click(r, id, host.Guest, tile, match.Use{}))
	r.Give(id, 0, match.Charges{Shields: 2})
	mine, err := r.Listen(id)
	require.NoError(t, err)
	defer mine.Close()
	theirs, err := r.Listen(id)
	require.NoError(t, err)
	defer theirs.Close()

	placement, err := r.PlaceShield(id, host.Guest, tile)

	require.NoError(t, err)
	assert.Equal(t, 1, placement.Shields)
	assert.Equal(t, match.Charges{Shields: 1}, placement.Charges)
	assert.Equal(t, []rooms.Event{{Seq: 4, Placement: &placement}}, drain(mine.Events))
	assert.Equal(t, []rooms.Event{{Seq: 4, Placement: &placement}}, drain(theirs.Events))
	assert.Contains(t, steps.seen, reached{guest: host.Guest, milestone: rooms.ShieldPlaced})
	_, err = r.PlaceShield(id, rival.Guest, tile)
	require.ErrorIs(t, err, match.ErrNotYourTile)

	before := stateOf(t, r, id)
	assert.Contains(t, before.Shields, match.Strike{Tile: tile, Shields: 1})
	require.NoError(t, r.Keep(t.Context()))
	c.pass(time.Hour)
	after := stateOf(t, resumed(t, store, g, c), id)
	assert.Equal(t, before.Shields, after.Shields)
	assert.Equal(t, before.Seats, after.Seats)
}

func TestARefillUsedIsToldToEveryListenerIsAStepAndIsKept(t *testing.T) {
	steps := &milestones{}
	_, g, c := setup(t, 10)
	store := rooms.NewMemoryStore()
	r := rooms.New([]*ground.Ground{g}, 10, c.now, steps, rooms.Observer{}, store)
	id := duel(t, r, c)
	paris, _ := g.Capital("fr")
	require.NoError(t, click(r, id, host.Guest, g.Touching(paris)[0], match.Use{}))
	r.Give(id, 0, match.Charges{Refills: 1})
	mine, err := r.Listen(id)
	require.NoError(t, err)
	defer mine.Close()
	theirs, err := r.Listen(id)
	require.NoError(t, err)
	defer theirs.Close()

	refilling, err := r.UseRefill(id, host.Guest)

	require.NoError(t, err)
	assert.InDelta(t, float64(refilling.Budget.Capacity), refilling.Budget.Tokens, 1e-9)
	assert.Equal(t, match.Charges{}, refilling.Charges)
	assert.Equal(t, []rooms.Event{{Seq: 4, Refill: &refilling}}, drain(mine.Events))
	assert.Equal(t, []rooms.Event{{Seq: 4, Refill: &refilling}}, drain(theirs.Events))
	assert.Contains(t, steps.seen, reached{guest: host.Guest, milestone: rooms.RefillUsed})
	_, err = r.UseRefill(id, host.Guest)
	require.ErrorIs(t, err, match.ErrStockFull)
	_, err = r.UseRefill(id, rival.Guest)
	require.ErrorIs(t, err, match.ErrStockFull)

	r.Give(id, 1, match.Charges{Refills: 1})
	before := stateOf(t, r, id)
	require.NoError(t, r.Keep(t.Context()))
	c.pass(time.Hour)
	after := stateOf(t, resumed(t, store, g, c), id)
	assert.Equal(t, before.Seats, after.Seats)
	assert.Equal(t, 1, after.Seats[1].Charges.Refills)
}

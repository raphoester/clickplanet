package match_test

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

var played = start.Add(time.Minute)

func full() match.Charges {
	loot := rules.TheLoot()
	return match.Charges{
		Spreads: loot.SpreadHeld, Enclosures: loot.EncloseHeld, Viruses: loot.VirusHeld, Bombs: loot.BombsHeld,
		Shields: loot.ShieldHeld, Refills: loot.RefillHeld,
	}
}

func use(t *testing.T, m *match.Match, guest string, tile ground.Tile, how match.Use, at time.Time) []match.Change {
	t.Helper()
	changes, err := m.Click(guest, tile, how, at, seeded())
	require.NoError(t, err)
	return changes
}

func lootOf(changes []match.Change) []match.Loot {
	var loot []match.Loot
	for _, change := range changes {
		if change.Loot != nil {
			loot = append(loot, *change.Loot)
		}
	}
	return loot
}

func droppedOf(changes []match.Change) []ground.Tile {
	var tiles []ground.Tile
	for _, change := range changes {
		if change.Dropped != nil {
			tiles = append(tiles, change.Dropped.Tiles...)
		}
	}
	return tiles
}

func claimOf(changes []match.Change) *match.Claim {
	for _, change := range changes {
		if change.Claim != nil {
			return change.Claim
		}
	}
	return nil
}

func TestATakeOfATileWithABoxGivesTheSeatWhatItHolds(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.PutBox(tile)

	loot := lootOf(use(t, m, host.Guest, tile, match.Use{}, played))

	require.Len(t, loot, 1)
	assert.Equal(t, 0, loot[0].Seat)
	assert.Equal(t, tile, loot[0].Tile)
	assert.Positive(t, loot[0].Gained)
	assert.Equal(t, loot[0].Gained, loot[0].Charges.Count(loot[0].Kind))
	assert.Equal(t, loot[0].Charges, m.Snapshot().Seats[0].Charges)
	assert.NotContains(t, m.Snapshot().Boxes, tile)
}

func TestAClickOnABoxOnTheNationsOwnLandOpensItAndTakesNothing(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.Hold(0, tile)
	m.PutBox(tile)
	before := m.Snapshot()

	changes := use(t, m, host.Guest, tile, match.Use{Spread: true}, played)

	require.Len(t, changes, 1)
	loot := lootOf(changes)
	require.Len(t, loot, 1)
	assert.Equal(t, tile, loot[0].Tile)
	assert.Equal(t, loot[0].Charges, m.Snapshot().Seats[0].Charges)
	assert.NotContains(t, m.Snapshot().Boxes, tile)
	assert.Equal(t, before.Owners, m.Snapshot().Owners)
	assert.Equal(t, before.Version, m.Snapshot().Version)
}

func TestAClickOnTheNationsOwnLandWithNoBoxIsRefused(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")

	_, err := m.Click(host.Guest, paris, match.Use{}, played, seeded())

	require.ErrorIs(t, err, match.ErrHeld)
}

func TestABoxIntoAFullStackKeepsNothingAndIsToldAllTheSame(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.PutBox(tile)
	m.Give(0, full())

	loot := lootOf(use(t, m, host.Guest, tile, match.Use{}, played))

	require.Len(t, loot, 1)
	assert.Equal(t, 0, loot[0].Gained)
	assert.Equal(t, full(), loot[0].Charges)
}

func TestAStruckShieldOpensNoBox(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 2)
	germany := m.Snapshot().Nations[1]
	at := march(t, g, m, germany.Capital, played)
	m.PutBox(germany.Capital)

	changes := use(t, m, host.Guest, germany.Capital, match.Use{}, at.Add(time.Second))

	assert.True(t, changes[0].Take.Struck)
	assert.Empty(t, lootOf(changes))
	assert.Contains(t, m.Snapshot().Boxes, germany.Capital)
}

func TestBoxesDropEachBoxEveryUpToTheMostNearTheNationsAndNeverOnOrNextToACapital(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 10)

	assert.Empty(t, droppedOf(m.Tick(played.Add(4*time.Second), seeded()).Changes))
	first := droppedOf(m.Tick(played.Add(5*time.Second), seeded()).Changes)
	looted := 0
	for _, change := range m.Tick(played.Add(2*time.Minute), seeded()).Changes {
		if change.Loot != nil {
			looted++
		}
	}

	assert.Len(t, first, 1)
	snapshot := m.Snapshot()
	assert.Len(t, snapshot.Boxes, rules.TheLoot().BoxesMax-looted)
	var land []ground.Tile
	for i, owner := range snapshot.Owners {
		if owner != 0 {
			land = append(land, ground.Tile(i+1))
		}
	}
	steps := g.Spread(land, 4)
	for _, tile := range snapshot.Boxes {
		assert.GreaterOrEqual(t, steps[tile-1], 0, "a box drops near a nation")
		assertAwayFromTheCapitals(t, g, snapshot, tile)
	}
}

func assertAwayFromTheCapitals(t *testing.T, g *ground.Ground, snapshot match.Snapshot, tile ground.Tile) {
	t.Helper()
	for _, nation := range snapshot.Nations {
		assert.NotEqual(t, nation.Capital, tile)
		assert.NotContains(t, g.Neighbours(tile), nation.Capital, "a box never drops next to a capital")
	}
}

func TestBoxesDropNearTheFrontAtTheFrontShare(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.Seats, r.SeatsPerNation = 2, 1
	r.Loot.FrontShare = 1
	m := warOf(t, g, r)
	germany := m.Snapshot().Nations[1]
	m.Hold(0, g.Touching(germany.Capital)[0])
	before := m.Snapshot()
	var meeting []ground.Tile
	for i, owner := range before.Owners {
		for _, other := range g.Touching(ground.Tile(i + 1)) {
			if owner != 0 && before.Owners[other-1] != 0 && before.Owners[other-1] != owner {
				meeting = append(meeting, ground.Tile(i+1))
			}
		}
	}

	m.Tick(played.Add(30*time.Second), seeded())

	snapshot := m.Snapshot()
	require.NotEmpty(t, meeting)
	steps := g.Spread(meeting, 2)
	require.NotEmpty(t, snapshot.Boxes)
	for _, tile := range snapshot.Boxes {
		assert.GreaterOrEqual(t, steps[tile-1], 0, "every box drops on the front")
		assertAwayFromTheCapitals(t, g, snapshot, tile)
	}
}

func TestNoBoxPlaysNoLoot(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.Seats, r.SeatsPerNation = 2, 1
	r.Loot.BoxesMax = 0
	m := warOf(t, g, r)

	m.Tick(played.Add(time.Minute), seeded())

	assert.Empty(t, m.Snapshot().Boxes)
}

func TestASpreadClickTakesTheRingAroundTheTileClicked(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.Give(0, match.Charges{Spreads: 2})

	claim := claimOf(use(t, m, host.Guest, tile, match.Use{Spread: true}, played))

	require.NotNil(t, claim)
	assert.Equal(t, match.Spread, claim.Kind)
	var want []ground.Tile
	for _, near := range g.Disc(tile, 1) {
		if near != paris {
			want = append(want, near)
		}
	}
	taken := make([]ground.Tile, 0, len(claim.Takes))
	for _, take := range claim.Takes {
		taken = append(taken, take.Tile)
	}
	assert.ElementsMatch(t, want, taken)
	assert.Equal(t, 1, claim.Charges.Spreads)
	owners := m.Snapshot().Owners
	for _, near := range want {
		assert.Equal(t, match.Owner(1), owners[near-1])
	}
}

func TestAChargeTheSeatDoesNotHoldIsAPlainClick(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")

	changes := use(t, m, host.Guest, g.Touching(paris)[0], match.Use{Spread: true}, played)

	assert.Nil(t, claimOf(changes))
}

func TestSpreadAndEncloseAtOnceAreRefused(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")

	_, err := m.Click(host.Guest, g.Touching(paris)[0], match.Use{Spread: true, Enclose: true}, played, seeded())

	require.ErrorIs(t, err, match.ErrTogether)
}

// pocket is an inland tile, away from every capital, whose second ring the host holds but one tile: the gap.
func pocket(t *testing.T, g *ground.Ground, m *match.Match) (ground.Tile, ground.Tile) {
	t.Helper()
	snapshot := m.Snapshot()
	paris, _ := g.Capital("fr")
	steps := g.Spread([]ground.Tile{paris}, 8)
	for i, away := range steps {
		centre := ground.Tile(i + 1)
		if away != 8 || len(g.Disc(centre, 2)) != 18 {
			continue
		}
		inland := !g.OnEdge(centre)
		for _, tile := range g.Disc(centre, 2) {
			inland = inland && !g.OnEdge(tile) && snapshot.Owners[tile-1] == 0
		}
		if !inland {
			continue
		}
		ring := g.Disc(centre, 2)[6:]
		m.Hold(0, ring[1:]...)
		return centre, ring[0]
	}
	t.Fatal("no inland pocket")
	return 0, 0
}

func TestAnEnclosureFillsThePocketTheTakeClosed(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	centre, gap := pocket(t, g, m)
	m.Give(0, match.Charges{Enclosures: 1})

	claim := claimOf(use(t, m, host.Guest, gap, match.Use{Enclose: true}, played))

	require.NotNil(t, claim)
	assert.Equal(t, match.Enclose, claim.Kind)
	taken := make([]ground.Tile, 0, len(claim.Takes))
	for _, take := range claim.Takes {
		taken = append(taken, take.Tile)
	}
	assert.ElementsMatch(t, append(g.Disc(centre, 1), centre), taken)
	assert.Equal(t, 0, claim.Charges.Enclosures)
}

func TestAPocketPastTheMostTilesIsOpenAndSpendsNothing(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.Seats, r.SeatsPerNation = 2, 1
	r.Loot.EncloseMaxTiles = 6
	m := warOf(t, g, r)
	_, gap := pocket(t, g, m)
	m.Give(0, match.Charges{Enclosures: 1})

	changes := use(t, m, host.Guest, gap, match.Use{Enclose: true}, played)

	assert.Nil(t, claimOf(changes))
	assert.Equal(t, 1, m.Snapshot().Seats[0].Charges.Enclosures)
}

func TestAVirusDoublesEachVirusEveryUpToItsInfections(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.Seats, r.SeatsPerNation, r.Bots = 2, 1, rules.Easy
	r.Loot.BoxesMax = 0
	m := warOf(t, g, r)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.Give(0, match.Charges{Viruses: 1})

	changes, err := m.UseVirus(host.Guest, tile, played, seeded())
	require.NoError(t, err)

	claim := claimOf(changes)
	require.NotNil(t, claim)
	assert.Equal(t, []ground.Tile{tile}, claim.Infected)
	assert.Equal(t, 0, claim.Charges.Viruses)
	assert.Nil(t, claimOf(m.Tick(played.Add(9*time.Second), seeded()).Changes))
	infected := []int{1}
	infections := 1
	for tick := 1; tick <= 10; tick++ {
		claim := claimOf(m.Tick(played.Add(time.Duration(tick)*10*time.Second), seeded()).Changes)
		if claim == nil {
			break
		}
		infections += len(claim.Takes)
		infected = append(infected, len(claim.Infected))
		if claim.Ended {
			assert.Empty(t, m.Snapshot().Infected)
			break
		}
	}
	assert.Equal(t, []int{1, 2, 4, 8}, infected[:4], "each infected tile infects one more")
	assert.Equal(t, rules.TheLoot().VirusInfections, infections)
}

func TestAChangeOfOwnerCuresAnInfectedTile(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10, rival)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.Give(0, match.Charges{Viruses: 1})
	_, err := m.UseVirus(host.Guest, tile, played, seeded())
	require.NoError(t, err)

	m.Hold(1, tile)

	assert.Empty(t, m.Snapshot().Infected)
}

func TestAVirusOnItsOwnLandOrAShieldIsRefused(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")

	_, err := m.UseVirus(host.Guest, g.Touching(paris)[0], played, seeded())
	require.ErrorIs(t, err, match.ErrNoVirus)
	m.Give(0, match.Charges{Viruses: 1})
	_, err = m.UseVirus(host.Guest, paris, played, seeded())
	require.ErrorIs(t, err, match.ErrInfect)
}

func TestTheBotsLootBoxesAndUseTheirCharges(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.CapitalShields = g.CapitalShields()
	r.ClickBurst, r.ClicksPerSec = 45, 20

	looted, used := 0, map[match.Kind]int{}
	for seed := range uint64(5) {
		m, err := match.New(match.ID(uuid.New()), g, r, host, "fr", start)
		require.NoError(t, err)
		random := rand.New(rand.NewPCG(seed, seed+1)) //nolint:gosec // bots, not secrets.
		require.True(t, m.Tick(start.Add(time.Minute), random).Started)
		for turn := range 4 * 240 {
			for _, change := range m.Tick(start.Add(time.Minute+time.Duration(turn)*rules.BotTurn), random).Changes {
				switch {
				case change.Loot != nil:
					looted++
				case change.Claim != nil:
					used[change.Claim.Kind]++
				case change.Blast != nil:
					used[match.Bomb]++
				}
			}
		}
	}

	assert.Positive(t, looted)
	assert.Positive(t, used[match.Spread])
	assert.Positive(t, used[match.Virus])
	assert.Positive(t, used[match.Bomb])
}

func TestAKeptMatchRestoresItsBoxesChargesAndVirusesWithTheirClockPaused(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.PutBox(g.Touching(paris)[1])
	m.Give(0, match.Charges{Viruses: 1, Enclosures: 2})
	_, err := m.UseVirus(host.Guest, tile, played, seeded())
	require.NoError(t, err)
	now := played.Add(4 * time.Second)

	later := now.Add(time.Hour)
	restored, err := m.Kept(now).Restore(g, later)

	require.NoError(t, err)
	before, after := m.Snapshot(), restored.Snapshot()
	assert.ElementsMatch(t, before.Boxes, after.Boxes)
	assert.Equal(t, before.Infected, after.Infected)
	assert.Equal(t, match.Charges{Enclosures: 2}, after.Seats[0].Charges)
	assert.Nil(t, claimOf(restored.Tick(later.Add(5*time.Second), seeded()).Changes))
	assert.NotNil(t, claimOf(restored.Tick(later.Add(6*time.Second), seeded()).Changes), "the virus spreads 10 s after its use")
}

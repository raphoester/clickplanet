//go:build testing

package match

import (
	"math/rand/v2"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// Give hands the seat charges, as if it looted them.
func (m *Match) Give(seat int, charges Charges) {
	m.seats[seat].charges = charges
}

// PutBox lays a box on tile.
func (m *Match) PutBox(tile ground.Tile) {
	m.boxes.set(tile, true)
}

// Hold gives the tiles to the seat's nation, as takes would, with no reach and no cut.
func (m *Match) Hold(seat int, tiles ...ground.Tile) {
	owner := m.nations[m.seats[seat].Nation].Owner()
	for _, tile := range tiles {
		m.set(tile, owner, seat+1)
	}
	m.lost = nil
}

// Arena is a match of bots alone, started at now: flag's nation, and the nations a room draws near it.
func Arena(id ID, g *ground.Ground, r rules.Rules, flag ground.Flag, now time.Time, random *rand.Rand) (*Match, error) {
	m, err := open(id, id, g, r, Player{Guest: "arena", Name: "arena"}, flag, now)
	if err != nil {
		return nil, err
	}
	m.pickNations(random)
	m.seats = nil
	m.start(now, random, m.dealt(r.Seats))
	return m, nil
}

// Turn is whether mind finds a move for the seat now, played or not.
func (m *Match) Turn(mind Mind, seat int, random *rand.Rand) bool {
	_, ok := mind.move(m, seat, random)
	return ok
}

// Spend takes n clicks from the seat's stock.
func (m *Match) Spend(seat int, n float64) {
	m.clicks.TakeAll(n, m.seats[seat].payer)
}

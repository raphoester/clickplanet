package match

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

// virus is ClickPlanet's virus, on a match's clock: each tile it infected infects one tile next to it, blank or of any
// other flag, every VirusEvery, until it made VirusInfections, a take or a struck shield each, the first one counted.
// A change of owner cures a tile.
type virus struct {
	seat int
	// The tiles it infected that no change of owner cured since, oldest first.
	tiles      []ground.Tile
	infections int
	next       time.Time
}

func (v *virus) cure(tile ground.Tile) {
	v.tiles = slices.DeleteFunc(v.tiles, func(infected ground.Tile) bool { return infected == tile })
}

// UseVirus is the guest's virus on tile: a blank or enemy tile with no shield, next to its land. It takes the tile and
// infects it.
func (m *Match) UseVirus(guest string, tile ground.Tile, now time.Time, random *rand.Rand) ([]Change, error) {
	seat := m.SeatOf(guest)
	if seat < 0 {
		return nil, ErrNotSeated
	}
	if m.phase != Playing || !now.Before(m.endsAt) {
		return nil, ErrNotPlaying
	}
	if m.out[m.seats[seat].Nation] {
		return nil, ErrOut
	}
	if !m.ground.Valid(tile) {
		return nil, ErrOffBoard
	}
	if m.seats[seat].charges.Viruses == 0 {
		return nil, ErrNoVirus
	}
	owner := m.nations[m.seats[seat].Nation].Owner()
	if m.owners[tile-1] == owner || m.shields[tile-1] > 0 {
		return nil, ErrInfect
	}
	if !m.reaches(owner, tile) {
		return nil, ErrOutOfReach
	}
	claim := m.infect(seat, tile, now)
	return append([]Change{{Claim: claim}}, m.looted(seat, claim.Takes, random)...), nil
}

func (m *Match) infect(seat int, tile ground.Tile, now time.Time) *Claim {
	m.seats[seat].charges.Viruses--
	m.version++
	take := m.hit(seat, tile)
	v := &virus{seat: seat, tiles: []ground.Tile{tile}, infections: 1, next: now.Add(m.rules.Loot.VirusEvery)}
	m.infection[tile] = v
	m.viruses = append(m.viruses, v)
	claim := &Claim{Kind: Virus, Seat: seat, Tile: tile, Version: m.version, Takes: []Take{take}}
	m.ticked(v, claim, true)
	return m.claimed(claim)
}

// spreadViruses plays every virus due: one claim each, and the boxes its takes opened.
func (m *Match) spreadViruses(now time.Time, random *rand.Rand) []Change {
	var changes []Change
	for _, v := range slices.Clone(m.viruses) {
		if m.phase != Playing {
			break
		}
		if now.Before(v.next) {
			continue
		}
		claim := m.tick(v, now, random)
		changes = append(changes, Change{Claim: claim})
		changes = append(changes, m.looted(v.seat, claim.Takes, random)...)
	}
	return changes
}

// tick spreads the virus once: each tile it infected before infects one tile next to it, picked at random, while it has
// infections left. It never crosses the sea: it walks the lattice's neighbours.
func (m *Match) tick(v *virus, now time.Time, random *rand.Rand) *Claim {
	owner := m.nations[m.seats[v.seat].Nation].Owner()
	m.version++
	claim := &Claim{Kind: Virus, Seat: v.seat, Tile: v.first(), Version: m.version}
	for _, from := range slices.Clone(v.tiles) {
		if v.infections >= m.rules.Loot.VirusInfections {
			break
		}
		var targets []ground.Tile
		for _, neighbour := range m.ground.Neighbours(from) {
			if m.owners[neighbour-1] != owner {
				targets = append(targets, neighbour)
			}
		}
		if len(targets) == 0 {
			continue
		}
		take := m.hit(v.seat, targets[random.IntN(len(targets))])
		v.infections++
		claim.Takes = append(claim.Takes, take)
		if !take.Struck {
			v.tiles = append(v.tiles, take.Tile)
			m.infection[take.Tile] = v
		}
	}
	v.next = now.Add(m.rules.Loot.VirusEvery)
	m.ticked(v, claim, len(claim.Takes) > 0)
	return m.claimed(claim)
}

func (v *virus) first() ground.Tile {
	if len(v.tiles) == 0 {
		return 0
	}
	return v.tiles[0]
}

// ticked ends a virus that infected nothing at its tick, holds no tile any more, or made its most infections: its
// tiles are cured, and it leaves the map.
func (m *Match) ticked(v *virus, claim *Claim, spread bool) {
	claim.Infected = slices.Clone(v.tiles)
	claim.Ended = !spread || len(v.tiles) == 0 || v.infections >= m.rules.Loot.VirusInfections
	if !claim.Ended {
		return
	}
	for _, tile := range v.tiles {
		delete(m.infection, tile)
	}
	m.viruses = slices.DeleteFunc(m.viruses, func(other *virus) bool { return other == v })
}

// Infected is every tile a live virus infects.
func (m *Match) Infected() []ground.Tile {
	var tiles []ground.Tile
	for _, v := range m.viruses {
		tiles = append(tiles, v.tiles...)
	}
	return tiles
}

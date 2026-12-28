package organism

import (
	"cmp"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Keep the ten-slot checkpoint layout. The unused tail of a five-heart
// order stays empty. The promised size cannot change during the flight.
type formation [divisionHearts]uint32

func (f formation) count() int {
	if f[0] == 0 {
		return 0
	}
	if f[smallDivisionHearts] == 0 {
		return smallDivisionHearts
	}
	return divisionHearts
}

func (v *Invasion) fitGroup(first uint32, count int) (formation, bool) {
	// Bound both the footprint and the search. Start at the announced
	// centre, then favour sharing long edges over growing narrow arms.
	const radius = 12
	sites, distance := routes(v.ground, []uint32{first}, radius)
	if len(sites) < count*compactSize {
		return formation{}, false
	}
	type option struct {
		tiles [compactSize]uint32
		depth int
	}
	options := make([]option, 0, len(sites))
	for _, site := range sites {
		disk, ok := v.disk(site)
		if !ok || !v.clearLanding(disk[:compactSize]) {
			if site == first {
				return formation{}, false
			}
			continue
		}
		options = append(options, option{[compactSize]uint32(disk[:compactSize]), distance[site].depth})
	}
	var centres formation
	edges := make(map[uint32]int, divisionArea*2)
	for i := range count {
		best, score := -1, 0
		for j := range options {
			o := &options[j]
			sides := 0
			for _, id := range o.tiles {
				if edges[id] < 0 {
					sides = -1
					break
				}
				sides += edges[id]
			}
			if sides < 0 || i > 0 && sides == 0 {
				continue
			}
			if s := sides - 3*o.depth; best < 0 || s > score || s == score && o.tiles[0] < options[best].tiles[0] {
				best, score = j, s
			}
			if i == 0 {
				break
			}
		}
		if best < 0 {
			return formation{}, false
		}
		part := options[best].tiles
		centres[i] = part[0]
		for _, id := range part {
			edges[id] = -1
			for _, n := range v.ground.Neighbours(id) {
				if edges[n] >= 0 {
					edges[n]++
				}
			}
		}
	}
	return centres, true
}

func (v *Invasion) clearLanding(ids []uint32) bool {
	for _, id := range ids {
		if v.landingSite(id) == Protected {
			return false
		}
	}
	return true
}

// Check topology separately from current defences. A player can shield
// an announced site before a restart. That invalidates the landing, not
// the checkpoint.
func (v *Invasion) footprint(centres formation) ([]uint32, bool) {
	seen := cpcolls.NewSetWithCapacity[uint32](divisionArea)
	tiles := make([]uint32, 0, divisionArea)
	for i, centre := range centres[:centres.count()] {
		disk, ok := v.disk(centre)
		if !ok {
			return nil, false
		}
		joined := i == 0
		for _, id := range disk[:compactSize] {
			if seen.Contains(id) {
				return nil, false
			}
			if !joined && slices.ContainsFunc(v.ground.Neighbours(id), seen.Contains) {
				joined = true
			}
		}
		if !joined {
			return nil, false
		}
		tiles = append(tiles, disk[:compactSize]...)
		seen.Add(disk[:compactSize]...)
	}
	return tiles, true
}

// Use a quiet overseas destination for a split. Limit expensive packing
// attempts per search. If none fits the usual paid birth can still fly.
func (v *Invasion) planDivision(source []*basin, leader *basin) bool {
	m := v.motion
	// A large source can afford the deeper landing. If it lacks ten safe
	// passengers, try the smaller withdrawal before giving up this window.
	count := divisionHearts
	if v.passengers(source, leader, count) == nil {
		count = smallDivisionHearts
	}
	if count == smallDivisionHearts && v.passengers(source, leader, count) == nil {
		return false
	}
	from := leader.heart.Tile
	seed := v.flightSeed(from)
	m.Attempts++
	type candidate struct {
		id      uint32
		nearest float64
	}
	sites := m.ground.LandingSites(from, seed, true)
	options := make([]candidate, 0, len(sites))
	for _, id := range sites {
		if m.pressure(id, nearLanding) > 0 || v.landingSite(id) == Protected {
			continue
		}
		disk, ok := v.disk(id)
		if !ok || !v.clearLanding(disk[:compactSize]) {
			continue
		}
		// Lower proximity means more room between live hearts. A site
		// within 200 km of any heart cannot become a separate front.
		nearest := -1.0
		for heart := range v.Hearts {
			nearest = max(nearest, m.ground.Proximity(heart, id))
			if nearest >= nearBattle {
				break
			}
		}
		if nearest >= nearBattle {
			continue
		}
		// Remember a failed landing as a preference until another
		// group establishes itself. Never override an actual defence.
		if last := m.division.Site; last != 0 && m.colonies[last] == nil {
			nearest = max(nearest, m.ground.Proximity(last, id))
		}
		options = append(options, candidate{id, nearest})
	}
	slices.SortStableFunc(options, func(a, b candidate) int {
		return cmp.Compare(a.nearest, b.nearest)
	})
	for _, site := range options[:min(6, len(options))] {
		id := site.id
		if target, ok := v.fitGroup(id, count); ok {
			m.division.Target = target
			m.Flight = Flight{From: from, To: id, Remaining: gatherBeats + FlightBeats}
			return true
		}
	}
	return false
}

func (v *Invasion) divide(groups []*basin, leader *basin) bool {
	m := v.motion
	d := &m.division
	tiles, ok := v.footprint(d.Target)
	if !ok || !v.clearLanding(tiles) {
		m.abort()
		return false
	}
	pool := v.passengers(v.divisionSource(groups), leader, d.Target.count())
	if pool == nil {
		m.abort()
		return false
	}
	// All failure paths precede the first mutation. Old armour and the
	// actual heart reserves pay for the entire landing. No death, refund,
	// replacement request, or second charge to the seed's helpers.
	d.Rest, d.Population, d.Site = divisionRest, len(v.Hearts), d.Target[0]
	site := d.Target[0]
	m.found(site, leader.colony.Line, v.Beat)
	for i, p := range pool {
		v.moveCore(p, site, [compactSize]uint32(tiles[i*compactSize:]))
	}
	v.finishLanding(leader.heart, v.seedSize())
	return true
}

// Both a division and a reinforcement exchange an intact, paid core for
// the same footprint. Neither operation creates a casualty or a new life.
func (v *Invasion) moveCore(p parcel, home uint32, to [compactSize]uint32) {
	h := p.heart
	delete(v.Hearts, h.Tile)
	for _, id := range p.tiles {
		delete(v.Cells, id)
		v.Freed[id] = v.Beat
		v.motion.division.leave(id, v.Beat)
	}
	h.From, h.Tile, h.Moved, h.Home = h.Tile, to[0], v.Beat, home
	h.AidFrom, h.Aid, h.RemoteAid = 0, 0, false
	v.Hearts[h.Tile] = h
	for _, id := range to {
		v.Cells[id] = &Cell{HP: Armor, Core: h.Tile, Source: h.Tile, Born: v.Beat, Hit: -2}
	}
	v.Cells[h.Tile].HP = 0
}

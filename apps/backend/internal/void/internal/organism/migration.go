package organism

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	quietBeats = 8
	// Three minutes of active play between departures. A blocked or
	// cancelled attempt gets a shorter rest, with no change of target in air.
	migrationRest = 120
	retryRest     = 40
	gatherBeats   = 12
	FlightBeats   = 6
)

// Only a world has migration destinations. Small encounters and
// cropped rehearsals cannot fly into parts of the globe they don't own.
type migrationGround interface {
	Proximity(from, to uint32) float64
	LandingSites(from, seed uint32) []uint32
	LandingSite(id uint32) Site
}

type Flight struct {
	From, To  uint32
	Remaining int
	Held      bool
}

type migration struct {
	ground   migrationGround
	Flight   Flight
	cargo    [matureSize]uint32
	Wait     int
	colonies map[uint32]*colony
	leading  map[uint32]*colony
}

func newMigration(g migrationGround) *migration {
	return &migration{ground: g, Wait: migrationRest, colonies: make(map[uint32]*colony), leading: make(map[uint32]*colony)}
}

func (m *migration) abort() {
	m.Flight = Flight{}
	m.Wait = retryRest
}

// A rescue that strands or recovers sap takes priority over a departure.
func (v *Invasion) recall(h *Heart) {
	if v.motion != nil && v.motion.Flight.From == h.Tile {
		v.motion.abort()
	}
}

func (v *Invasion) canMigrate() bool {
	// A move is area-neutral. Exhausting the rolling allowance for new
	// ground must not indefinitely pin a large colony to one continent.
	e := v.event
	return v.Power > 0 && e != nil && e.response == Steady && !e.settings.Contain && !e.settings.Paused
}

func (v *Invasion) Migration() Flight {
	if v.motion == nil {
		return Flight{}
	}
	f := v.motion.Flight
	f.Held = f.From != 0 && !v.canMigrate()
	return f
}

// Keep the reserve and its fractional credit intact until the first beat
// after landing. A strike cancels the order before normal defence resumes.
func (v *Invasion) inTransit(h *Heart) bool {
	if v.motion == nil {
		return false
	}
	if v.motion.Flight.From == h.Tile {
		return true
	}
	c := v.motion.colonies[h.Home]
	return c != nil && c.Arrived == v.Beat && c.Site == h.Tile
}

func (v *Invasion) interrupt(id uint32) {
	m := v.motion
	if m == nil {
		return
	}
	source := v.Cells[id].Source
	if h := v.Hearts[source]; h != nil {
		if c := m.colonies[h.Home]; c != nil {
			c.Attacked = v.Beat
		}
	}
	if m.Flight.From != 0 && (source == m.Flight.From || slices.Contains(m.cargo[:], id)) {
		m.abort()
	}
}

// The spore stays tethered to the living source until it takes root.
// All 37 tiles remain real targets. No temporary immunity, second heart or
// partial copy can appear, including across a crash between flight beats.
func (v *Invasion) advanceMigration() {
	e := v.event
	if e == nil || !e.outbreak() || v.Beat <= OpeningBeats+CounterBeats {
		return
	}
	if v.motion == nil {
		g, ok := v.ground.(migrationGround)
		if !ok {
			return
		}
		v.motion = newMigration(g)
		v.motion.found(e.origin, e.origin, 0)
		for _, l := range e.landings {
			v.motion.found(l.tile, l.tile, 0)
		}
	}
	m := v.motion
	if m.Flight.From == 0 {
		if m.Wait > 0 && v.canMigrate() {
			m.Wait--
		}
		return
	}
	f := &m.Flight
	h := v.Hearts[f.From]
	if h == nil || len(v.Hearts) < 2 || v.Beat-h.Wounded <= quietBeats || v.defending() {
		m.abort()
		return
	}
	if !v.canMigrate() {
		return
	}
	f.Remaining--
	if f.Remaining > 0 {
		return
	}
	from := v.cargo(h)
	to, _ := v.landing(f.To)
	if from == nil || to == nil || !v.safeDeparture(h, from) {
		m.abort()
		return
	}
	v.transplant(h, from, to)
}

// Check just one candidate in depth at a time. In particular we never
// run a separate connectivity flood for every heart on a large planet.
func (v *Invasion) planFlight(groups []*basin) {
	m := v.motion
	m.Wait = retryRest
	if len(groups) < 2 {
		return
	}
	seed := uint32(v.Beat)*2246822519 + v.event.origin*2654435761 + uint32(len(v.Cells))
	var donor *Heart
	var from []uint32
	var best uint32
	for _, g := range groups {
		h, c := g.heart, g.colony
		// Leave at least a brood's worth of tissue after moving the disk.
		// safeDeparture also checks that no branch would lose its supply.
		if !c.Established || c.resting() || c.founding != nil || c.hearts < 2 || c.size < broodSize+matureSize ||
			len(g.buds) > 0 || len(g.injured) > 0 || len(g.cells) < matureSize || !v.fullRing(h.Tile) {
			continue
		}
		// Prefer a heart inside a well-fed body. Break ties reproducibly,
		// including when restoring the same beat under another map epoch.
		score := ((h.Tile ^ seed) * 3266489917) >> 1
		if len(g.edge) == 0 {
			score += 1 << 31
		}
		if donor == nil || score > best {
			if tiles := v.cargo(h); tiles != nil {
				donor, best, from = h, score, tiles
			}
		}
	}
	if donor == nil || !v.safeDeparture(donor, from) {
		return
	}
	var target uint32
	most := -1
	for _, id := range m.ground.LandingSites(donor.Tile, seed^donor.Tile) {
		if m.crowded(id) {
			continue
		}
		if disk, open := v.landing(id); disk != nil && open > most {
			target, most = id, open
			if open == matureSize {
				break
			}
		}
	}
	if target != 0 {
		copy(m.cargo[:], from)
		m.Flight = Flight{From: donor.Tile, To: target, Remaining: gatherBeats + FlightBeats}
		m.Wait = 0
	}
}

func (m *migration) crowded(id uint32) bool {
	// Leave room for an independent colony, even after several migrations.
	for site := range m.colonies {
		if m.ground.Proximity(site, id) > .99 {
			return true
		}
	}
	return false
}

// Flood exactly the centre and two inner rings to enumerate three rings.
// Geometry never consults flags or defences. Each caller checks its own
// policy, including when a shield is added while the heart is travelling.
func (v *Invasion) disk(id uint32) (tiles [matureSize]uint32, ok bool) {
	tiles[0] = id
	n := 1
	for i := 0; i < 19; i++ {
		if i >= n {
			return tiles, false
		}
		near := v.ground.Neighbours(tiles[i])
		if len(near) != 6 {
			return tiles, false
		}
		for _, t := range near {
			if slices.Contains(tiles[:n], t) {
				continue
			}
			if n == len(tiles) || t == 0 {
				return tiles, false
			}
			tiles[n] = t
			n++
		}
	}
	return tiles, n == len(tiles)
}

func (v *Invasion) landing(id uint32) ([]uint32, int) {
	tiles, ok := v.disk(id)
	if !ok {
		return nil, 0
	}
	open := 0
	for _, t := range tiles {
		if _, recent := v.Freed[t]; recent || v.Cells[t] != nil || len(v.ground.Neighbours(t)) < 6 {
			return nil, 0
		}
		switch v.motion.ground.LandingSite(t) {
		case Protected:
			return nil, 0
		case Vacant:
			open++
		}
		for _, n := range v.ground.Neighbours(t) {
			if v.Cells[n] != nil {
				return nil, 0
			}
		}
	}
	return tiles[:], open
}

func (v *Invasion) cargo(h *Heart) []uint32 {
	if !h.Mature || h.Reserve < v.growthReserve(h) || v.Beat-h.Wounded <= quietBeats {
		return nil
	}
	tiles, ok := v.disk(h.Tile)
	if !ok {
		return nil
	}
	for _, t := range tiles {
		c := v.Cells[t]
		if c == nil || c.Isolated != 0 || c.Investment > 0 || c.Sap != 0 || c.Core != 0 && c.Core != h.Tile ||
			t != h.Tile && c.HP != Armor || len(v.ground.Neighbours(t)) < 6 || v.Beat-c.Hit <= quietBeats {
			return nil
		}
	}
	return tiles[:]
}

func (v *Invasion) safeDeparture(h *Heart, tiles []uint32) bool {
	// Removing the footprint must leave every adjacent piece supplied.
	// Existing orphaned fragments elsewhere are irrelevant to this test.
	seen := cpcolls.NewSet(tiles...)
	queue := make([]uint32, 0, len(v.Cells))
	companion := false
	for id, other := range v.Hearts {
		if id != h.Tile {
			companion = companion || other.Home == h.Home
			queue = append(queue, id)
			seen.Add(id)
		}
	}
	if !companion {
		return false
	}
	for i := 0; i < len(queue); i++ {
		for _, n := range v.connected(queue[i]) {
			if v.Cells[n] != nil && !seen.Contains(n) {
				seen.Add(n)
				queue = append(queue, n)
			}
		}
	}
	attached := false
	for _, t := range tiles {
		for _, n := range v.ground.Neighbours(t) {
			if v.Cells[n] == nil || slices.Contains(tiles, n) {
				continue
			}
			if !seen.Contains(n) {
				return false
			}
			attached = true
		}
	}
	return attached
}

// Reuse the same objects and reserves. A new birth stamp invalidates stale
// strikes. The next partition reassigns the old territory before income.
func (v *Invasion) transplant(h *Heart, from, to []uint32) {
	m := v.motion
	old := m.colonies[h.Home]
	m.Flight = Flight{}
	m.Wait = migrationRest
	if old.Shoot.Leader == h.Tile {
		old.Shoot = shoot{}
	}
	for i, t := range from {
		cell := v.Cells[t]
		v.release(t)
		cell.Core = 0
		cell.Source = to[0]
		cell.Born = v.Beat
		v.Cells[to[i]] = cell
	}
	h.Tile, h.Home = to[0], to[0]
	v.Hearts[h.Tile] = h
	v.markCore(h)
	m.found(h.Tile, old.Line, v.Beat)
}

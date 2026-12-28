package organism

import (
	"cmp"
	"slices"
)

const (
	quietBeats = 8
	// A loss can shorten the rest after landing. A cancelled attempt
	// always gets the same retry interval.
	migrationRest = 60
	retryRest     = 12
	gatherBeats   = 12
	FlightBeats   = 6
)

// Only a world has migration destinations. Small encounters and
// cropped rehearsals cannot fly into parts of the globe they don't own.
type migrationGround interface {
	Proximity(from, to uint32) float64
	LandingSites(from, seed uint32, overseas bool) []uint32
	LandingSite(id uint32) Site
}

type Flight struct {
	From, To  uint32
	Remaining int
	Held      bool
}

type migration struct {
	ground      migrationGround
	Flight      Flight
	recent      activityTrail
	dispersal   dispersal
	division    division
	settleUntil int
	// Charge pins a prospective parent while it saves up. Attempts only
	// advance on a real search, never with click volume or process time.
	Charge, Attempts uint32
	Wait             int
	colonies         map[uint32]*colony
	landedParent     uint32 // confirmed arrival on this beat
	landedGroup      int
	// Eligibility is local even while another heart is flying. Rebuilt
	// from the live partition, never saved with the flight.
	blocks map[uint32]SeedBlock
}

func newMigration(g migrationGround) *migration {
	return &migration{ground: g, Wait: migrationRest, colonies: make(map[uint32]*colony), blocks: make(map[uint32]SeedBlock)}
}

func (m *migration) abort() {
	m.Flight = Flight{}
	m.division.Target = formation{}
	m.Charge = 0
	m.Wait = retryRest
}

// A rescue that strands or recovers sap takes priority over a departure.
func (v *Invasion) recall(h *Heart) {
	if v.motion != nil && v.motion.Charge == h.Tile {
		v.motion.abort()
	}
}

func (v *Invasion) canMigrate() bool {
	e := v.event
	return v.Power > 0 && e != nil && e.response == Steady && !e.settings.Contain && !e.settings.Paused
}

func (v *Invasion) Migration() Flight {
	if v.motion == nil {
		return Flight{}
	}
	f := v.motion.Flight
	f.Held = f.From != 0 && (!v.canMigrate() || f.Remaining == 1 && !v.landingRoom())
	return f
}

// One shared wait for the whole outbreak. It is the earliest time a
// parent can be chosen. Only a flight has a scheduled arrival.
type SeedWindow struct {
	MinimumTiles, Wait        int
	Charging, LandedFrom      uint32
	Suspended                 bool
	ColonyTiles, JourneyBeats int
	MovingHearts              int
}

func (v *Invasion) SeedWindow() SeedWindow {
	if v.motion == nil {
		return SeedWindow{}
	}
	size := v.seedSize()
	w := SeedWindow{
		MinimumTiles: matureSize, Wait: v.motion.Wait, Charging: v.motion.Charge, LandedFrom: v.motion.landedParent,
		Suspended: !v.canMigrate() || size == 0, ColonyTiles: size, JourneyBeats: gatherBeats + FlightBeats,
	}
	if count := max(v.motion.division.Target.count(), v.motion.landedGroup); count > 0 {
		w.ColonyTiles, w.MovingHearts = count*compactSize, count
	}
	return w
}

// The sponsoring heart stays in play during the journey. All arrivals
// start collecting on the beat after they take root.
func (v *Invasion) inTransit(h *Heart) bool {
	if v.motion == nil {
		return false
	}
	if v.motion.Flight.From == h.Tile || v.motion.landedParent == h.Tile {
		return true
	}
	c := v.motion.colonies[h.Home]
	landed := c != nil && c.Arrived == v.Beat && c.Site == h.Tile
	// A travelling core leaves its old tile empty. A local move
	// through living tissue leaves a supplied tile behind.
	return landed || h.Moved == v.Beat && h.From != 0 && v.Freed[h.From] == v.Beat
}

func (v *Invasion) interrupt(id uint32) {
	m := v.motion
	if m == nil {
		return
	}
	m.recent[v.Beat%activityBeats][0] = id
	source := v.Cells[id].Source
	if h := v.Hearts[source]; h != nil {
		if c := m.colonies[h.Home]; c != nil {
			c.Attacked = v.Beat
		}
	}
	// Damage to the parent or its lobes can stop a launch. A single
	// distant click must not interrupt a whole colony.
	if m.Flight.From != 0 && v.Cells[id].Core == m.Flight.From {
		m.abort()
	}
}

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
	m.recent[v.Beat%activityBeats] = [3]uint32{}
	m.landedParent, m.landedGroup = 0, 0
	m.division.advance(v.Beat, v.canMigrate() && v.seedSize() > 0)
	if m.Flight.From == 0 {
		if m.Wait > 0 && v.canMigrate() {
			m.Wait--
		}
		return
	}
	if v.defending() || v.Hearts[m.Flight.From] == nil {
		m.abort()
	}
}

// The parent keeps half its energy. Allies pay one unit per point of
// armour and give the child another quarter tank.
const (
	seedEnergy  = matureCapacity / 2
	seedAid     = matureCapacity / 4
	compactSize = 1 + 6 + 12
)

func landingCost(size int) int {
	return seedEnergy + seedAid + (size-1)*Armor
}

// The operator's rolling limit can be smaller than a full disk. Always
// land whole rings, never reduce the child's energy or bypass that limit.
func (v *Invasion) seedSize() int {
	if v.event == nil {
		return 0
	}
	switch n := v.event.allowance(); {
	case n >= matureSize:
		return matureSize
	case n >= compactSize:
		return compactSize
	default:
		return 0
	}
}

func (v *Invasion) landingRoom() bool {
	size := v.seedSize()
	return size > 0 && (v.motion.division.travelling() || v.event.windowLimit-len(v.Cells) >= size)
}

// A relocation frees the same number of tiles as it occupies in one
// batch. Only a new birth needs room in the net growth allowance.
func (v *Invasion) reservedGrowth() int {
	if v.motion != nil && v.motion.Flight.From != 0 && !v.motion.division.travelling() {
		return v.seedSize()
	}
	return 0
}

// Leave the next footprint within the existing rolling window. Emergency
// repairs still have priority. Never spend the allowance ahead of delivery.
func (v *Invasion) canExpand() bool {
	return v.event == nil || v.event.windowLimit-len(v.Cells) > v.reservedGrowth()
}

type SeedBlock uint8

const (
	SeedReady SeedBlock = iota
	SeedMaturity
	SeedCompanion
	SeedLocalBirth
	SeedRecovery
	SeedCover
	SeedHelpers
)

func (v *Invasion) parentBlock(g *basin) SeedBlock {
	h := g.heart
	switch {
	case !h.Mature:
		return SeedMaturity
	case g.colony.hearts < 2:
		return SeedCompanion
	case h.Nest != 0 || len(g.buds) > 0:
		return SeedLocalBirth
	case !v.readyToBreed(h):
		return SeedRecovery
	case !v.fullRing(h.Tile):
		return SeedCover
	default:
		return SeedReady
	}
}

// The parent is chosen before local nurseries. Once a site is marked for
// a local birth it cannot be traded for a remote one halfway through.
func (v *Invasion) seedParent(groups []*basin, level int) *basin {
	// Once earned, the ability needs a defended body, not enough
	// territory to raise another local heart at the same time.
	required := matureSize
	if level < seedLevel {
		required, _ = nextLevel(level)
	}
	var best *basin
	for _, g := range groups {
		h := g.heart
		if !v.canUse(h, level) || len(g.cells) < required {
			continue
		}
		if v.parentBlock(g) != SeedReady {
			continue
		}
		if h.Tile == v.motion.Charge {
			return g
		}
		if v.dispersing() && best != nil && h.Reserve != best.heart.Reserve {
			if h.Reserve > best.heart.Reserve {
				best = g
			}
			continue
		}
		// Once a daughter colony has raised an eligible parent, let it
		// extend the range. A charge already in progress stays pinned.
		if best == nil || g.colony.Arrived > best.colony.Arrived ||
			g.colony.Arrived == best.colony.Arrived && (h.Reserve > best.heart.Reserve ||
				h.Reserve == best.heart.Reserve && len(g.cells) > len(best.cells)) {
			best = g
		}
	}
	return best
}

// Recompute offers from the live partition. After a loss healthy allies
// can spend down to their ordinary growth reserve to help a launch.
// Debit only once both source and destination pass their final checks.
func (v *Invasion) fundSeed(groups []*basin, parent *basin, size int) (saving, funded bool) {
	var helpers []*basin
	for _, g := range groups {
		h := g.heart
		if g != parent && h.Mature && h.Nest == 0 && g.body > 0 && len(g.buds) == 0 && len(g.injured) == 0 &&
			v.Beat-h.Wounded > quietBeats && v.fullRing(h.Tile) && !g.colony.needsPair() {
			helpers = append(helpers, g)
		}
	}
	if len(helpers) < 2 {
		return false, false
	}
	// The fullest reserves commit first. Only the helpers needed to cover
	// the shortfall suspend ordinary expansion while saving.
	slices.SortFunc(helpers, func(a, b *basin) int {
		if n := b.heart.Reserve - a.heart.Reserve; n != 0 {
			return n
		}
		return cmp.Compare(a.heart.Tile, b.heart.Tile)
	})
	floor := seedEnergy
	if v.dispersing() {
		floor = matureReserve
	}
	left := landingCost(size) - seedEnergy
	for _, g := range helpers {
		g.pledge = min(left, max(0, g.heart.Reserve-max(floor, v.growthReserve(g.heart))))
		left -= g.pledge
		if left == 0 {
			break
		}
	}
	if left > 0 {
		// Avoid freezing a large population for a few missing units.
		for _, g := range helpers {
			g.pledge = 0
		}
		for _, g := range helpers[:2] {
			g.saving = true
		}
	}
	return true, left == 0
}

func (v *Invasion) seed(groups []*basin) bool {
	m := v.motion
	if m == nil {
		return false
	}
	clear(m.blocks)
	for _, g := range groups {
		if g.heart.Level == seedLevel {
			if block := v.parentBlock(g); block != SeedReady {
				m.blocks[g.heart.Tile] = block
			}
		}
	}
	if m.Wait != 0 {
		return false
	}
	size := v.seedSize()
	if size == 0 {
		if m.Flight.From != 0 {
			m.abort()
		}
		m.Charge = 0
		return false
	}
	if !v.canMigrate() {
		return false
	}
	// A confirmed journey owns the route. Before a spore commits,
	// the collective can instead move an existing group at no cost.
	if m.division.travelling() {
		return v.advanceDivision(groups)
	}
	if m.Flight.From == 0 && v.startDivision(groups) {
		return false
	}
	parent := v.seedParent(groups, seedLevel)
	f := &m.Flight
	if f.From != 0 && (parent == nil || parent.heart.Tile != f.From || parent.heart.Reserve != matureCapacity) {
		m.abort()
		return false
	}
	if parent == nil {
		m.Charge = 0
		// A ready site normally divides as soon as it reaches 182 cells.
		// Let one sheltered adult keep its territory long enough to finish
		// level four. No flight, destination or sponsor is committed yet.
		if len(groups) >= 3 {
			if leader := v.seedParent(groups, aidLevel); leader != nil {
				leader.saving = true
			}
		}
		return false
	}
	h := parent.heart
	saving, funded := v.fundSeed(groups, parent, size)
	if f.From == 0 {
		// With too few helpers, let the colony breed locally first.
		m.Charge = 0
		if saving {
			m.Charge = h.Tile
			if funded && h.Reserve == matureCapacity {
				v.planFlight(h)
			}
		} else {
			m.blocks[h.Tile] = SeedHelpers
		}
		return false
	}
	// Helpers can replace a missing offer until landing. Keep the target
	// fixed even if a sponsor has to repair itself during the flight.
	if f.Remaining > 1 {
		f.Remaining--
		return false
	}
	if !v.landingRoom() {
		return false
	}
	if !funded {
		m.abort()
		return false
	}
	to, _ := v.landing(f.To)
	if to == nil {
		m.abort()
		return false
	}
	for _, g := range groups {
		g.heart.Reserve -= g.pledge
	}
	v.plant(h, to[:size])
	return true
}

func (v *Invasion) flightSeed(from uint32) uint32 {
	return v.event.origin*2654435761 + from*2246822519 + v.motion.Attempts*3266489917
}

// Stable across reloads, attacks and changes in click rate. The geography
// sampler still favours regional hops with occasional ocean crossings.
func (v *Invasion) planFlight(donor *Heart) {
	m := v.motion
	seed := v.flightSeed(donor.Tile)
	m.Attempts++
	var target uint32
	most, quietest := -1, activityBeats+1
	// Keep the same range on a retry. The third launch attempt and
	// every fifth after that look overseas, even on a crowded map.
	overseas := m.Attempts%5 == 3
	for i := uint32(0); i < 3 && target == 0; i++ {
		for _, id := range m.ground.LandingSites(donor.Tile, seed+i*2246822519, overseas) {
			if m.crowded(id) {
				continue
			}
			disk, open := v.landing(id)
			if disk == nil {
				continue
			}
			heat := m.pressure(id, nearLanding)
			if heat > quietest || heat == quietest && open <= most {
				continue
			}
			target, most, quietest = id, open, heat
			if heat == 0 && open == v.seedSize() {
				break
			}
		}
	}
	if target == 0 {
		m.abort()
		return
	}
	m.Flight = Flight{From: donor.Tile, To: target, Remaining: gatherBeats + FlightBeats}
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
	for _, t := range tiles[:v.seedSize()] {
		switch v.landingSite(t) {
		case Protected:
			return nil, 0
		case Vacant:
			open++
		}
	}
	return tiles[:], open
}

func (v *Invasion) landingSite(id uint32) Site {
	for _, n := range v.ground.Neighbours(id) {
		if v.Cells[n] != nil {
			return Protected
		}
	}
	return v.landingGround(id)
}

func (v *Invasion) landingGround(id uint32) Site {
	if _, recent := v.Freed[id]; recent || v.Cells[id] != nil || v.motion.division.Vacated[id] > v.Beat || len(v.ground.Neighbours(id)) != 6 {
		return Protected
	}
	return v.motion.ground.LandingSite(id)
}

func (v *Invasion) finishLanding(parent *Heart, size int) {
	m := v.motion
	m.landedParent = parent.Tile
	m.landedGroup = m.division.Target.count()
	m.division.Target = formation{}
	// This birth fulfils the last outstanding replacement request. Even
	// at high income it cannot leave that same loss available for a bud.
	m.dispersal.Pending, m.dispersal.Outpost = false, 0
	m.settleUntil = max(m.settleUntil, v.Beat+v.settlementBeats(size))
	m.Flight = Flight{}
	m.Charge = 0
	m.Wait = migrationRest
	if v.dispersing() {
		m.Wait = WindowBeats
	}
}

func (v *Invasion) plant(parent *Heart, to []uint32) {
	m := v.motion
	parent.Reserve -= seedEnergy
	v.finishLanding(parent, len(to))
	for _, id := range to {
		v.Cells[id] = &Cell{HP: Armor, Source: to[0], Born: v.Beat, Hit: -2}
	}
	child := v.addHeart(to[0], seedEnergy+seedAid)
	child.Mature, child.Home = true, to[0]
	v.markCore(child)
	m.found(child.Home, m.colonies[parent.Home].Line, v.Beat)
}

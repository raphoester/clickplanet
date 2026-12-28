package organism

import (
	"errors"
	"maps"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Checkpoint is the private state of a world eruption at a flush boundary.
// The host may encode it after releasing the map lock. Topology belongs to the
// board, so only paid routes and their recent scars need to travel with it.
type Checkpoint struct {
	Support       support
	Trend         trendWindow
	Activity      Activity
	Rules         Rules
	Beat          int
	Cells         []savedCell
	Hearts        []savedHeart
	Freed         map[uint32]int
	Fallen        []uint32
	Origin, Spore uint32
	Single        bool
	Settings      Settings
	// Absent in original checkpoints, which allowed 50–200%.
	MaxStrength                         int
	Opening, InitialHearts, WindowLimit int
	SupplyRemainder                     int
	History, Lows                       [WindowBeats]int
	Reference, Cursor                   int
	Response                            Response
	Hold, Cooldown, Defences, Brakes    int
	Roots, Order                        []uint32
	Consumed                            int
	SecondRoots, SecondOrder            []uint32
	SecondConsumed                      int
	ExtraLandings                       []savedLanding
	OpeningShields                      map[uint32]int
	SeaClock                            int
	Tides                               []savedTide
	Lanes                               []savedLane
	Motion                              *savedMigration
}

// A collective order can have a low-level, partially charged leader.
// Older readers cannot validate that order. On rollback they drop the
// entire plan, including the marker, while every heart is still at home.
type savedTransfer struct {
	Flight Flight
	Target formation
}

type savedMigration struct {
	Dispersal dispersal
	Division  division
	// Older readers reject division vacancies before the first convoy.
	// On rollback they can forget these optional growth exclusions.
	EarlyVacancies map[uint32]int
	// A reader without division support must not buy a child at the
	// announced destination of a group on rollback.
	Convoy   Flight // legacy group sponsored by a fully charged level-five heart
	Transfer savedTransfer
	// Older readers expect all ten slots to be filled. Like an earlier
	// rollback, they can safely forget a plan while the cores are at home.
	SmallTransfer    savedTransfer
	SmallPopulation  int
	SettleUntil      int
	Recent           activityTrail
	Charge, Attempts uint32
	// Legacy readers must not turn a seed into a relocation on rollback.
	Flight   Flight
	Seed     Flight
	Wait     int
	Colonies []colonyState
	// Older readers reject six-step paths. On rollback they can re-aim
	// these shoots without losing any already purchased tissue.
	FirstShoots map[uint32]shoot
}

func (v *Invasion) restoreMigration(s *savedMigration, last uint32) bool {
	if s == nil {
		// Pre-migration saves start a fresh quiet period on their next beat.
		return true
	}
	g, ok := v.ground.(migrationGround)
	// Existing worlds may have up to fifteen minutes left on the previous
	// clock. Shorten that wait without restarting a countdown or a flight.
	const longestSavedRest = 600
	if !ok || !v.event.outbreak() || v.Beat <= OpeningBeats+CounterBeats || s.Wait < 0 || s.Wait > longestSavedRest {
		return false
	}
	if !s.Recent.valid(last) || !s.Dispersal.valid(v.Beat, last) {
		return false
	}
	// Settlement is priced once, at a minimum of one energy per beat.
	if s.SettleUntil < 0 || s.SettleUntil-v.Beat > landingCost(matureSize)+matureCapacity {
		return false
	}
	m := newMigration(g)
	small := s.SmallTransfer != (savedTransfer{})
	collective := small || s.Transfer != (savedTransfer{})
	if collective {
		order := s.Transfer
		if small {
			if order != (savedTransfer{}) {
				return false
			}
			order = s.SmallTransfer
		}
		if s.Charge != 0 || s.Convoy != (Flight{}) || s.Division.Target != (formation{}) ||
			order.Flight.From == 0 || order.Target[0] == 0 {
			return false
		}
		// Share the formation and route validation with older convoys.
		normalized := *s
		normalized.Convoy, normalized.Division.Target, normalized.Charge = order.Flight, order.Target, order.Flight.From
		s = &normalized
	}
	if !v.restoreDivision(m, s, last) {
		return false
	}
	m.settleUntil = s.SettleUntil
	m.recent, m.dispersal = s.Recent, s.Dispersal
	m.Flight, m.Wait = s.Seed, min(s.Wait, migrationRest)
	if m.division.travelling() {
		m.Flight = s.Convoy
	}
	m.Charge, m.Attempts = s.Charge, s.Attempts
	if h := v.Hearts[m.Charge]; m.Charge != 0 && (m.Wait != 0 || h == nil || !h.Mature || h.Nest != 0 || !collective && !v.canUse(h, seedLevel)) {
		return false
	}
	validFlight := func(f Flight) bool {
		return m.Wait == 0 && !f.Held && f.From != 0 && v.Hearts[f.From] != nil &&
			f.To != 0 && f.To <= last && f.To != f.From && f.Remaining >= 1 && f.Remaining <= gatherBeats+FlightBeats
	}
	// A move from the previous engine never took anything off the map.
	// Retire that order with no cost. New flights have a separate field.
	if old := s.Flight; old != (Flight{}) {
		if !validFlight(old) || m.Charge != 0 || m.Flight != (Flight{}) {
			return false
		}
		m.abort()
	}
	f := m.Flight
	if f != (Flight{}) {
		if !validFlight(f) || m.Charge != f.From {
			return false
		}
		if reserve := v.Hearts[f.From].Reserve; reserve < matureReserve || !collective && reserve != matureCapacity {
			return false
		}
		if _, ok := v.disk(f.To); !ok {
			return false
		}
	}
	const oldFirstLeg = 5
	for _, home := range s.Colonies {
		if home.Site == 0 || home.Site > last || home.Line == 0 || home.Line > last || home.Arrived < 0 || home.Arrived > v.Beat ||
			home.Attacked < 0 || home.Attacked > v.Beat || m.colonies[home.Site] != nil ||
			home.Fallen != 0 && !slices.Contains(v.fallen, home.Fallen) {
			return false
		}
		if first, ok := s.FirstShoots[home.Site]; ok {
			if first.Length != firstLeg || home.Shoot != (shoot{}) {
				return false
			}
			home.Shoot = first
		}
		p := home.Shoot
		if p.Leader > last || p.Behind > last || p.Step < 0 || p.Step > p.Length || p.Share < 0 || p.Share >= 10 || p.Misses < 0 || p.Misses >= fullLeg ||
			p.Length != 0 && (p.Length != oldFirstLeg && p.Length != firstLeg && p.Length != fullLeg || p.Leader == 0) {
			return false
		}
		previous := p.Leader
		for _, next := range p.Path[:p.Length] {
			if next == 0 || next > last || !slices.Contains(v.ground.Neighbours(previous), next) {
				return false
			}
			previous = next
		}
		// Re-aim an old order still at its starting point. Keep any paid
		// tiles, and let every already advancing five-row shoot finish.
		if !home.Established && p.Length == oldFirstLeg && p.Step == 0 {
			home.Shoot = shoot{Leader: p.Leader, Behind: p.Behind}
		}
		m.colonies[home.Site] = &colony{colonyState: home}
	}
	for site := range s.FirstShoots {
		if m.colonies[site] == nil {
			return false
		}
	}
	for _, h := range v.Hearts {
		if h.Home != 0 {
			if m.colonies[h.Home] == nil {
				return false
			}
			m.colonies[h.Home].hearts++
		}
	}
	if f.From != 0 {
		h := v.Hearts[f.From]
		if c := m.colonies[h.Home]; c == nil || !h.Mature || !collective && !c.Established {
			return false
		}
	}
	v.motion = m
	return true
}

func (v *Invasion) restoreDivision(m *migration, s *savedMigration, last uint32) bool {
	d := s.Division
	if n := s.SmallPopulation; n != 0 {
		if n < 2*smallDivisionHearts || n >= 2*divisionHearts || d.Population != 2*divisionHearts {
			return false
		}
		d.Population = n
	}
	if d.Retry < 0 || d.Retry > retryRest || d.Retry != 0 && (d.Rest != 0 || d.travelling()) {
		return false
	}
	if d.Rest < 0 || d.Rest > divisionRest || d.Site > last || (d.Population == 0) != (d.Site == 0) || d.Population > int(last) ||
		d.Population != 0 && d.Population < 2*smallDivisionHearts || d.Population == 0 && (d.Rest != 0 || len(d.Vacated) != 0) {
		return false
	}
	if d.Population == 0 {
		d.Vacated = s.EarlyVacancies
	} else if len(s.EarlyVacancies) != 0 {
		return false
	}
	for id, until := range d.Vacated {
		if id == 0 || id > last || until <= v.Beat || until-v.Beat > vacancyBeats || v.Cells[id] != nil {
			return false
		}
	}
	if d.Target != (formation{}) {
		count := divisionHearts
		if s.SmallTransfer != (savedTransfer{}) {
			count = smallDivisionHearts
		}
		if s.Convoy == (Flight{}) || s.Seed != (Flight{}) || d.Rest != 0 || d.Target[0] != s.Convoy.To ||
			slices.ContainsFunc(d.Target[:count], func(id uint32) bool { return id == 0 || id > last }) ||
			slices.ContainsFunc(d.Target[count:], func(id uint32) bool { return id != 0 }) {
			return false
		}
		if _, ok := v.footprint(d.Target); !ok {
			return false
		}
	} else if s.Convoy != (Flight{}) {
		return false
	}
	m.division = d
	m.division.Vacated = maps.Clone(d.Vacated)
	return true
}

// Keep the original spore fields on the wire for older checkpoints.
type savedLanding struct {
	Tile         uint32
	Roots, Order []uint32
	Consumed     int
}

// A snapshot is traversed once. Store a flat copy while holding the map
// lock rather than building a second index of every tile.
type savedCell struct {
	ID uint32
	Cell
}

// Keep the embedded Heart compatible with previously saved worlds.
// Gob ignores the retired temporary defence fields.
type savedHeart struct{ Heart }

type savedTide struct {
	Index, Paid, Departure int
}

type savedLane struct {
	Index int
	Ends  [2]uint32
	Filament
	Cut int
}

func (v *Invasion) Checkpoint() *Checkpoint {
	if v == nil || v.event == nil || len(v.Cells) == 0 {
		return nil
	}
	e := v.event
	s := &Checkpoint{
		Support: e.support, Trend: e.trend,
		Activity: v.Activity, Rules: v.Rules, Beat: v.Beat, Cells: make([]savedCell, 0, len(v.Cells)),
		Freed: maps.Clone(v.Freed), Origin: e.origin, Single: e.single, Settings: e.settings, MaxStrength: MaxStrength,
		Fallen:  slices.Clone(v.fallen),
		Opening: e.opening, InitialHearts: e.initialHearts, WindowLimit: e.windowLimit,
		SupplyRemainder: e.supplyRemainder,
		History:         e.history, Lows: e.lows, Reference: e.reference, Cursor: e.cursor, Response: e.response,
		Hold: e.hold, Cooldown: e.cooldown, Defences: e.defences, Brakes: e.brakes, SeaClock: v.sea.clock,
	}
	for id, c := range v.Cells {
		s.Cells = append(s.Cells, savedCell{ID: id, Cell: *c})
	}
	for _, id := range v.Centres() {
		h := v.Hearts[id]
		s.Hearts = append(s.Hearts, savedHeart{Heart: *h})
	}
	if m := v.motion; m != nil {
		s.Motion = &savedMigration{Charge: m.Charge, Attempts: m.Attempts, Seed: m.Flight, Wait: m.Wait, Colonies: make([]colonyState, 0, len(m.colonies))}
		s.Motion.Recent, s.Motion.Dispersal = m.recent, m.dispersal
		s.Motion.Division = m.division
		if m.division.Population == 0 {
			s.Motion.EarlyVacancies = maps.Clone(m.division.Vacated)
			s.Motion.Division.Vacated = nil
		} else {
			s.Motion.Division.Vacated = maps.Clone(m.division.Vacated)
			// Pre-upgrade readers only accept a historic population of 20+
			// after a landing. It is never a threshold for another departure.
			if m.division.Population < 2*divisionHearts {
				s.Motion.SmallPopulation = m.division.Population
				s.Motion.Division.Population = 2 * divisionHearts
			}
		}
		if m.division.travelling() {
			order := savedTransfer{Flight: m.Flight, Target: m.division.Target}
			if order.Target.count() == smallDivisionHearts {
				s.Motion.SmallTransfer = order
			} else {
				s.Motion.Transfer = order
			}
			s.Motion.Seed, s.Motion.Charge, s.Motion.Division.Target = Flight{}, 0, formation{}
		}
		s.Motion.SettleUntil = m.settleUntil
		for _, site := range sorted(m.colonies) {
			home := m.colonies[site].colonyState
			if home.Shoot.Length == firstLeg {
				if s.Motion.FirstShoots == nil {
					s.Motion.FirstShoots = make(map[uint32]shoot)
				}
				s.Motion.FirstShoots[site], home.Shoot = home.Shoot, shoot{}
			}
			s.Motion.Colonies = append(s.Motion.Colonies, home)
		}
	}
	if w := e.wave; w != nil {
		s.Roots, s.Order, s.Consumed = slices.Clone(w.roots), slices.Clone(w.order), w.consumed
		s.OpeningShields = maps.Clone(e.openingShields)
	}
	for i, l := range e.landings {
		x := savedLanding{Tile: l.tile}
		if w := l.plan; w != nil {
			x.Roots, x.Order, x.Consumed = slices.Clone(w.roots), slices.Clone(w.order), w.consumed
		}
		if i == 0 {
			s.Spore, s.SecondRoots, s.SecondOrder, s.SecondConsumed = x.Tile, x.Roots, x.Order, x.Consumed
		} else {
			s.ExtraLandings = append(s.ExtraLandings, x)
		}
	}
	for i, t := range v.sea.tides {
		if t.paid != 0 || t.departure != 0 {
			s.Tides = append(s.Tides, savedTide{i, t.paid, t.departure})
		}
	}
	for i, l := range v.sea.lanes {
		if l.From != 0 || l.cut != 0 {
			s.Lanes = append(s.Lanes, savedLane{i, l.ends, l.Filament, l.cut})
		}
	}
	return s
}

var ErrCheckpoint = errors.New("invalid world invasion checkpoint")

// Never re-plan on restart. A site may now be protected, and resampling
// would move the announced landing or replay a previously skipped branch.
func (s *Checkpoint) restoreWaves(e *event, last uint32) bool {
	if len(s.ExtraLandings) > MaxFronts-2 || s.Single && s.Spore != 0 ||
		s.Spore == 0 && (len(s.ExtraLandings)+len(s.SecondRoots)+len(s.SecondOrder) != 0 || s.SecondConsumed != 0) {
		return false
	}
	var seen *cpcolls.Set[uint32]
	if s.Beat < OpeningBeats {
		seen = cpcolls.NewSetWithCapacity[uint32](OpeningSize + len(s.ExtraLandings)*ColonySize)
	}
	restore := func(x savedLanding, size, offset int) (*wave, bool) {
		if s.Beat >= OpeningBeats {
			return nil, s.Opening > 0 && len(x.Order)+len(x.Roots) == 0 && x.Consumed == 0
		}
		w := &wave{roots: x.Roots, order: x.Order, consumed: x.Consumed}
		centre := x.Tile
		if len(w.order) != size || len(w.roots) != openingHearts || w.roots[0] != centre || w.order[0] != centre ||
			w.consumed != w.target(max(0, s.Beat-offset), OpeningBeats-offset) {
			return nil, false
		}
		for _, id := range w.order {
			if id == 0 || id > last || seen.Contains(id) {
				return nil, false
			}
			seen.Add(id)
		}
		for i, root := range w.roots {
			if !slices.Contains(w.order, root) || slices.Contains(w.roots[:i], root) {
				return nil, false
			}
		}
		w.roots, w.order = slices.Clone(x.Roots), slices.Clone(x.Order)
		return w, true
	}
	size := ColonySize
	if !s.Single && s.Spore == 0 {
		size = localSize
	}
	var ok bool
	e.wave, ok = restore(savedLanding{s.Origin, s.Roots, s.Order, s.Consumed}, size, 0)
	if !ok {
		return false
	}
	var landings []savedLanding
	if s.Spore != 0 {
		first := savedLanding{s.Spore, s.SecondRoots, s.SecondOrder, s.SecondConsumed}
		landings = append([]savedLanding{first}, s.ExtraLandings...)
	}
	for _, x := range landings {
		if x.Tile == 0 || x.Tile > last || x.Tile == s.Origin ||
			slices.ContainsFunc(e.landings, func(l landing) bool { return l.tile == x.Tile }) {
			return false
		}
		w, valid := restore(x, ColonySize, SporeBeat)
		if !valid {
			return false
		}
		e.landings = append(e.landings, landing{x.Tile, w})
	}
	for id, level := range s.OpeningShields {
		if level <= 0 || !seen.Contains(id) {
			return false
		}
	}
	e.openingShields = maps.Clone(s.OpeningShields)
	return true
}

// Restore resumes at the next beat. There is no catch-up during downtime.
// A missing heart can be legitimate until the next partition pass.
func Restore(g Ground, last uint32, s *Checkpoint) (*Invasion, error) {
	if g == nil || s == nil || s.Origin == 0 || s.Origin > last || s.Beat < 0 || len(s.Cells) == 0 ||
		s.Cursor < 0 || s.Cursor >= WindowBeats || !s.Trend.valid() ||
		s.SupplyRemainder < 0 || s.SupplyRemainder >= supplyPrecision ||
		s.Rules.Typical <= 0 || s.Rules.Share <= 0 || s.Rules.Share > 1 || s.Activity.Average <= 0 ||
		s.SeaClock < 0 || s.SeaClock > s.Beat {
		return nil, ErrCheckpoint
	}
	settings := s.Settings
	switch s.MaxStrength {
	case 0:
		if settings.Strength < 50 || settings.Strength > 200 {
			return nil, ErrCheckpoint
		}
	case MaxStrength:
		if !ValidStrength(settings.Strength) {
			return nil, ErrCheckpoint
		}
	default:
		return nil, ErrCheckpoint
	}
	e := &event{
		support: s.Support, trend: s.Trend,
		origin: s.Origin, single: s.Single, settings: settings, opening: s.Opening, initialHearts: s.InitialHearts,
		supplyRemainder: s.SupplyRemainder, history: s.History, lows: s.Lows, reference: s.Reference, cursor: s.Cursor,
		response: s.Response, hold: s.Hold, cooldown: s.Cooldown, defences: s.Defences, brakes: s.Brakes,
	}
	if !s.restoreWaves(e, last) {
		return nil, ErrCheckpoint
	}
	v := &Invasion{
		ground: g, sea: newSea(g.Passages()), event: e, Rules: s.Rules, Beat: s.Beat, Activity: s.Activity,
		Cells: make(map[uint32]*Cell, len(s.Cells)), Hearts: make(map[uint32]*Heart, len(s.Hearts)), Freed: maps.Clone(s.Freed),
	}
	if v.Freed == nil {
		v.Freed = make(map[uint32]int)
	}
	for _, id := range s.Fallen {
		if id == 0 || id > last || s.Motion == nil {
			return nil, ErrCheckpoint
		}
	}
	v.fallen = slices.Clone(s.Fallen)
	for _, saved := range s.Cells {
		id, c := saved.ID, saved.Cell
		if v.Cells[id] != nil || id == 0 || id > last || g.Site(id) == Protected || c.HP < 0 || c.HP > Armor || (c.HP == 0 && c.Core != id) || c.Source > last || c.Sponsor > last || c.Core > last || c.Born < 0 || c.Born > v.Beat {
			return nil, ErrCheckpoint
		}
		c.Sponsor = 0 // Source already holds the physical supplier in old saves.
		v.Cells[id] = &c
	}
	for _, h := range s.Hearts {
		// Before progression, adult hearts could already breed. Preserve
		// that capability and honour a spore that was already announced.
		if h.Level == 0 && h.Experience == 0 {
			h.Level = firstLevel
			if h.Mature && s.Beat > OpeningBeats+CounterBeats {
				h.Level = broodLevel
			}
			if s.Motion != nil && s.Motion.Charge == h.Tile {
				h.Level = seedLevel
			}
		}
		if !h.validLevel() || h.Nest != 0 && !v.canUse(&h.Heart, broodLevel) ||
			h.Moved < 0 || h.Moved > s.Beat || h.From > last || h.AidFrom > last {
			return nil, ErrCheckpoint
		}
		cell := v.Cells[h.Tile]
		if cell == nil || cell.Core != h.Tile || v.Hearts[h.Tile] != nil || h.Reserve < 0 || h.Reserve > h.Capacity() || h.Nest > last || h.Nest != 0 && (!h.Mature || h.Nest == h.Tile) {
			return nil, ErrCheckpoint
		}
		// Old saves kept ordinary tile HP on a heart. Do not convert it
		// into free energy or let a spent heart revive on the first beat.
		cell.HP = 0
		v.Hearts[h.Tile] = &h.Heart
	}
	v.sea.clock = s.SeaClock
	for _, t := range s.Tides {
		if t.Index < 0 || t.Index >= len(v.sea.tides) {
			return nil, ErrCheckpoint
		}
		tide := v.sea.tides[t.Index]
		tide.paid, tide.departure = t.Paid, t.Departure
	}
	for _, p := range s.Lanes {
		if p.Index < 0 || p.Index >= len(v.sea.lanes) {
			return nil, ErrCheckpoint
		}
		l := v.sea.lanes[p.Index]
		if l.ends != p.Ends || p.Remaining < 0 || p.Remaining > Budding ||
			p.From != 0 && (!slices.Contains(l.ends[:], p.From) || l.other(p.From) != p.To || v.Cells[p.From] == nil || p.Remaining == 0 && v.Cells[p.To] == nil) {
			return nil, ErrCheckpoint
		}
		l.Filament, l.cut = p.Filament, p.Cut
	}
	for id, c := range v.Cells {
		if c.HP == 0 && v.Hearts[id] == nil {
			return nil, ErrCheckpoint
		}
	}
	v.discardSpentHearts()
	if !v.restoreMigration(s.Motion, last) {
		return nil, ErrCheckpoint
	}
	if e.wave == nil {
		// Reapply the current rate to the saved rolling lows. A checkpoint
		// can predate the current allowance even at the same base power.
		e.bound(len(v.Cells))
	}
	return v, nil
}

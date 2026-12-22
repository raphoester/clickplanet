package void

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
	Activity                            Activity
	Rules                               Rules
	Beat                                int
	Cells                               []savedCell
	Hearts                              []savedHeart
	Freed                               map[uint32]int
	Origin, Spore                       uint32
	Single                              bool
	Settings                            Settings
	Opening, InitialHearts, WindowLimit int
	History, Lows                       [WindowBeats]int
	Reference, Cursor                   int
	Response                            Response
	Hold, Cooldown, Defences, Brakes    int
	Roots, Order                        []uint32
	Consumed                            int
	SecondRoots, SecondOrder            []uint32
	SecondConsumed                      int
	SeaClock                            int
	Tides                               []savedTide
	Lanes                               []savedLane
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
		Activity: v.Activity, Rules: v.Rules, Beat: v.Beat, Cells: make([]savedCell, 0, len(v.Cells)),
		Freed: maps.Clone(v.Freed), Origin: e.origin, Spore: e.spore, Single: e.single, Settings: e.settings,
		Opening: e.opening, InitialHearts: e.initialHearts, WindowLimit: e.windowLimit,
		History: e.history, Lows: e.lows, Reference: e.reference, Cursor: e.cursor, Response: e.response,
		Hold: e.hold, Cooldown: e.cooldown, Defences: e.defences, Brakes: e.brakes, SeaClock: v.sea.clock,
	}
	for id, c := range v.Cells {
		s.Cells = append(s.Cells, savedCell{ID: id, Cell: *c})
	}
	for _, id := range v.Centres() {
		h := v.Hearts[id]
		s.Hearts = append(s.Hearts, savedHeart{Heart: *h})
	}
	if w := e.wave; w != nil {
		s.Roots, s.Order, s.Consumed = slices.Clone(w.roots), slices.Clone(w.order), w.consumed
	}
	if w := e.second; w != nil {
		s.SecondRoots, s.SecondOrder, s.SecondConsumed = slices.Clone(w.roots), slices.Clone(w.order), w.consumed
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
	if s.Spore > last || s.Spore == s.Origin || s.Single && s.Spore != 0 {
		return false
	}
	if s.Beat >= OpeningBeats {
		return s.Opening > 0 && len(s.Order)+len(s.Roots)+len(s.SecondOrder)+len(s.SecondRoots) == 0 &&
			s.Consumed == 0 && s.SecondConsumed == 0
	}
	seen := cpcolls.NewSetWithCapacity[uint32](OpeningSize)
	valid := func(w *wave, centre uint32, size, offset int) bool {
		if len(w.order) != size || len(w.roots) != openingHearts || w.roots[0] != centre || w.order[0] != centre ||
			w.consumed != w.target(max(0, s.Beat-offset), OpeningBeats-offset) {
			return false
		}
		for _, id := range w.order {
			if id == 0 || id > last || seen.Contains(id) {
				return false
			}
			seen.Add(id)
		}
		for i, root := range w.roots {
			if !slices.Contains(w.order, root) || slices.Contains(w.roots[:i], root) {
				return false
			}
		}
		return true
	}
	e.wave = &wave{roots: slices.Clone(s.Roots), order: slices.Clone(s.Order), consumed: s.Consumed}
	if s.Spore == 0 {
		size := localSize
		if s.Single {
			size = ColonySize
		}
		return len(s.SecondRoots)+len(s.SecondOrder) == 0 && s.SecondConsumed == 0 && valid(e.wave, s.Origin, size, 0)
	}
	e.second = &wave{roots: slices.Clone(s.SecondRoots), order: slices.Clone(s.SecondOrder), consumed: s.SecondConsumed}
	return valid(e.wave, s.Origin, ColonySize, 0) && valid(e.second, s.Spore, ColonySize, SporeBeat)
}

// Restore resumes at the next beat. There is no catch-up during downtime.
// A missing heart can be legitimate until the next partition pass.
func Restore(g Ground, last uint32, s *Checkpoint) (*Invasion, error) {
	if g == nil || s == nil || s.Origin == 0 || s.Origin > last || s.Beat < 0 || len(s.Cells) == 0 ||
		s.Settings.Strength < 50 || s.Settings.Strength > 200 || s.Cursor < 0 || s.Cursor >= WindowBeats ||
		s.Rules.Typical <= 0 || s.Rules.Share <= 0 || s.Rules.Share > 1 || s.Activity.Average <= 0 ||
		s.SeaClock < 0 || s.SeaClock > s.Beat {
		return nil, ErrCheckpoint
	}
	e := &event{
		origin: s.Origin, spore: s.Spore, single: s.Single, settings: s.Settings, opening: s.Opening, initialHearts: s.InitialHearts,
		windowLimit: s.WindowLimit, history: s.History, lows: s.Lows, reference: s.Reference, cursor: s.Cursor,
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
	for _, saved := range s.Cells {
		id, c := saved.ID, saved.Cell
		if v.Cells[id] != nil || id == 0 || id > last || g.Site(id) == Protected || c.HP < 0 || c.HP > Armor || (c.HP == 0 && c.Core != id) || c.Source > last || c.Core > last || c.Born < 0 || c.Born > v.Beat {
			return nil, ErrCheckpoint
		}
		v.Cells[id] = &c
	}
	for _, h := range s.Hearts {
		cell := v.Cells[h.Tile]
		if cell == nil || cell.Core != h.Tile || v.Hearts[h.Tile] != nil || h.Reserve < 0 || h.Reserve > h.Capacity() {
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
	return v, nil
}

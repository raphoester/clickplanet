package inmemory_tile_storage

import (
	"slices"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

const (
	settled = uint32(planetv1.TerrainAttribute_TERRAIN_ATTRIBUTE_SETTLED)
	blocked = uint32(planetv1.TerrainAttribute_TERRAIN_ATTRIBUTE_BLOCKED)
	mined   = uint32(planetv1.TerrainAttribute_TERRAIN_ATTRIBUTE_MINE)
	trapped = uint32(planetv1.TerrainAttribute_TERRAIN_ATTRIBUTE_TRAP)
)

func (s *Storage) occupationFrozen() bool {
	return s.OccupationFrozen != nil && bool(s.OccupationFrozen())
}

func (s *Storage) occupationCost() int {
	if s.TrapCost == nil {
		return 0
	}
	return max(0, s.TrapCost())
}

func (s *Storage) ReadOccupation(epoch uint32, batch string, cursor uint64, terrain bool) clicks.OccupationView {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &s.occupation
	v := clicks.OccupationView{Version: s.version, World: a.enabled, Frozen: s.occupationFrozen(), Revision: a.revision}
	if !a.enabled {
		return v
	}
	v.Board, v.Batch, v.Opening = s.played.Name(), a.batch, a.header.Opening
	v.Recovering, v.Active = a.recovering, a.header.Area > 0
	v.Impacts, v.Paid, v.PaidStrikes = slices.Clone(a.impacts), a.paid, a.paidStrikes
	v.PaidTiles = slices.Clone(a.paidTiles)
	v.TrapCost = s.occupationCost()
	if epoch != s.version.Epoch || batch != a.batch {
		v.Checkpoint = a.checkpoint
	}
	// A controller may be joining while an event is already running.
	if terrain || v.Active || v.Recovering || len(v.Impacts) > 0 {
		s.readTerrainLocked(&v, epoch == s.version.Epoch && cursor == a.cursor)
	}
	return v
}

func (t tileState) terrain() uint32 {
	value := uint32(t.shields) << 4
	if t.owner != unownedCode {
		value |= settled
	}
	if t.lock != noLock {
		value |= blocked
	}
	return value
}

func (s *Storage) siteLocked(id uint32) uint32 {
	value := s.board.tiles[id].terrain()
	if _, infected := s.viruses.infected[id]; infected && !s.board.covered(id) {
		value |= blocked
	}
	if s.played.Capitals().Is(id) {
		value |= blocked
	}
	if s.mines.has(id) {
		value |= mined
	}
	if s.traps.has(id) {
		value |= trapped
	}
	return value
}

// A full read walks the compact tile array once. Subsequent reads visit
// dirty tiles and the small sets of hazards present now or on the last read.
// Keep this cursor separate from the persistence writer's dirty bits.
func (s *Storage) readTerrainLocked(v *clicks.OccupationView, current bool) {
	b := s.board
	if !current || b.changed == nil {
		b.changed = newDirtySet(len(b.tiles))
		v.Full = true
		v.Terrain = make([]uint32, len(b.tiles))
		for id, t := range b.tiles {
			v.Terrain[id] = t.terrain()
		}
		for _, capital := range s.played.Capitals().All() {
			v.Terrain[capital.Tile] |= blocked
		}
		for id := range s.viruses.infected {
			if !b.covered(id) {
				v.Terrain[id] |= blocked
			}
		}
		for id := range s.mines.laid {
			v.Terrain[id] |= mined
		}
		for id := range s.traps.laid {
			v.Terrain[id] |= trapped
		}
	} else {
		s.markHazardsLocked()
		b.changed.drain(func(id uint32) { v.Changed = append(v.Changed, id); v.Terrain = append(v.Terrain, s.siteLocked(id)) })
	}
	s.markHazardsLocked()
	s.occupation.cursor++
	v.Cursor = s.occupation.cursor
}

func (s *Storage) markHazardsLocked() {
	for id := range s.mines.laid {
		s.board.changed.mark(id)
	}
	for id := range s.traps.laid {
		s.board.changed.mark(id)
	}
	for id := range s.viruses.infected {
		s.board.changed.mark(id)
	}
}

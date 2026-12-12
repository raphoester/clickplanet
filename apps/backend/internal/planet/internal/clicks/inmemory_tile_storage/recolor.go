package inmemory_tile_storage

import (
	"context"
	"fmt"
	"maps"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// HeldFor also names the one destination that would change nothing, if any.
func (s *Storage) HeldFor(account cpsession.AccountID) (int, string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.stage.Map != clicks.World {
		return 0, "", false
	}
	id, ok := s.board.holders.idOf(account)
	if !ok {
		return 0, "", true
	}
	held := 0
	var all uint16
	for _, state := range s.board.tiles {
		if state.holder != id || state.owner == unownedCode {
			continue
		}
		if held == 0 {
			all = state.owner
		} else if state.owner != all {
			all = unownedCode
		}
		held++
	}
	return held, s.board.nameOf(all), true
}

// Recolor takes a single snapshot, like a board change. No take, shield, flush or stage swap
// can land between choosing the tiles, committing them and publishing the change.
func (s *Storage) Recolor(ctx context.Context, account cpsession.AccountID, flag string, commit clicks.CommitRecolor) (int, error) {
	s.staging.Lock()
	defer s.staging.Unlock()
	s.flushing.Lock()
	defer s.flushing.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()

	id, ok := s.board.holders.idOf(account)
	if !ok || s.stage.Map != clicks.World || !s.capitals.Stands(flag, s.out.has(flag)) {
		return 0, nil
	}
	to, err := s.board.intern(flag)
	if err != nil {
		return 0, fmt.Errorf("failed to move tiles to %q: %w", flag, err)
	}
	var moved []clicks.Recolored
	for tile := uint32(1); tile <= s.board.last(); tile++ {
		state := s.board.tiles[tile]
		if state.holder == id && state.owner != unownedCode && state.owner != to {
			moved = append(moved, clicks.Recolored{Tile: tile, Previous: s.board.nameOf(state.owner), Shields: int(state.shields)})
		}
	}
	if len(moved) == 0 {
		return 0, nil
	}
	// Save any outstanding placements before replacing their tiles.
	if err := s.flushLocked(ctx); err != nil {
		return 0, fmt.Errorf("before recoloring: %w", err)
	}
	changes := s.recoloredLocked(account, flag, to, moved)
	if err := commit(s.stage, moved, func(ctx context.Context) error { return s.save(ctx, s.stage, changes) }); err != nil {
		return 0, fmt.Errorf("could not commit recolor: %w", err)
	}
	updates := make([]clicks.TileUpdate, 0, len(moved))
	for _, tile := range moved {
		state := s.board.tiles[tile.Tile]
		state.owner = to
		s.putLocked(tile.Tile, state)
		updates = append(updates, clicks.TileUpdate{Tile: tile.Tile, Value: flag, Previous: tile.Previous, Shields: tile.Shields})
	}
	for _, province := range changes.provinces {
		s.provinces.lock(province.ID, to)
	}
	// The transaction already saved exactly these changes.
	s.drainLocked()
	s.version.Seq += uint64(len(updates))
	s.feed.publish(clicks.Change{Version: s.version, Updates: updates})
	return len(moved), nil
}

// Prepare the same changes putLocked will make, leaving live state alone until commit.
func (s *Storage) recoloredLocked(account cpsession.AccountID, flag string, to uint16, moved []clicks.Recolored) unsaved {
	var changes unsaved
	viruses := virusBook{live: maps.Clone(s.viruses.live), infected: maps.Clone(s.viruses.infected)}
	gained := map[clicks.ProvinceID]int{}
	leftLock := cpcolls.NewSet[clicks.ProvinceID]()
	for _, tile := range moved {
		id := tile.Tile
		changes.tiles = append(changes.tiles, Tile{ID: id, Owner: flag, Shields: tile.Shields, Holder: account})
		if s.mines.has(id) {
			changes.mines.Gone = append(changes.mines.Gone, id)
		}
		if s.traps.has(id) {
			changes.traps.Gone = append(changes.traps.Gone, id)
		}
		viruses.cure(id)
		province := s.provinces.of(id)
		if province == clicks.NoProvince {
			continue
		}
		gained[province]++
		locked := s.provinces.lockedTo(province)
		if locked == unownedCode || locked == s.board.tiles[id].owner {
			leftLock.Add(province)
		}
	}
	changes.viruses = viruses.drainUnsaved()
	for province, count := range gained {
		if leftLock.Contains(province) && count+s.provinces.heldBy(province, to) == len(s.provinces.tilesOf(province)) {
			changes.provinces = append(changes.provinces, Province{ID: province, Asset: s.provinces.asset(), FortifiedBy: flag})
		}
	}
	return changes
}

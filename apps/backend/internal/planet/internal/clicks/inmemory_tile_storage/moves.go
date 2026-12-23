package inmemory_tile_storage

import (
	"fmt"
	"slices"
	"time"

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
	for i, state := range s.board.tiles {
		if state.holder != id || state.owner == unownedCode || s.board.covered(uint32(i)) {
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

func (s *Storage) BeginPlay(account string) func() {
	began := s.clock.Now()
	s.mu.Lock()
	s.playing[account] = append(s.playing[account], began)
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		plays := s.playing[account]
		if i := slices.Index(plays, began); i >= 0 {
			plays = slices.Delete(plays, i, i+1)
		}
		if len(plays) == 0 {
			delete(s.playing, account)
			return
		}
		s.playing[account] = plays
	}
}

func (s *Storage) Movable(account cpsession.AccountID, flag string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.occupation.sides[account.String()].Supporting {
		return 0, false
	}
	return len(s.selectedLocked(account, flag)), s.stage.Map == clicks.World
}

// A play of the account begun before stale may have read its old flag: the move waits for it, and its tile moves too.
func (s *Storage) MoveHeld(account cpsession.AccountID, flag string, stale time.Time) ([]clicks.Recolored, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if slices.ContainsFunc(s.playing[account.String()], func(began time.Time) bool { return began.Before(stale) }) {
		return nil, clicks.ErrWorldBusy
	}
	moved := s.selectedLocked(account, flag)
	if len(moved) == 0 {
		return nil, nil
	}
	to, err := s.board.intern(flag)
	if err != nil {
		return nil, fmt.Errorf("failed to move tiles to %q: %w", flag, err)
	}
	whole := s.madeWholeLocked(repaintsOf(flag, to, moved))
	updates := make([]clicks.TileUpdate, len(moved))
	for i, tile := range moved {
		state := s.board.tiles[tile.Tile]
		state.owner = to
		s.putLocked(tile.Tile, state)
		updates[i] = clicks.TileUpdate{Tile: tile.Tile, Value: flag, Previous: tile.Previous, Shields: tile.Shields}
	}
	for _, province := range whole {
		s.provinces.lock(province.ID, to)
	}
	s.version.Seq += uint64(len(updates))
	s.feed.publish(clicks.Change{Version: s.version, Updates: updates})
	return moved, nil
}

func (s *Storage) selectedLocked(account cpsession.AccountID, flag string) []clicks.Recolored {
	id, ok := s.board.holders.idOf(account)
	if !ok || s.stage.Map != clicks.World || !s.capitals.Stands(flag, s.out.has(flag)) {
		return nil
	}
	to, _ := s.board.codeOf(flag)
	var moved []clicks.Recolored
	for tile := uint32(1); tile <= s.board.last(); tile++ {
		state := s.board.tiles[tile]
		if state.holder == id && state.owner != unownedCode && state.owner != to && !s.board.locked(tile) {
			moved = append(moved, clicks.Recolored{Tile: tile, Previous: s.board.nameOf(state.owner), Shields: int(state.shields)})
		}
	}
	return moved
}

// Read before the repaints: a province made whole changes its lock unless a flag that lost no tile holds it.
func (s *Storage) madeWholeLocked(repaints []repaint) []Province {
	type gain struct {
		province clicks.ProvinceID
		to       uint16
		flag     string
	}
	gained := map[gain]int{}
	leftLock := cpcolls.NewSet[gain]()
	for _, repaint := range repaints {
		province := s.provinces.of(repaint.tile)
		if province == clicks.NoProvince {
			continue
		}
		key := gain{province: province, to: repaint.to, flag: repaint.flag}
		gained[key]++
		locked := s.provinces.lockedTo(province)
		if locked == unownedCode || locked == s.board.tiles[repaint.tile].owner {
			leftLock.Add(key)
		}
	}
	var whole []Province
	for key, count := range gained {
		if leftLock.Contains(key) && count+s.provinces.heldBy(key.province, key.to) == len(s.provinces.tilesOf(key.province)) {
			whole = append(whole, Province{ID: key.province, Asset: s.provinces.asset(), FortifiedBy: key.flag})
		}
	}
	return whole
}

type repaint struct {
	tile uint32
	to   uint16
	flag string
}

func repaintsOf(flag string, to uint16, moved []clicks.Recolored) []repaint {
	repaints := make([]repaint, len(moved))
	for i, tile := range moved {
		repaints[i] = repaint{tile: tile.Tile, to: to, flag: flag}
	}
	return repaints
}

package inmemory_tile_storage

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// HeldBy counts the tiles the account's takes hold on the map in play.
func (s *Storage) HeldBy(account cpsession.AccountID) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.board.holders.idOf(account)
	if !ok {
		return 0
	}
	held := 0
	for tile := uint32(1); tile <= s.board.last(); tile++ {
		if state := s.board.tiles[tile]; state.holder == id && state.owner != unownedCode {
			held++
		}
	}
	return held
}

// Recolor gives at most most of the tiles the account holds on the map in play, and that wear another flag, to flag:
// the account still holds them, with their shields. A province the move makes whole is locked to flag, unless another
// flag than the ones its tiles left holds its lock.
func (s *Storage) Recolor(_ context.Context, account cpsession.AccountID, flag string, most int) ([]clicks.Recolored, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id, ok := s.board.holders.idOf(account)
	if !ok || most <= 0 {
		return nil, nil
	}
	to, err := s.board.intern(flag)
	if err != nil {
		return nil, fmt.Errorf("failed to move tiles to %q: %w", flag, err)
	}

	var (
		recolored []clicks.Recolored
		left      = map[clicks.ProvinceID]*cpcolls.Set[uint16]{}
	)
	for tile := uint32(1); tile <= s.board.last() && len(recolored) < most; tile++ {
		state := s.board.tiles[tile]
		if state.holder != id || state.owner == unownedCode || state.owner == to {
			continue
		}
		province := s.provinces.of(tile)
		if left[province] == nil {
			left[province] = cpcolls.NewSet[uint16]()
		}
		left[province].Add(state.owner)
		recolored = append(recolored, clicks.Recolored{
			Tile: tile, Previous: s.board.nameOf(state.owner), Shields: int(state.shields),
		})
		state.owner = to
		s.putLocked(tile, state)
	}
	for province, from := range left {
		s.relockLocked(province, to, from)
	}
	for _, moved := range recolored {
		s.publishLocked(clicks.Change{Update: &clicks.TileUpdate{
			Tile: moved.Tile, Value: flag, Previous: moved.Previous, Shields: moved.Shields,
		}})
	}

	return recolored, nil
}

func (s *Storage) relockLocked(province clicks.ProvinceID, to uint16, from *cpcolls.Set[uint16]) {
	members := s.provinces.tilesOf(province)
	if province == clicks.NoProvince || len(members) == 0 || s.provinces.heldBy(province, to) < len(members) {
		return
	}
	if locked := s.provinces.lockedTo(province); locked != unownedCode && !from.Contains(locked) {
		return
	}
	s.provinces.lock(province, to)
}

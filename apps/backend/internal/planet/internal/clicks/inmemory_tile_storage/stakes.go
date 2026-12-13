package inmemory_tile_storage

import (
	"fmt"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func (s *Storage) Stake(stake clicks.StakeID, account cpsession.AccountID, epicentre uint32, count int) ([]uint32, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stage.Map != clicks.World {
		return nil, clicks.ErrStakesOffMap
	}
	index, known := s.board.stakes.idOf(stake)
	free, err := clicks.NearestFirst(s.played, epicentre, s.freeHeldLocked(account, index, known))
	if err != nil {
		return nil, err //nolint:wrapcheck // the rule names it.
	}
	if len(free) < count {
		return nil, fmt.Errorf("%w: %d held, %d bet", clicks.ErrTooFewTiles, len(free), count)
	}
	chosen := free[:count]
	if count == 0 && !known {
		return chosen, nil
	}

	index = s.board.stakes.intern(stake)
	for _, tile := range free[count:] {
		if s.board.tiles[tile].stake == index {
			s.board.tiles[tile].stake = noStake
			s.board.markDirty(tile)
		}
	}
	kept := slices.DeleteFunc(s.board.stakes.tiles[index], func(tile uint32) bool {
		return s.board.tiles[tile].stake != index
	})
	for _, tile := range chosen {
		if s.board.tiles[tile].stake != index {
			s.board.tiles[tile].stake = index
			s.board.markDirty(tile)
			kept = append(kept, tile)
		}
	}
	s.board.stakes.tiles[index] = kept
	if len(chosen) > 0 {
		s.publishLocked(clicks.Change{Staking: &clicks.Staking{Stake: stake, Account: account, Tiles: slices.Clone(chosen)}})
	}

	return chosen, nil
}

func (s *Storage) freeHeldLocked(account cpsession.AccountID, index uint32, known bool) []uint32 {
	holder, ok := s.board.holders.idOf(account)
	if !ok {
		return nil
	}
	var free []uint32
	for tile := uint32(1); tile <= s.board.last(); tile++ {
		state := s.board.tiles[tile]
		if state.holder != holder || state.owner == unownedCode {
			continue
		}
		if state.stake == noStake || (known && state.stake == index) {
			free = append(free, tile)
		}
	}
	return free
}

func (s *Storage) Unstake(stake clicks.StakeID) ([]uint32, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stage.Map != clicks.World {
		return nil, clicks.ErrStakesOffMap
	}
	index, known := s.board.stakes.idOf(stake)
	if !known {
		return nil, nil
	}
	tiles := s.board.stakes.tilesOf(index)
	for _, tile := range tiles {
		s.board.tiles[tile].stake = noStake
		s.board.markDirty(tile)
	}
	s.board.stakes.drop(index)
	if len(tiles) > 0 {
		s.publishLocked(clicks.Change{Unstaking: &clicks.Unstaking{Stake: stake, Tiles: tiles}})
	}

	return tiles, nil
}

func (s *Storage) Settle(stake clicks.StakeID, country string, divide clicks.Divide) ([]clicks.Won, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stage.Map != clicks.World {
		return nil, clicks.ErrStakesOffMap
	}
	index, known := s.board.stakes.idOf(stake)
	if !known {
		return nil, nil
	}
	to, err := s.board.intern(country)
	if err != nil {
		return nil, err
	}

	var kept, losers []uint32
	for _, tile := range s.board.stakes.tilesOf(index) {
		if s.board.tiles[tile].owner == to {
			kept = append(kept, tile)
		} else {
			losers = append(losers, tile)
		}
	}
	awards, err := divide(s.played, losers)
	if err != nil {
		return nil, err
	}
	if err := checkAwards(losers, awards); err != nil {
		return nil, err
	}

	for _, tile := range kept {
		s.board.tiles[tile].stake = noStake
		s.board.markDirty(tile)
	}
	won := make([]clicks.Won, 0, len(awards))
	updates := make([]clicks.TileUpdate, 0, len(losers))
	for _, award := range awards {
		holder := s.board.holders.intern(award.Account)
		moved := make([]clicks.Recolored, 0, len(award.Tiles))
		for _, tile := range award.Tiles {
			before := s.board.tiles[tile]
			previous := s.board.nameOf(before.owner)
			s.putLocked(tile, tileState{owner: to, shields: before.shields, holder: holder})
			moved = append(moved, clicks.Recolored{Tile: tile, Previous: previous, Shields: int(before.shields)})
			updates = append(updates, clicks.TileUpdate{Tile: tile, Value: country, Previous: previous, Shields: int(before.shields)})
		}
		won = append(won, clicks.Won{Account: award.Account, Tiles: moved})
	}
	s.board.stakes.drop(index)
	s.settleLocked(updates)
	if len(updates) > 0 {
		s.version.Seq += uint64(len(updates))
		s.feed.publish(clicks.Change{Version: s.version, Updates: updates})
	}
	s.publishLocked(clicks.Change{Settlement: &clicks.Settlement{Stake: stake, Country: country, Kept: kept, Awards: awards}})

	return won, nil
}

func checkAwards(losers []uint32, awards []clicks.Award) error {
	left := cpcolls.NewSet(losers...)
	given := 0
	for _, award := range awards {
		for _, tile := range award.Tiles {
			if !left.Contains(tile) {
				return fmt.Errorf("%w: tile %d", clicks.ErrAwardsMismatch, tile)
			}
			left.Delete(tile)
			given++
		}
	}
	if given != len(losers) {
		return fmt.Errorf("%w: %d of %d given", clicks.ErrAwardsMismatch, given, len(losers))
	}
	return nil
}

func (s *Storage) HeldNearest(account cpsession.AccountID, epicentre uint32) ([]uint32, clicks.BoardID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.stage.Map != clicks.World {
		return nil, s.stage.Board, nil
	}
	nearest, err := clicks.NearestFirst(s.played, epicentre, s.freeHeldLocked(account, noStake, false))
	return nearest, s.stage.Board, err //nolint:wrapcheck // the rule names it.
}

func (s *Storage) ProvinceHoldings(province clicks.ProvinceID) ([]clicks.Holding, clicks.BoardID, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.provinces.known(province) {
		return nil, s.stage.Board, false
	}
	counts := map[holding]int{}
	for _, tile := range s.provinces.tilesOf(province) {
		state := s.board.tiles[tile]
		if state.owner != unownedCode && state.holder != noHolder {
			counts[holding{holder: state.holder, owner: state.owner}]++
		}
	}
	holdings := make([]clicks.Holding, 0, len(counts))
	for key, tiles := range counts {
		holdings = append(holdings, clicks.Holding{
			Account: s.board.holders.accountOf(key.holder), Flag: s.board.nameOf(key.owner), Tiles: tiles,
		})
	}
	return holdings, s.stage.Board, true
}

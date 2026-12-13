package inmemory_tile_storage

import (
	"context"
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

func (s *Storage) Settle(
	ctx context.Context, stake clicks.StakeID, country string, divide clicks.Divide, commit clicks.CommitSettle,
) ([]clicks.Won, error) {
	if !s.moving.TryLock() {
		return nil, clicks.ErrWorldBusy
	}
	defer s.moving.Unlock()

	if !s.mu.TryRLock() {
		return nil, clicks.ErrWorldBusy
	}
	on, epoch := s.stage, s.version.Epoch
	plan, known, err := s.settlingLocked(stake, country, divide)
	s.mu.RUnlock()
	if err != nil || !known {
		return nil, err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		unlock           func()
		to               uint16
		pending, changes unsaved
	)
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()

	err = commit(ctx, on, plan.won, func(ctx context.Context) error {
		if err := s.persistence.Save(ctx, on, plan.rows, nil, nil); err != nil {
			return fmt.Errorf("failed to prepare settled tiles: %w", err)
		}
		unlock = s.tryLockWorld(cancel)
		if unlock == nil {
			return clicks.ErrWorldBusy
		}
		if ctx.Err() != nil || s.version.Epoch != epoch || s.stage != on {
			return clicks.ErrWorldBusy
		}
		again, known, err := s.settlingLocked(stake, country, divide)
		if err != nil || !known || !plan.same(again) {
			return clicks.ErrWorldBusy
		}
		to, err = s.board.intern(country)
		if err != nil {
			return fmt.Errorf("failed to settle tiles to %q: %w", country, err)
		}
		planned := make(map[uint32]Tile, len(plan.rows))
		for _, row := range plan.rows {
			planned[row.ID] = row
		}
		pending = s.drainLocked()
		for i, tile := range pending.tiles {
			if row, ok := planned[tile.ID]; ok {
				pending.tiles[i] = row
			}
		}
		if err := s.save(ctx, on, pending); err != nil {
			return err
		}
		changes = s.recoloredLocked(country, to, plan.moved())
		return s.save(ctx, on, changes)
	})
	if err != nil {
		if unlock != nil {
			s.markDirtyLocked(pending)
		}
		return nil, fmt.Errorf("could not commit settlement: %w", err)
	}
	s.publishSettledLocked(stake, country, to, plan, changes.provinces)
	return plan.won, nil
}

type settling struct {
	index  uint32
	kept   []uint32
	awards []clicks.Award
	won    []clicks.Won
	rows   []Tile
}

func (p settling) moved() []clicks.Recolored {
	var moved []clicks.Recolored
	for _, won := range p.won {
		moved = append(moved, won.Tiles...)
	}
	return moved
}

func (p settling) same(other settling) bool {
	return slices.Equal(p.rows, other.rows) && slices.EqualFunc(p.won, other.won, func(a, b clicks.Won) bool {
		return a.Account == b.Account && slices.Equal(a.Tiles, b.Tiles)
	})
}

func (s *Storage) settlingLocked(stake clicks.StakeID, country string, divide clicks.Divide) (settling, bool, error) {
	if s.stage.Map != clicks.World {
		return settling{}, false, clicks.ErrStakesOffMap
	}
	index, known := s.board.stakes.idOf(stake)
	if !known {
		return settling{}, false, nil
	}
	to, named := s.board.codeOf(country)
	plan := settling{index: index}
	var losers []uint32
	for _, tile := range s.board.stakes.tilesOf(index) {
		state := s.board.tiles[tile]
		if !named || state.owner != to {
			losers = append(losers, tile)
			continue
		}
		plan.kept = append(plan.kept, tile)
		plan.rows = append(plan.rows, Tile{
			ID: tile, Owner: country, Shields: int(state.shields), Holder: s.board.holders.accountOf(state.holder),
		})
	}
	awards, err := divide(s.played, losers)
	if err != nil {
		return settling{}, false, err
	}
	if err := checkAwards(losers, awards); err != nil {
		return settling{}, false, err
	}
	plan.awards = awards
	for _, award := range awards {
		moved := make([]clicks.Recolored, 0, len(award.Tiles))
		for _, tile := range award.Tiles {
			state := s.board.tiles[tile]
			moved = append(moved, clicks.Recolored{Tile: tile, Previous: s.board.nameOf(state.owner), Shields: int(state.shields)})
			plan.rows = append(plan.rows, Tile{ID: tile, Owner: country, Shields: int(state.shields), Holder: award.Account})
		}
		plan.won = append(plan.won, clicks.Won{Account: award.Account, Tiles: moved})
	}
	return plan, true, nil
}

func (s *Storage) publishSettledLocked(stake clicks.StakeID, country string, to uint16, plan settling, provinces []Province) {
	for _, tile := range plan.kept {
		s.board.tiles[tile].stake = noStake
	}
	var updates []clicks.TileUpdate
	for _, won := range plan.won {
		holder := s.board.holders.intern(won.Account)
		for _, tile := range won.Tiles {
			s.putLocked(tile.Tile, tileState{owner: to, shields: s.board.tiles[tile.Tile].shields, holder: holder})
			updates = append(updates, clicks.TileUpdate{Tile: tile.Tile, Value: country, Previous: tile.Previous, Shields: tile.Shields})
		}
	}
	for _, province := range provinces {
		s.provinces.lock(province.ID, to)
	}
	clear(s.board.dirty)
	s.drainLocked()
	s.board.stakes.drop(plan.index)
	if len(updates) > 0 {
		s.version.Seq += uint64(len(updates))
		s.feed.publish(clicks.Change{Version: s.version, Updates: updates})
	}
	s.publishLocked(clicks.Change{Settlement: &clicks.Settlement{Stake: stake, Country: country, Kept: plan.kept, Awards: plan.awards}})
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

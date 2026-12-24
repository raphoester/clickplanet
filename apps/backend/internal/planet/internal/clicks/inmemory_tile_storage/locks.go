package inmemory_tile_storage

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// One lock has a single holder. Inspect one tile per open lock only when
// changing sides, never a player's entire territory.
func (s *Storage) hasStakeLocked(account string) bool {
	for _, tiles := range s.board.locks.tiles {
		if len(tiles) > 0 && s.board.holders.accountOf(s.board.tiles[tiles[0]].holder).String() == account {
			return true
		}
	}
	return false
}

func (s *Storage) Lock(lock clicks.LockID, holder cpsession.AccountID, board clicks.BoardName, tiles []uint32) error {
	return s.LockForCountry(lock, holder, board, tiles, "")
}

func (s *Storage) LockForCountry(lock clicks.LockID, holder cpsession.AccountID, board clicks.BoardName, tiles []uint32, country string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.worldOfLocked(board); err != nil {
		return err
	}
	asked := slices.Sorted(slices.Values(tiles))
	if index, known := s.board.locks.idOf(lock); known {
		if slices.Equal(s.board.locks.tilesOf(index), asked) {
			return nil
		}
		return fmt.Errorf("%w: lock %s", clicks.ErrLockHeld, lock)
	}
	// A temporary pledge can win the race with a lock after its caller
	// checked eligibility. Existing locks stay idempotent and releasable.
	if side := s.supportOfLocked(holder.String()); side.Supporting && cpflags.RulesFor(side.Flag).NoStakes {
		return clicks.ErrNotHeld
	}
	id, held := s.board.holders.idOf(holder)
	for _, tile := range asked {
		if tile == 0 || tile > s.board.last() {
			return fmt.Errorf("%w: %d (max %d)", clicks.ErrTileOutOfRange, tile, s.board.last())
		}
		state := s.board.tiles[tile]
		if !held || state.holder != id || state.owner == unownedCode || (country != "" && s.board.nameOf(state.owner) != country) {
			return fmt.Errorf("%w: tile %d", clicks.ErrNotHeld, tile)
		}
		if s.board.locked(tile) {
			return fmt.Errorf("%w: tile %d", clicks.ErrLockedAgain, tile)
		}
	}
	for _, tile := range asked {
		s.board.tiles[tile].lock = s.board.locks.mark(lock, tile)
		s.board.markDirty(tile)
	}
	s.publishLocked(clicks.Change{Locking: &clicks.Locking{Lock: lock, Tiles: asked}})
	return nil
}

func (s *Storage) worldOfLocked(board clicks.BoardName) error {
	if s.stage.Map != clicks.World {
		return clicks.ErrLocksOffMap
	}
	if played := s.played.Name(); played != board {
		return fmt.Errorf("%w: %s, not %s", clicks.ErrOtherBoard, board, played)
	}
	return nil
}

func (s *Storage) Unlock(lock clicks.LockID) ([]uint32, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stage.Map != clicks.World {
		return nil, clicks.ErrLocksOffMap
	}
	index, known := s.board.locks.idOf(lock)
	if !known {
		return nil, nil
	}
	tiles := s.board.locks.tilesOf(index)
	for _, tile := range tiles {
		s.board.tiles[tile].lock = noLock
		s.board.markDirty(tile)
	}
	s.board.locks.drop(index)
	if len(tiles) > 0 {
		s.publishLocked(clicks.Change{Unlocking: &clicks.Unlocking{Lock: lock, Tiles: tiles}})
	}
	return tiles, nil
}

func (s *Storage) Transfer(
	ctx context.Context, transfer clicks.TransferID, locks []clicks.LockID, board clicks.BoardName, items []clicks.Handover,
	commit clicks.CommitTransfer,
) ([]clicks.Given, error) {
	if !s.moving.TryLock() {
		return nil, clicks.ErrWorldBusy
	}
	defer s.moving.Unlock()

	if !s.mu.TryRLock() {
		return nil, clicks.ErrWorldBusy
	}
	on, epoch := s.stage, s.version.Epoch
	plan, err := s.transferringLocked(locks, board, items)
	s.mu.RUnlock()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		unlock           func()
		pending, changes unsaved
	)
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()

	err = commit(ctx, on, plan.given, func(ctx context.Context) error {
		if err := s.persistence.Save(ctx, on, plan.rows, nil, nil); err != nil {
			return fmt.Errorf("failed to prepare transferred tiles: %w", err)
		}
		unlock = s.tryLockWorld(cancel)
		if unlock == nil {
			return clicks.ErrWorldBusy
		}
		if ctx.Err() != nil || s.version.Epoch != epoch || s.stage != on {
			return clicks.ErrWorldBusy
		}
		again, err := s.transferringLocked(locks, board, items)
		if err != nil || !plan.same(again) {
			return clicks.ErrWorldBusy
		}
		repaints, err := s.repaintsLocked(plan.given)
		if err != nil {
			return err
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
		changes = s.recoloredLocked(repaints)
		return s.save(ctx, on, changes)
	})
	if err != nil {
		if unlock != nil {
			s.markDirtyLocked(pending)
		}
		return nil, fmt.Errorf("could not commit transfer: %w", err)
	}
	s.publishTransferredLocked(transfer, plan, changes.provinces)
	return plan.given, nil
}

// Leave room after cancellation for the one-second commit check and publication.
const (
	worldLockTimeout = 500 * time.Millisecond
	worldLockLimit   = 2 * time.Second
)

func (s *Storage) tryLockWorld(cancel context.CancelFunc) func() {
	if !s.staging.TryLock() {
		return nil
	}
	if !s.flushing.TryLock() {
		s.staging.Unlock()
		return nil
	}
	if !s.mu.TryLock() {
		s.flushing.Unlock()
		s.staging.Unlock()
		return nil
	}
	started := time.Now()
	timer := time.AfterFunc(worldLockTimeout, cancel)
	// COMMIT and even the check of its outcome can ignore cancellation: never unlock or flush stale memory then.
	stop := func() { os.Exit(1) }
	watchdog := time.AfterFunc(worldLockLimit, stop)
	return func() {
		if !watchdog.Stop() {
			stop()
		}
		timer.Stop()
		s.mu.Unlock()
		s.flushing.Unlock()
		s.staging.Unlock()
		if s.ObserveWorldLock != nil {
			s.ObserveWorldLock(time.Since(started).Seconds())
		}
	}
}

// The same changes putLocked will make, leaving live state alone until commit.
func (s *Storage) recoloredLocked(repaints []repaint) unsaved {
	var changes unsaved
	viruses := virusBook{live: maps.Clone(s.viruses.live), infected: maps.Clone(s.viruses.infected)}
	for _, repaint := range repaints {
		if s.mines.has(repaint.tile) {
			changes.mines.Gone = append(changes.mines.Gone, repaint.tile)
		}
		if s.traps.has(repaint.tile) {
			changes.traps.Gone = append(changes.traps.Gone, repaint.tile)
		}
		viruses.cure(repaint.tile)
	}
	changes.viruses = viruses.drainUnsaved()
	changes.provinces = s.madeWholeLocked(repaints)
	return changes
}

type transferring struct {
	indexes []uint32
	freed   []uint32
	given   []clicks.Given
	rows    []Tile
}

func (p transferring) same(other transferring) bool {
	return slices.Equal(p.rows, other.rows) && slices.EqualFunc(p.given, other.given, func(a, b clicks.Given) bool {
		return a.From == b.From && a.To == b.To && a.Country == b.Country && slices.Equal(a.Tiles, b.Tiles)
	})
}

func (s *Storage) transferringLocked(locks []clicks.LockID, board clicks.BoardName, items []clicks.Handover) (transferring, error) {
	if err := s.worldOfLocked(board); err != nil {
		return transferring{}, err
	}
	var plan transferring
	inLocks := cpcolls.NewSet[uint32]()
	for _, lock := range locks {
		index, known := s.board.locks.idOf(lock)
		if !known {
			continue
		}
		plan.indexes = append(plan.indexes, index)
		for _, tile := range s.board.locks.tilesOf(index) {
			inLocks.Add(tile)
			plan.freed = append(plan.freed, tile)
		}
	}
	handed := cpcolls.NewSet[uint32]()
	for _, item := range items {
		if !inLocks.Contains(item.Tile) {
			return transferring{}, fmt.Errorf("%w: tile %d", clicks.ErrNotInLocks, item.Tile)
		}
		if handed.Contains(item.Tile) {
			return transferring{}, fmt.Errorf("%w: tile %d", clicks.ErrTransferTwice, item.Tile)
		}
		handed.Add(item.Tile)
		state := s.board.tiles[item.Tile]
		from, previous := s.board.holders.accountOf(state.holder), s.board.nameOf(state.owner)
		plan.rows = append(plan.rows, Tile{ID: item.Tile, Owner: item.Country, Shields: int(state.shields), Holder: item.To})
		if from == item.To && previous == item.Country {
			continue
		}
		moved := clicks.Recolored{Tile: item.Tile, Previous: previous, Shields: int(state.shields)}
		plan.given = givenTo(plan.given, from, item, moved)
	}
	for _, tile := range plan.freed {
		if handed.Contains(tile) {
			continue
		}
		state := s.board.tiles[tile]
		plan.rows = append(plan.rows, Tile{
			ID: tile, Owner: s.board.nameOf(state.owner), Shields: int(state.shields), Holder: s.board.holders.accountOf(state.holder),
		})
	}
	return plan, nil
}

func givenTo(given []clicks.Given, from cpsession.AccountID, item clicks.Handover, moved clicks.Recolored) []clicks.Given {
	for i := range given {
		if given[i].From == from && given[i].To == item.To && given[i].Country == item.Country {
			given[i].Tiles = append(given[i].Tiles, moved)
			return given
		}
	}
	return append(given, clicks.Given{From: from, To: item.To, Country: item.Country, Tiles: []clicks.Recolored{moved}})
}

func (s *Storage) repaintsLocked(given []clicks.Given) ([]repaint, error) {
	var repaints []repaint
	for _, gift := range given {
		to, err := s.board.intern(gift.Country)
		if err != nil {
			return nil, fmt.Errorf("failed to transfer tiles to %q: %w", gift.Country, err)
		}
		recolored := slices.DeleteFunc(slices.Clone(gift.Tiles), func(tile clicks.Recolored) bool { return tile.Previous == gift.Country })
		repaints = append(repaints, repaintsOf(gift.Country, to, recolored)...)
	}
	return repaints, nil
}

func (s *Storage) publishTransferredLocked(transfer clicks.TransferID, plan transferring, provinces []Province) {
	for _, tile := range plan.freed {
		s.board.tiles[tile].lock = noLock
	}
	var updates []clicks.TileUpdate
	for _, gift := range plan.given {
		to, _ := s.board.codeOf(gift.Country)
		holder := s.board.holders.intern(gift.To)
		for _, tile := range gift.Tiles {
			s.putLocked(tile.Tile, tileState{owner: to, shields: s.board.tiles[tile.Tile].shields, holder: holder})
			updates = append(updates, clicks.TileUpdate{Tile: tile.Tile, Value: gift.Country, Previous: tile.Previous, Shields: tile.Shields})
		}
	}
	for _, province := range provinces {
		to, _ := s.board.codeOf(province.FortifiedBy)
		s.provinces.lock(province.ID, to)
	}
	clear(s.board.dirty)
	s.drainLocked()
	for _, index := range plan.indexes {
		s.board.locks.drop(index)
	}
	if len(updates) > 0 {
		s.version.Seq += uint64(len(updates))
		s.feed.publish(clicks.Change{Version: s.version, Updates: updates})
	}
	s.publishLocked(clicks.Change{Transferred: &clicks.Transferred{Transfer: transfer, Freed: slices.Sorted(slices.Values(plan.freed))}})
}

func (s *Storage) HeldNearest(account cpsession.AccountID, country string, near uint32) ([]uint32, clicks.BoardID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.stage.Map != clicks.World {
		return nil, s.stage.Board, nil
	}
	nearest, err := clicks.NearestFirst(s.played, near, s.freeHeldLocked(account, country))
	return nearest, s.stage.Board, err //nolint:wrapcheck // the rule names it.
}

func (s *Storage) freeHeldLocked(account cpsession.AccountID, country string) []uint32 {
	holder, ok := s.board.holders.idOf(account)
	if !ok {
		return nil
	}
	var free []uint32
	for tile := uint32(1); tile <= s.board.last(); tile++ {
		state := s.board.tiles[tile]
		if state.holder == holder && state.owner != unownedCode && !s.board.locked(tile) && (country == "" || s.board.nameOf(state.owner) == country) {
			free = append(free, tile)
		}
	}
	return free
}

func (s *Storage) ProvinceHoldings(province clicks.ProvinceID) ([]clicks.Holding, clicks.BoardID, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.provinces.known(province) {
		return nil, s.stage.Board, false
	}
	return s.holdingsLocked(s.provinces.tilesOf(province)), s.stage.Board, true
}

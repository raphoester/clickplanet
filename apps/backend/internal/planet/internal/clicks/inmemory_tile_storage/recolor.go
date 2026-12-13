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

// Leave room after cancellation for the one-second commit check and publication.
const (
	recolorTimeout = 500 * time.Millisecond
	recolorLimit   = 2 * time.Second
)

// BeginPlay spans the allegiance read through the last ledger write, including
// a spread or enclosure. Recording takes During itself, so no lock spans play.
// A play arriving during a commit starts after the new flag is visible.
func (s *Storage) BeginPlay(account string) func() {
	s.mu.Lock()
	s.playing[account]++
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		s.playing[account]--
		if s.playing[account] == 0 {
			delete(s.playing, account)
		}
		s.mu.Unlock()
	}
}

func (s *Storage) Recolor(ctx context.Context, account cpsession.AccountID, flag string, until time.Time, commit clicks.CommitRecolor) (int, error) {
	if !s.moving.TryLock() {
		return 0, clicks.ErrWorldBusy
	}
	defer s.moving.Unlock()

	player := account.String()
	if !s.mu.TryRLock() {
		return 0, clicks.ErrWorldBusy
	}
	if s.playing[player] != 0 {
		s.mu.RUnlock()
		return 0, clicks.ErrWorldBusy
	}
	on, epoch := s.stage, s.version.Epoch
	moved := s.selectedLocked(account, flag)
	s.mu.RUnlock()
	if len(moved) == 0 {
		return 0, nil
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

	err := commit(ctx, on, moved, func(ctx context.Context) error {
		// Ordinary play continues while these rows are still uncommitted.
		rows := make([]Tile, len(moved))
		for i, tile := range moved {
			rows[i] = Tile{ID: tile.Tile, Owner: flag, Shields: tile.Shields, Holder: account}
		}
		if err := s.persistence.Save(ctx, on, rows, nil, nil); err != nil {
			return fmt.Errorf("failed to prepare moved tiles: %w", err)
		}
		unlock = s.tryLockWorld(cancel)
		if unlock == nil {
			return clicks.ErrWorldBusy
		}
		if s.playing[player] != 0 || ctx.Err() != nil || !s.clock.Now().Before(until) || s.version.Epoch != epoch ||
			!slices.Equal(moved, s.selectedLocked(account, flag)) {
			return clicks.ErrWorldBusy
		}
		var err error
		to, err = s.board.intern(flag)
		if err != nil {
			return fmt.Errorf("failed to move tiles to %q: %w", flag, err)
		}
		// Confirm pending placements in the same transaction. Their tile rows
		// must not overwrite the new flag. Rollback restores all dirty bits.
		pending = s.drainLocked()
		for i, tile := range pending.tiles {
			if tile.Holder == account && tile.Owner != "" {
				pending.tiles[i].Owner = flag
			}
		}
		if err := s.save(ctx, on, pending); err != nil {
			return err
		}
		changes = s.recoloredLocked(repaintsOf(flag, to, moved))
		return s.save(ctx, on, changes)
	})
	if err != nil {
		if unlock != nil {
			s.markDirtyLocked(pending)
		}
		return 0, fmt.Errorf("could not commit recolor: %w", err)
	}
	s.publishRecolorLocked(flag, to, moved, changes.provinces)
	return len(moved), nil
}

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
	timer := time.AfterFunc(recolorTimeout, cancel)
	// COMMIT and even the check of its outcome can ignore cancellation. As for
	// an unknown commit, never unlock or flush stale memory in that case.
	stop := func() { os.Exit(1) }
	watchdog := time.AfterFunc(recolorLimit, stop)
	return func() {
		if !watchdog.Stop() {
			// The callback already won. Don't return success ahead of its exit.
			stop()
		}
		timer.Stop()
		s.mu.Unlock()
		s.flushing.Unlock()
		s.staging.Unlock()
		if s.ObserveRecolorLock != nil {
			s.ObserveRecolorLock(time.Since(started).Seconds())
		}
	}
}

// Comparing this selection twice permits unrelated play. A change to a moved
// tile's shields, owner or holder, or a new tile to move, invalidates the batch.
func (s *Storage) selectedLocked(account cpsession.AccountID, flag string) []clicks.Recolored {
	id, ok := s.board.holders.idOf(account)
	if !ok || s.stage.Map != clicks.World || !s.capitals.Stands(flag, s.out.has(flag)) {
		return nil
	}
	to, _ := s.board.codeOf(flag)
	var moved []clicks.Recolored
	for tile := uint32(1); tile <= s.board.last(); tile++ {
		state := s.board.tiles[tile]
		if state.holder == id && state.owner != unownedCode && state.owner != to && state.lock == noLock {
			moved = append(moved, clicks.Recolored{Tile: tile, Previous: s.board.nameOf(state.owner), Shields: int(state.shields)})
		}
	}
	return moved
}

func (s *Storage) publishRecolorLocked(flag string, to uint16, moved []clicks.Recolored, provinces []Province) {
	updates := make([]clicks.TileUpdate, 0, len(moved))
	for _, tile := range moved {
		state := s.board.tiles[tile.Tile]
		state.owner = to
		s.putLocked(tile.Tile, state)
		updates = append(updates, clicks.TileUpdate{Tile: tile.Tile, Value: flag, Previous: tile.Previous, Shields: tile.Shields})
	}
	for _, province := range provinces {
		s.provinces.lock(province.ID, to)
	}
	// These rows are durable. Avoid rebuilding the whole batch to discard it.
	clear(s.board.dirty)
	s.drainLocked()
	s.version.Seq += uint64(len(updates))
	s.feed.publish(clicks.Change{Version: s.version, Updates: updates})
}

// Prepare the same changes putLocked will make, leaving live state alone until commit.
func (s *Storage) recoloredLocked(repaints []repaint) unsaved {
	type gain struct {
		province clicks.ProvinceID
		to       uint16
		flag     string
	}
	var changes unsaved
	viruses := virusBook{live: maps.Clone(s.viruses.live), infected: maps.Clone(s.viruses.infected)}
	gained := map[gain]int{}
	leftLock := cpcolls.NewSet[gain]()
	for _, repaint := range repaints {
		id := repaint.tile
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
		key := gain{province: province, to: repaint.to, flag: repaint.flag}
		gained[key]++
		locked := s.provinces.lockedTo(province)
		if locked == unownedCode || locked == s.board.tiles[id].owner {
			leftLock.Add(key)
		}
	}
	changes.viruses = viruses.drainUnsaved()
	for key, count := range gained {
		if leftLock.Contains(key) && count+s.provinces.heldBy(key.province, key.to) == len(s.provinces.tilesOf(key.province)) {
			changes.provinces = append(changes.provinces, Province{ID: key.province, Asset: s.provinces.asset(), FortifiedBy: key.flag})
		}
	}
	return changes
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

package inmemory_tile_storage

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// New is a tile map that plays the ground of its stage's board, and makes it the one played: before Load, the world on
// no board, which a test's one ground answers for, and production's grounds do not (an empty map until Load).
func New(
	grounds clicks.Grounds,
	played *clicks.Played,
	capitals clicks.CapitalPlay,
	config Config,
	persistence Persistence,
	transactioner cpatomic.Transactioner,
	placements Placements,
	clock cptime.Clock,
	logger *slog.Logger,
) *Storage {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	config = config.withDefaults()

	storage := &Storage{
		clock:         clock,
		config:        config,
		logger:        logger,
		persistence:   persistence,
		grounds:       grounds,
		played:        played,
		capitals:      capitals,
		transactioner: transactioner,
		placements:    placements,
		playing:       make(map[string][]time.Time),
		stage:         clicks.Stage{Map: clicks.World},
		fuse:          make(chan struct{}, 1),
		knocked:       make(chan struct{}, 1),
		version:       clicks.MapVersion{Epoch: uint32(clock.Now().Unix())}, //nolint:gosec // seconds fit a uint32 until 2106.
		feed:          newFeed(config.SubscriberBuffer, logger),
	}
	ground, err := grounds.GroundOf(storage.stage.Board)
	if err != nil {
		ground = nil
	}
	storage.groundLocked(ground)
	return storage
}

type Storage struct {
	// ObserveWorldLock receives a transfer's exclusive hold time in seconds, after release.
	ObserveWorldLock func(float64)
	// Set at boot. World events stop advancing with play during a global freeze.
	OccupationFrozen func() clicks.Freeze
	// The proposed cost is checked before consuming any defences.
	TrapCost       func() int
	OccupationTrap func(trap clicks.TrapSnapshot, cost int)
	// Record a change under the map lock, in the same order as the writes.
	// Only append to the local fact log here.
	SupportChanged  func(account, flag, previous string)
	SupportRestored func()
	// Saves the players' direct strikes in the checkpoint transaction.
	RecordOccupationStrikes func(context.Context, clicks.OccupationStrikes) error
	// Tells, in the same transaction, who played the occupation on a new UTC day, on either side.
	RecordOccupationDays func(context.Context, []clicks.DayPlayed) error

	clock         cptime.Clock
	config        Config
	logger        *slog.Logger
	persistence   Persistence
	grounds       clicks.Grounds
	capitals      clicks.CapitalPlay
	transactioner cpatomic.Transactioner
	placements    Placements

	// Under mu: the shields placed since the last flush, confirmed by the flush that saves their tiles.
	placed []clicks.PlacementID

	// Under mu: outside the occupation, so a wipe or an arena never drops a day not told yet.
	occupationDays clicks.OccupationDays

	// Only one speculative repaint may be writing tile rows. Ordinary play never takes it.
	moving sync.Mutex

	// Held across every epoch change and read-held by a write and its record (During).
	// Taken before flushing and mu.
	staging sync.RWMutex

	// Held through a flush, from what it takes to what it saves, so a wipe never meets a save of the map before it.
	flushing sync.Mutex

	// The ground of the stage's board, swapped with the stage: what every rule reads the board in play by.
	played *clicks.Played

	// Guards the stage in play, the board, the landmasses, the provinces and the version, which change together, and the
	// feed's order. The stage changes under staging too.
	mu         sync.RWMutex
	playing    map[string][]time.Time
	stage      clicks.Stage
	board      *board
	landmasses *landmasses
	provinces  *provinces
	out        *outFlags
	seats      []clicks.Capital
	viruses    *virusBook
	mines      *mineBook
	traps      *trapBook
	recount    recount
	occupation occupation
	version    clicks.MapVersion

	feed *feed

	// A value once a take set a mine off, until the explosion runs.
	fuse chan struct{}
	// A value once a take knocked a flag out, until the arena's umpire reads it.
	knocked chan struct{}
}

var _ clicks.TileStorage = (*Storage)(nil)

// Stage is the map that plays, on its board.
func (s *Storage) Stage() clicks.Stage {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.stage
}

// During keeps the stage and epoch stable across a write and its record. It permits ordinary tile changes.
// The caller must hold no storage locks and must not nest calls to During.
func (s *Storage) During(write func(on clicks.Stage)) {
	s.staging.RLock()
	defer s.staging.RUnlock()

	write(s.stage)
}

func (s *Storage) tileLocked(id uint32) (clicks.Tile, error) {
	if id > s.board.last() {
		return clicks.Tile{}, fmt.Errorf("%w: %d (max %d)", clicks.ErrTileOutOfRange, id, s.board.last())
	}

	tile := s.board.tile(id).Restore()
	if s.board.covered(id) {
		tile = tile.Covered()
	}
	return tile, nil
}

func (s *Storage) writeLocked(tile clicks.Tile, clicked bool) (clicks.TileUpdate, bool, error) {
	written := tile.TakeSnapshot()
	if written.ID > s.board.last() {
		return clicks.TileUpdate{}, false, fmt.Errorf("%w: %d (max %d)", clicks.ErrTileOutOfRange, written.ID, s.board.last())
	}

	owner, err := s.board.intern(written.Owner)
	if err != nil {
		return clicks.TileUpdate{}, false, err
	}
	shields := uint8(written.Shields) //nolint:gosec // a claim only takes shields away.
	state := tileState{
		owner: owner, shields: shields, holder: s.board.holders.intern(written.Holder), lock: s.board.tiles[written.ID].lock,
	}
	before := s.board.tiles[written.ID]
	if state == before || s.board.locked(written.ID) {
		return clicks.TileUpdate{}, false, nil
	}
	s.putLocked(written.ID, state)

	update := clicks.TileUpdate{
		Tile: written.ID, Value: written.Owner, Previous: s.board.nameOf(before.owner), Clicked: clicked && owner != before.owner,
		Shields: written.Shields,
	}
	if update.Clicked {
		update.By = written.Holder
	}

	return update, true, nil
}

// An operator's write or a blast: the shields go home and no player's take holds the tile.
func (s *Storage) moveLocked(tile uint32, to uint16) {
	s.putLocked(tile, tileState{owner: to})
}

func (s *Storage) putLocked(tile uint32, state tileState) {
	from := s.board.put(tile, state)
	if from != state.owner {
		s.viruses.cure(tile)
		s.mines.take(tile)
		s.traps.take(tile)
		s.landmasses.moved(tile, from, state.owner)
		s.provinces.moved(tile, from, state.owner)
		s.recount.moved(s.landmasses.of(tile), s.provinces.of(tile), from, state.owner)
	}
}

// Under s.mu: every stream then gets the changes in the order of their versions.
func (s *Storage) publishLocked(change clicks.Change) {
	s.version.Seq++
	change.Version = s.version
	s.feed.publish(change)
}

func (s *Storage) Clear(_ context.Context, blast clicks.Blast) (clicks.Blast, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	hits, err := s.hitsLocked(blast)
	if err != nil {
		return clicks.Blast{}, err
	}

	cleared := make([]uint32, 0, len(hits))
	owners := make([]string, 0, len(hits))
	var struck []uint32
	var left []int
	var struckOwners []string
	var impacts []uint32

	for _, hit := range hits {
		tile := hit.Tile
		if c, covered := s.board.occupied[tile]; covered {
			if c.Open {
				for range max(1, hit.Struck) {
					impacts = append(impacts, tile)
				}
			}
			continue
		}
		if s.board.locked(tile) {
			continue
		}
		s.mines.take(tile)
		s.traps.take(tile)
		if hit.Struck > 0 {
			struck = append(struck, tile)
			struckOwners = append(struckOwners, s.board.ownerOf(tile))
			kept := 0
			for range hit.Struck {
				kept = s.board.strike(tile)
			}
			left = append(left, kept)
			continue
		}
		if owner := s.board.ownerOf(tile); owner != "" {
			owners = append(owners, owner)
			s.moveLocked(tile, unownedCode)
			cleared = append(cleared, tile)
		}
	}

	s.bonusHitsLocked(impacts)
	blast.Cleared = cleared
	blast.Owners = owners
	blast.Struck = struck
	blast.Left = left
	blast.StruckOwners = struckOwners
	if blast.Wave != nil {
		flood := *blast.Wave
		flood.Coast, flood.Hits = nil, hits
		blast.Wave = &flood
	}
	s.publishLocked(clicks.Change{Blast: &blast})

	return blast, nil
}

// A bomb strikes one shield of a shielded tile; a wave's water reads the shields as it goes.
func (s *Storage) hitsLocked(blast clicks.Blast) ([]clicks.WaveHit, error) {
	if blast.Wave == nil {
		hits := make([]clicks.WaveHit, len(blast.Cleared))
		for i, tile := range blast.Cleared {
			if tile > s.board.last() {
				return nil, fmt.Errorf("tile %d out of range (max %d)", tile, s.board.last())
			}
			hits[i] = clicks.WaveHit{Tile: tile, Struck: min(s.board.shieldsOn(tile), 1)}
		}
		return hits, nil
	}

	for _, landfall := range blast.Wave.Coast {
		if landfall.Tile > s.board.last() {
			return nil, fmt.Errorf("tile %d out of range (max %d)", landfall.Tile, s.board.last())
		}
	}
	return blast.Wave.Flood(s.played, func(id uint32) int {
		if c, ok := s.board.occupied[id]; ok {
			if !c.Open {
				return blast.Wave.Depth
			}
			return c.HP
		}
		return s.board.shieldsOn(id)
	}), nil
}

func (s *Storage) Share(country string) float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return float64(s.board.heldBy(country)) / float64(s.board.last())
}

func (s *Storage) Held(country string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return int(s.board.heldBy(country))
}

func (s *Storage) Owner(tile uint32) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if tile > s.board.last() {
		return "", false
	}

	return s.board.ownerOf(tile), true
}

func (s *Storage) Subscribe(ctx context.Context) (<-chan clicks.Change, clicks.MapVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.feed.subscribe(ctx), s.version, nil
}

func (s *Storage) Shields(tile uint32) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if tile > s.board.last() {
		return 0
	}

	return s.board.shieldsOn(tile)
}

func (s *Storage) Shield(_ context.Context, tile uint32, country string, most int, placement clicks.PlacementID) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if tile > s.board.last() {
		return 0, fmt.Errorf("%w: %d", clicks.ErrTileOutOfRange, tile)
	}
	if s.capitalLocked(tile) {
		return 0, fmt.Errorf("tile %d: %w", tile, clicks.ErrCapital)
	}
	if s.board.locked(tile) {
		return 0, fmt.Errorf("tile %d: %w", tile, clicks.ErrLocked)
	}
	if err := clicks.ShieldError(s.board.ownerOf(tile), country, s.board.shieldsOn(tile), min(most, math.MaxUint8)); err != nil {
		return 0, fmt.Errorf("tile %d: %w", tile, err)
	}
	now := s.board.raise(tile)
	s.placed = append(s.placed, placement)
	s.publishLocked(clicks.Change{Update: &clicks.TileUpdate{Tile: tile, Value: country, Previous: country, Shields: now}})

	return now, nil
}

func (s *Storage) StateBatchDense(start uint32, end uint32) (clicks.DenseBatch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	end = min(end, s.board.last())
	if start > end {
		return clicks.DenseBatch{}, fmt.Errorf("invalid tile range %d..%d", start, end)
	}

	batch := s.board.batch(start, end)
	batch.Version = s.version
	batch.Board = s.stage.Board
	batch.KnockedOut = s.out.flags()
	batch.Seats = slices.Clone(s.seats)
	batch.Infected = s.viruses.infectedIn(start, end, s.board.covered)
	batch.Occupation = s.occupationSnapshotLocked(start, end)

	return batch, nil
}

// HoldsAny says whether the country holds one of the tiles.
func (s *Storage) HoldsAny(country string, tiles []uint32) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	code, ok := s.board.codeOf(country)
	if !ok {
		return false
	}
	for _, tile := range tiles {
		if tile <= s.board.last() && s.board.tiles[tile].owner == code && !s.board.covered(tile) {
			return true
		}
	}

	return false
}

// A capital whose shields the rules fix keeps the shields it has: no placement and no fortify adds one, whoever holds
// it.
func (s *Storage) capitalLocked(tile uint32) bool {
	return s.capitals.Fixes(tile)
}

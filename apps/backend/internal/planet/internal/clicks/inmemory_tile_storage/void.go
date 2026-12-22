package inmemory_tile_storage

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/world"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// One instance per world epoch. Its clock and the entire visible overlay
// live under Storage.mu, including the debit of the last hit on a tile.
type invasion struct {
	front    *world.Front
	revision string
	routes   []organism.Filament
	paid     int
	strikes  clicks.VoidStrikes
	sampling int
	dirty    bool
	disarmed []uint32
}

func (s *Storage) initVoidLocked(ground *clicks.Ground) {
	s.invasion = invasion{revision: uuid.NewString()}
	if ground == nil || s.stage.Map != clicks.World || s.stage.Board <= 0 || s.version.Epoch == 0 {
		return
	}
	b := world.Board{
		Stage: s.stage, Epoch: s.version.Epoch, Ground: ground, Read: s.board.tile,
		Protected: func(id uint32) bool {
			_, infected := s.viruses.infected[id]
			// A seed on the Void lives on the tissue, not the land.
			return s.played.Capitals().Is(id) || (infected && !s.board.covered(id))
		},
		Armed:  func(id uint32) bool { return s.mines.has(id) || s.traps.has(id) },
		Defend: s.defendVoidLocked,
	}
	// All preconditions of world.New are checked above.
	f, err := world.New(b, organism.OutbreakRules())
	if err != nil {
		panic(err)
	}
	s.invasion.front = f
}

func (s *Storage) loadVoidLocked(ctx context.Context) error {
	f := s.invasion.front
	if f == nil {
		return nil
	}
	data, err := s.persistence.LoadVoid(ctx, s.stage.Map)
	if err != nil {
		return fmt.Errorf("load world Void: %w", err)
	}
	if len(data) == 0 {
		return nil
	}
	kept, err := world.Decode(data)
	if err != nil {
		return fmt.Errorf("decode world Void: %w", err)
	}
	if err = f.Restore(kept, s.version); err != nil {
		return fmt.Errorf("resume world Void: %w", err)
	}
	if f.Active() {
		d := f.Changes(nil, nil, 0)
		s.applyVoidLocked(d)
	}
	return nil
}

func (s *Storage) drainVoidLocked() *world.State {
	a := &s.invasion
	if !a.dirty || a.front == nil {
		return nil
	}
	a.dirty, a.sampling = false, 0
	data := a.front.Save()
	data.Pending += a.paid
	return &data
}

func (s *Storage) pulseVoid(ctx context.Context) {
	ticker := time.NewTicker(organism.Period)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.PulseVoid()
		}
	}
}

func (s *Storage) PulseVoid() {
	if s.VoidFrozen != nil && s.VoidFrozen() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &s.invasion
	if a.front == nil {
		return
	}
	was := a.front.Active()
	before := a.front.Header()
	opening := was && (before.Remaining > 0 || before.Counter > 0)
	paid := a.paid
	a.front.Beat(paid)
	a.paid = 0
	if !was || a.front.Header().Paused {
		// Learn the reference rate before launch, including across deploys.
		// Save at most once per minute of activity, never on an idle board.
		if paid > 0 || a.sampling > 0 {
			a.sampling++
			if a.sampling >= int(time.Minute/organism.Period) {
				a.dirty = true
			}
		}
		return
	}
	if !a.front.Active() {
		a.revision = uuid.NewString()
	}
	s.publishVoidLocked(0, opening || !a.front.Active())
}

func (s *Storage) Covered(id uint32) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.board.covered(id)
}

func (s *Storage) PaidWorldClick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.invasion.front != nil {
		s.invasion.paid++
	}
}

func (s *Storage) StrikeVoid(want world.Target, by cpsession.AccountID, debit func() bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.invasion.front
	if f == nil || !f.Strike(want, debit).Hit {
		return false
	}
	if s.RecordVoidStrikes != nil {
		s.invasion.strikes.Add(by)
	}
	if !f.Active() {
		s.invasion.revision = uuid.NewString()
	}
	s.publishVoidLocked(want.Tile, true)
	return true
}

func (s *Storage) WorldVoid(preview *world.Placement) (world.Status, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := &s.invasion
	if a.front == nil {
		if preview != nil {
			return world.Status{}, world.ErrBoard
		}
		return world.Status{Phase: "arena", Revision: a.revision}, nil
	}
	if preview != nil {
		status, err := a.front.Preview(*preview)
		if err != nil {
			return world.Status{}, fmt.Errorf("preview eruption: %w", err)
		}
		status.Revision = a.revision
		return status, nil
	}
	status := a.front.Status()
	status.Revision = a.revision
	return status, nil
}

// An order has a distinct revision from a map write. A beat cannot
// invalidate the operator's next order. Another order or an extinction can.
func (s *Storage) ControlWorldVoid(ctx context.Context, order world.Order) (world.Status, error) {
	if (order.Action == "start" || order.Action == "resume") && s.VoidFrozen != nil && s.VoidFrozen() {
		return world.Status{}, clicks.ErrFrozen
	}
	s.staging.RLock()
	defer s.staging.RUnlock()
	s.mu.Lock()
	status, err := s.orderVoidLocked(order)
	s.mu.Unlock()
	if err != nil {
		return world.Status{}, err
	}
	// A confirmed stop must not reappear after a restart. No database call
	// holds the tiles lock. The ordinary dirty retry also covers a failed save.
	if err = s.Flush(ctx); err != nil {
		return world.Status{}, fmt.Errorf("flush world order: %w", err)
	}
	return status, nil
}

func (s *Storage) orderVoidLocked(order world.Order) (world.Status, error) {
	a := &s.invasion
	if a.front == nil {
		return world.Status{}, world.ErrBoard
	}
	if order.Revision != a.revision || order.Board != s.played.Name() {
		return world.Status{}, world.ErrStale
	}
	at := s.version
	at.Seq++
	if err := a.front.Control(at, order); err != nil {
		return world.Status{}, fmt.Errorf("control eruption: %w", err)
	}
	a.revision = uuid.NewString()
	s.publishVoidLocked(0, true)
	status := a.front.Status()
	status.Revision = a.revision
	return status, nil
}

// Keep the real owner, holder and lock book intact. Only the visible
// territory totals move. Both score reads and streamed tallies use them.
func (s *Storage) countVoidLocked(id uint32, hidden bool) {
	if !hidden {
		// A virus attached to tissue dies with it. It must never spread
		// from the exposed flag, even after an operator ends the event.
		s.viruses.cure(id)
	}
	code := s.board.tiles[id].owner
	if code == unownedCode {
		return
	}
	from, to := code, unownedCode
	if hidden {
		s.board.held[code]--
	} else {
		s.board.held[code]++
		from, to = to, from
	}
	s.landmasses.moved(id, from, to)
	s.provinces.moved(id, from, to)
	s.recount.moved(s.landmasses.of(id), s.provinces.of(id), from, to)
	// Releasing the last occupied tile can make a province whole. It
	// settles like an operator write and never awards a fortification.
	if !hidden {
		s.settleProvinceLocked(s.provinces.of(id))
	}
}

func (s *Storage) applyVoidLocked(d clicks.VoidChange) {
	b := s.board
	if d.Area == 0 {
		for id := range b.occupied {
			s.countVoidLocked(id, false)
		}
		b.occupied = nil
		s.invasion.routes = nil
		return
	}
	if b.occupied == nil {
		b.occupied = make(map[uint32]organism.Tissue, d.Area)
	}
	for _, id := range d.Freed {
		delete(b.occupied, id)
		s.countVoidLocked(id, false)
	}
	for _, c := range d.Cells {
		if !b.covered(c.ID) {
			s.countVoidLocked(c.ID, true)
		}
		b.occupied[c.ID] = c
	}
	if d.RoutesChanged {
		s.invasion.routes = d.Filaments
	}
}

func (s *Storage) publishVoidLocked(hit uint32, announce bool, more ...uint32) {
	a := &s.invasion
	d := a.front.Changes(s.board.occupied, a.routes, hit, more...)
	d.Disarmed, a.disarmed = a.disarmed, nil
	a.dirty = true
	// A quiet beat can still advance private reserves and timers. Keep its
	// checkpoint but do not invalidate every browser's map for an empty patch.
	if !announce && len(d.Cells) == 0 && len(d.Freed) == 0 && !d.RoutesChanged && len(d.Disarmed) == 0 {
		return
	}
	s.applyVoidLocked(d)
	s.publishLocked(clicks.Change{Void: &d})
}

// Ownership reads are batched. Bound the total work to one board scan,
// and transmit the global list of sea links just once in the first range.
func (s *Storage) voidSnapshotLocked(start, end uint32) *clicks.VoidChange {
	if len(s.board.occupied) == 0 {
		return nil
	}
	d := s.invasion.front.Header()
	if int(end-start) < d.Area {
		for id := start; id <= end; id++ {
			if c, ok := s.board.occupied[id]; ok {
				d.Cells = append(d.Cells, c)
			}
		}
	} else {
		for id, c := range s.board.occupied {
			if id >= start && id <= end {
				d.Cells = append(d.Cells, c)
			}
		}
	}
	if start <= 1 {
		d.RoutesChanged, d.Filaments = true, s.invasion.routes
	}
	return &d
}

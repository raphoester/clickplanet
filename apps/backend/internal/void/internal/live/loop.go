// Package live drives the world invasion. Only this adapter speaks Planet.
// Running the clock or inspecting the front never locks another module.
package live

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/world"
)

type Planet interface {
	ReadOccupation(context.Context, *connect.Request[planetv1.ReadOccupationRequest]) (*connect.Response[planetv1.ReadOccupationResponse], error)
	ApplyOccupation(context.Context, *connect.Request[planetv1.ApplyOccupationRequest]) (*connect.Response[planetv1.ApplyOccupationResponse], error)
}

type Ground func(cpterrain.BoardName) (*cpterrain.Ground, error)

// Bound contention on both the simulation clock and the operator's path.
const maxProposals = 3

// Loop serializes one invasion's orders and pulses. The private simulation
// is speculative until Planet accepts the matching checkpoint and patch.
type Loop struct {
	mu                 sync.Mutex
	planet             Planet
	load               Ground
	log                *slog.Logger
	epoch              uint32
	batch              string
	board              *terrain
	front              *world.Front
	visible            projection
	replayed, sampling int
	refreshHearts      bool
}

func New(planet Planet, load Ground, log *slog.Logger) *Loop {
	return &Loop{planet: planet, load: load, log: log}
}

func (*Loop) Name() string { return "world-void" }

func (l *Loop) Run(ctx context.Context) {
	ticker := time.NewTicker(organism.Period)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			call, cancel := context.WithTimeout(ctx, organism.Period)
			err := l.Pulse(call)
			cancel()
			if err != nil && ctx.Err() == nil {
				l.log.Error("world Void pulse failed", slog.Any("error", err))
			}
		}
	}
}

func (l *Loop) bind(v *planetv1.ReadOccupationResponse) error {
	g, err := l.load(cpterrain.BoardName(v.GetBoard()))
	if err != nil {
		return fmt.Errorf("load world terrain: %w", err)
	}
	t := &terrain{ground: g}
	epoch := v.GetVersion().GetEpoch()
	f, err := world.New(world.Board{World: true, Epoch: epoch, Ground: g, Read: t.read, Armed: t.armed, Defend: t.defend}, organism.OutbreakRules())
	if err != nil {
		return fmt.Errorf("create world front: %w", err)
	}
	l.board, l.front, l.epoch, l.batch, l.sampling = t, f, epoch, "", 0
	// Legacy recovery already republishes every cell.
	l.refreshHearts = v.GetActive() && !v.GetRecovering()
	return nil
}

// The journal is a prefix of all hits since the last accepted batch.
// Repeated admin reads apply only its new tail. A missing acknowledgment
// or a stale proposal forces a fresh private checkpoint on the next read.
func (l *Loop) read(ctx context.Context, sites bool) (*planetv1.ReadOccupationResponse, error) {
	v, err := l.syncFront(ctx, sites)
	if err != nil || !v.GetRecovering() {
		return v, err
	}
	// Project the exact pre-upgrade surface before accepting orders or hits.
	// Rebuilding it never advances the clock or consumes paid activity.
	if _, err = l.commit(ctx, v, nil, true); err != nil {
		return nil, err
	}
	v, err = l.syncFront(ctx, sites)
	if err == nil && v.GetRecovering() {
		return nil, world.ErrStale
	}
	return v, err
}

func (l *Loop) syncFront(ctx context.Context, sites bool) (*planetv1.ReadOccupationResponse, error) {
	q := &planetv1.ReadOccupationRequest{Epoch: l.epoch, KnownBatch: l.batch, Terrain: sites}
	if l.board != nil {
		q.Cursor = l.board.cursor
	}
	res, err := l.planet.ReadOccupation(ctx, connect.NewRequest(q))
	if err != nil {
		return nil, fmt.Errorf("read world occupation: %w", err)
	}
	v := res.Msg
	if !v.GetWorld() {
		l.epoch, l.batch, l.board, l.front, l.visible = 0, "", nil, nil, projection{}
		return v, nil
	}
	if l.front == nil || l.epoch != v.GetVersion().GetEpoch() || string(l.board.ground.Name()) != v.GetBoard() {
		if err = l.bind(v); err != nil {
			return nil, err
		}
	}
	if err = l.board.update(v); err != nil {
		l.board.cursor = 0
		return nil, err
	}
	if l.batch != v.GetBatch() {
		l.batch = ""
		committed, err := l.board.restore(l.front, v)
		if err != nil {
			return nil, err
		}
		l.visible = projection{}
		if !v.GetRecovering() {
			previous := l.front.Changes(nil, nil)
			if l.refreshHearts {
				// Planet restores the public tiles independently. They may
				// predate heart levels. Keep identity and HP for hit replay.
				for i := range previous.Cells {
					previous.Cells[i].Development = organism.Development{}
				}
			}
			l.visible.apply(previous)
			// A pre-upgrade public map still shows each sponsor as the
			// supplier. Diff against that map even if the world is paused.
			if committed.Live != nil {
				for _, c := range committed.Live.Cells {
					if c.Sponsor != 0 {
						cell := l.visible.cells[c.ID]
						cell.Source = c.Sponsor
						l.visible.cells[c.ID] = cell
					}
				}
			}
		}
		l.batch, l.replayed = v.GetBatch(), 0
	}
	if l.replayed > len(v.GetImpacts()) {
		l.batch = ""
		return nil, errors.New("truncated occupation journal")
	}
	if err = l.visible.replay(l.front, v.GetImpacts()[l.replayed:]); err != nil {
		l.batch = ""
		return nil, err
	}
	l.replayed = len(v.GetImpacts())
	return v, nil
}

func (l *Loop) WorldVoid(ctx context.Context, preview *world.Placement) (world.Status, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	v, err := l.read(ctx, preview != nil)
	if err != nil {
		return world.Status{}, err
	}
	if !v.GetWorld() {
		if preview != nil {
			return world.Status{}, world.ErrBoard
		}
		return world.Status{Phase: "arena", Revision: v.GetRevision()}, nil
	}
	if preview != nil {
		s, err := l.front.Preview(*preview)
		if err != nil {
			return world.Status{}, fmt.Errorf("preview eruption: %w", err)
		}
		s.Revision = v.GetRevision()
		return s, nil
	}
	return l.status(v.GetRevision()), nil
}

func (l *Loop) status(revision string) world.Status {
	s := l.front.Status()
	s.Revision = revision
	return s
}

func (l *Loop) ControlWorldVoid(ctx context.Context, o world.Order) (world.Status, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	// Only a rejected batch may be retried. A competing order or a new
	// event changes the revision, and a lost reply may already be committed.
	for range maxProposals {
		v, err := l.read(ctx, true)
		if err != nil {
			return world.Status{}, err
		}
		if !v.GetWorld() {
			return world.Status{}, world.ErrBoard
		}
		if o.Revision != v.GetRevision() || string(o.Board) != v.GetBoard() {
			return world.Status{}, world.ErrStale
		}
		if v.GetFrozen() && (o.Action == "start" || o.Action == "resume") {
			return world.Status{}, world.ErrFrozen
		}
		at := version(v.GetVersion())
		at.Seq++
		if err = l.front.Control(at, o); err != nil {
			l.batch = ""
			return world.Status{}, fmt.Errorf("control eruption: %w", err)
		}
		revision, err := l.commit(ctx, v, &o, true)
		if errors.Is(err, world.ErrStale) {
			continue
		}
		if err != nil {
			return world.Status{}, err
		}
		return l.status(revision), nil
	}
	return world.Status{}, world.ErrStale
}

func (l *Loop) Pulse(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for range maxProposals {
		v, err := l.read(ctx, false)
		if err != nil {
			return err
		}
		if !v.GetWorld() || v.GetFrozen() {
			return nil
		}
		active := l.front.Active() && !l.front.Header().Paused
		l.front.ObserveSites(v.GetPaidTiles())
		l.front.Pulse(int(v.GetPaid()), int(v.GetPaidStrikes()))
		sample := l.sampling
		if !active && (v.GetPaid() > 0 || sample > 0) {
			sample++
		}
		// The first patch after restore also repairs paused, idle hearts.
		persist := active || l.refreshHearts || sample >= int(time.Minute/organism.Period)
		if !persist && v.GetPaid() == 0 && l.replayed == 0 {
			l.sampling = sample
			return nil
		}
		if _, err = l.commit(ctx, v, nil, persist); errors.Is(err, world.ErrStale) {
			continue
		}
		if err != nil {
			return err
		}
		if persist {
			sample = 0
		}
		l.sampling = sample
		return nil
	}
	return world.ErrStale
}

func (l *Loop) commit(ctx context.Context, v *planetv1.ReadOccupationResponse, o *world.Order, persist bool) (string, error) {
	// From here until the acknowledgment, the local state must be discarded
	// on every failure, including when a committed reply gets lost.
	l.batch = ""
	d := l.front.Changes(l.visible.cells, l.visible.routes)
	p, err := l.proposal(d, v.GetRecovering())
	if err != nil {
		return "", err
	}
	snapshot := l.front.Save()
	p.Checkpoint, err = world.Encode(&snapshot)
	if err != nil {
		return "", fmt.Errorf("write private checkpoint: %w", err)
	}
	p.Epoch, p.Base, p.Batch, p.Impacts, p.Persist = l.epoch, v.GetBatch(), uuid.NewString(), uint32(l.replayed), persist
	if o != nil {
		p.OrderRevision = o.Revision
		p.AllowFrozen = o.Action != "start" && o.Action != "resume"
	} else if !v.GetRecovering() {
		p.ConsumePaid = v.GetPaid()
		p.ConsumePaidStrikes = v.GetPaidStrikes()
	}
	res, err := l.planet.ApplyOccupation(ctx, connect.NewRequest(p))
	if err != nil {
		return "", fmt.Errorf("commit world occupation: %w", err)
	}
	if !res.Msg.GetAccepted() {
		return "", world.ErrStale
	}
	l.front.Published(version(res.Msg.GetOpening()))
	l.visible.apply(d)
	l.refreshHearts = false
	l.batch, l.replayed = p.Batch, 0
	return res.Msg.GetRevision(), nil
}

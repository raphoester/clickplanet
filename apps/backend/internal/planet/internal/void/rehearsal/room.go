// Package rehearsal owns the single optional practice match. It has no
// reference to Planet's tile store, click buckets, ledger or season.
package rehearsal

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
)

const (
	duration = 6 * time.Hour
	samples  = 81 // one point per beat and the opening, two minutes in all
	changes  = 16
)

var (
	ErrStale = errors.New("the rehearsal changed, read its latest revision")
	ErrState = errors.New("the rehearsal cannot accept this order in its current state")
	ErrOrder = errors.New("invalid rehearsal action or parameters")
)

type Order struct {
	Revision, Action string
	Controls         *organism.Settings
	Players          *lab.Options
}

type Sample struct {
	Elapsed                 time.Duration
	Area, Hearts, Effective int
}

type Change struct {
	Sample
	Action string
}

type Status struct {
	Sample
	Revision, Phase                 string
	Peak                            int
	Power                           float64
	Rules                           organism.Regulation
	Players                         lab.Options
	Counts                          lab.Counts
	Samples                         []Sample
	Changes                         []Change
	Invitation                      string
	Joined, HumanStrikes            int
	LiveFilaments, PendingFilaments int
}

type Room struct {
	load     func() (*lab.Area, error)
	wake     chan struct{}
	mu       sync.Mutex
	match    *lab.Match
	state    Status
	audience *audience
}

func New(load func() (*lab.Area, error)) *Room {
	return &Room{load: load, wake: make(chan struct{}, 1), state: Status{Revision: rand.Text(), Phase: "idle"}}
}

func (r *Room) Read() Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.copy()
}

func (r *Room) copy() Status {
	s := r.state
	s.Samples = slices.Clone(s.Samples)
	s.Changes = slices.Clone(s.Changes)
	return s
}

// One operator revision spans as many beats as needed. Only an accepted
// order or the end of a run rotates it. A retry of a delayed start, stop
// or adjustment can never be applied to a different match, even on restart.
func (r *Room) Control(o Order) (Status, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if o.Revision != r.state.Revision {
		return Status{}, ErrStale
	}
	start := o.Action == "start" || o.Action == "prepare"
	if !start && r.match == nil {
		return Status{}, ErrState
	}
	if err := r.apply(o); err != nil {
		return Status{}, fmt.Errorf("order %s: %w", o.Action, err)
	}
	if o.Action == "stop" {
		r.finish("stopped")
	} else {
		r.state.Revision = rand.Text()
		r.refresh()
		r.record(o.Action)
		if start {
			r.sample()
		}
		r.changed()
	}
	if start || o.Action == "resume" || o.Action == "stop" || o.Action == "pause" {
		select {
		case r.wake <- struct{}{}:
		default:
		}
	}
	return r.copy(), nil
}

func (r *Room) apply(o Order) error {
	if o.Action != "start" && o.Action != "prepare" && ((o.Controls != nil && o.Action != "tune") || (o.Players != nil && o.Action != "players")) {
		return ErrOrder
	}
	switch o.Action {
	case "start", "prepare":
		if r.match != nil {
			return ErrState
		}
		if o.Players == nil {
			return ErrOrder
		}
		board, err := r.load()
		if err != nil {
			return fmt.Errorf("load rehearsal map: %w", err)
		}
		options := *o.Players
		if options.Scenario == "" {
			options.Scenario = lab.Outbreak
		}
		if !options.Scenario.Regulated() {
			return ErrOrder
		}
		m, err := lab.New(board, options, organism.OutbreakRules())
		if err != nil {
			return fmt.Errorf("start rehearsal: %w", err)
		}
		s := organism.DefaultSettings()
		if o.Controls != nil {
			s = *o.Controls
		}
		s.Paused = o.Action == "prepare"
		if err = m.Void.Tune(s); err != nil {
			return fmt.Errorf("set initial controls: %w", err)
		}
		r.match, r.state, r.audience = m, Status{}, nil
		if s.Paused {
			r.state.Invitation = rand.Text()
			r.audience = &audience{invitation: r.state.Invitation, board: board.Board, players: make(map[string]*wallet)}
		}
		return nil
	case "stop":
		return nil
	case "players":
		p := o.Players
		if p == nil || (p.Scenario != "" && p.Scenario != r.match.Options.Scenario) ||
			p.Seed != r.match.Options.Seed || p.Pattern != r.match.Options.Pattern || !r.match.Configure(p.Others, p.Effort, p.Tactics) {
			return ErrOrder
		}
		return nil
	case "tune", "pause", "resume":
		s := r.match.Void.Regulation().Settings
		if o.Action == "tune" {
			if o.Controls == nil {
				return ErrOrder
			}
			paused := s.Paused
			s = *o.Controls
			s.Paused = paused
		} else {
			if s.Paused == (o.Action == "pause") {
				return ErrState
			}
			s.Paused = !s.Paused
		}
		if err := r.match.Void.Tune(s); err != nil {
			return fmt.Errorf("adjust controls: %w", err)
		}
		return nil
	default:
		return ErrOrder
	}
}

func (r *Room) refresh() {
	s, m := &r.state, r.match
	s.Phase = "combat"
	if m.Void.Erupting() {
		s.Phase = "eruption"
	}
	s.Rules = m.Void.Regulation()
	s.Sample = Sample{Elapsed: time.Duration(m.Ticks) * lab.Tick, Area: len(m.Void.Cells), Hearts: len(m.Void.Hearts), Effective: s.Rules.Effective}
	s.Power, s.Players, s.Counts = m.Void.Power, m.Options, m.Players
	s.Peak = max(s.Peak, s.Area)
	s.LiveFilaments, s.PendingFilaments = 0, 0
	for _, l := range m.Void.Filaments() {
		if l.Remaining == 0 {
			s.LiveFilaments++
		} else {
			s.PendingFilaments++
		}
	}
}

func (r *Room) finish(phase string) {
	s := &r.state
	s.Revision, s.Phase = rand.Text(), phase
	s.Area, s.Hearts, s.Power = 0, 0, 0
	s.LiveFilaments, s.PendingFilaments = 0, 0
	s.Rules.Paused = false
	s.Rules.Hold, s.Rules.Cooldown, s.Rules.Remaining = 0, 0, 0
	s.Rules.Spore, s.Rules.SporeIn, s.Rules.Counter = 0, 0, 0
	s.Rules.Response = organism.Steady
	s.Rules.GrowthLeft = 0

	s.Effective = s.Rules.Strength
	s.Rules.Effective = s.Effective
	r.sample()
	r.record(phase)
	r.match = nil
	if a := r.audience; a != nil {
		r.changed()
		s.Invitation = ""
		// The final board remains readable with its invitation, without
		// retaining player identifiers or wallets after a run.
		a.players = nil
	}
}

func (r *Room) record(action string) {
	r.state.Changes = append(r.state.Changes, Change{Sample: r.state.Sample, Action: action})
	r.state.Changes = r.state.Changes[max(0, len(r.state.Changes)-changes):]
}

func (r *Room) sample() {
	h := r.state.Samples
	if len(h) > 0 && h[len(h)-1].Elapsed == r.state.Elapsed {
		h[len(h)-1] = r.state.Sample
		return
	}
	h = append(h, r.state.Sample)
	r.state.Samples = h[max(0, len(h)-samples):]
}

func (r *Room) tick() {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.match
	if m == nil || m.Void.Paused() {
		return
	}
	prior, phase := r.state.Rules.Response, r.state.Phase
	strikes := m.Players.Strikes
	m.Advance()
	r.refresh()
	if m.Ticks%lab.TicksPerBeat == 0 || strikes != m.Players.Strikes {
		r.changed()
	}
	switch {
	case !m.Active():
		r.finish("defeated")
	case r.state.Elapsed >= duration:
		r.finish("expired")
	default:
		if m.Ticks%lab.TicksPerBeat == 0 {
			r.sample()
		}
		if phase != r.state.Phase {
			r.record(r.state.Phase)
		}
		r.recordResponse(prior)
	}
}

func (r *Room) recordResponse(prior organism.Response) {
	switch response := r.state.Rules.Response; response {
	case prior:
	case organism.Steady:
		r.record("normal")
	default:
		r.record(string(response))
	}
}

func (r *Room) Name() string { return "void-rehearsal" }

// An operator may close the page. Only the API advances the match. The
// runner sleeps until a launch, never catches up a pause and never restarts.
func (r *Room) Run(ctx context.Context) {
	timer := time.NewTimer(lab.Tick)
	defer timer.Stop()
	timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.wake:
		case <-timer.C:
			r.tick()
		}
		r.mu.Lock()
		running := r.match != nil && !r.match.Void.Paused()
		r.mu.Unlock()
		if running {
			timer.Reset(lab.Tick)
		} else {
			timer.Stop()
		}
	}
}

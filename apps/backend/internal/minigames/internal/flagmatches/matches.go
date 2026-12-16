package flagmatches

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	IntroSeconds = 2.2
	MaxCommands  = 16
	tickRate     = 1 / flags.Tick
)

var (
	ErrInMatch        = errors.New("a player is in another match")
	ErrAlreadyPlaying = errors.New("the match is already running")
	ErrNotInMatch     = errors.New("the caller plays no such match")
	ErrBadCommand     = errors.New("a heading must be finite and any activation must name a known pickup")
	ErrTooManyInOne   = errors.New("a call carries at most 16 commands")
	ErrNoSuchMatch    = errors.New("no such match plays here")
	ErrOwnMatch       = errors.New("a pilot cannot watch its own match")
)

type Grounds interface {
	Ground(ctx context.Context, province minigame.Province) ([]planes.WorldTile, float64, error)
}

type Teller interface {
	Tell(account minigame.AccountID, event live.Event)
	Show(match minigame.MatchID, event live.Event)
	EndWatch(match minigame.MatchID)
	Fan(match minigame.MatchID, shown live.Event, told []live.Told)
	Watchers(match minigame.MatchID) int
}

type Matches struct {
	grounds Grounds
	hub     Teller
	rules   flags.Rules
	clock   cptime.Clock

	mu        sync.Mutex
	byAccount map[minigame.AccountID]*match
	byID      map[minigame.MatchID]*match
}

var _ minigame.Minigame = (*Matches)(nil)

func New(grounds Grounds, hub Teller, rules flags.Rules, clock cptime.Clock) *Matches {
	return &Matches{
		grounds: grounds, hub: hub, rules: rules, clock: clock,
		byAccount: map[minigame.AccountID]*match{}, byID: map[minigame.MatchID]*match{},
	}
}

func (m *Matches) Play(ctx context.Context, setup minigame.Setup) (minigame.Ranking, error) {
	if err := setup.Validate(); err != nil {
		return nil, err //nolint:wrapcheck // the contract's own refusal.
	}
	world, spacing, err := m.grounds.Ground(ctx, setup.Province)
	if err != nil {
		return nil, fmt.Errorf("failed to read the ground of province %d on %s: %w", setup.Province.ID, setup.Province.Board, err)
	}
	found, err := newMatch(setup, world, spacing, m.rules, m.hub, m.clock)
	if err != nil {
		return nil, err
	}
	if err := m.seat(found); err != nil {
		return nil, err
	}
	defer m.unseat(found)
	defer found.callOff()

	found.start()
	// Keep the deadlines on the same 30 Hz clock even when a step runs late.
	const interval = time.Second / tickRate
	next := m.clock.Now().Add(interval)
	timer := time.NewTimer(interval)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err() //nolint:wrapcheck // the caller's own cancel.
		case <-timer.C:
			setup.Ticks.Observe(m.clock.Now().Sub(next))
			if ranking := found.tick(); ranking != nil {
				return ranking, nil
			}
			next = next.Add(interval)
			timer.Reset(next.Sub(m.clock.Now()))
		}
	}
}

func (m *Matches) seat(found *match) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byID[found.id]; ok {
		return fmt.Errorf("%w: %s", ErrAlreadyPlaying, found.id)
	}
	for _, p := range found.pilots {
		if _, ok := m.byAccount[p.Account]; ok {
			return fmt.Errorf("%w: %s", ErrInMatch, p.Account)
		}
	}
	for _, p := range found.pilots {
		m.byAccount[p.Account] = found
	}
	m.byID[found.id] = found
	return nil
}

func (m *Matches) unseat(found *match) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range found.pilots {
		delete(m.byAccount, p.Account)
	}
	delete(m.byID, found.id)
}

func (m *Matches) of(account minigame.AccountID) *match {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.byAccount[account]
}

func (m *Matches) Playing(account minigame.AccountID) bool {
	return m.of(account) != nil
}

func (m *Matches) Current(account minigame.AccountID) (live.FlagStarted, bool) {
	found := m.of(account)
	if found == nil {
		return live.FlagStarted{}, false
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	if found.over {
		return live.FlagStarted{}, false
	}
	return found.started(found.pilot(account)), true
}

func (m *Matches) Watch(id minigame.MatchID, account minigame.AccountID) (live.FlagStarted, error) {
	m.mu.Lock()
	found := m.byID[id]
	m.mu.Unlock()
	if found == nil {
		return live.FlagStarted{}, ErrNoSuchMatch
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	if found.over {
		return live.FlagStarted{}, ErrNoSuchMatch
	}
	if found.pilot(account) >= 0 {
		return live.FlagStarted{}, ErrOwnMatch
	}
	return found.started(-1), nil
}

func (m *Matches) Send(id minigame.MatchID, account minigame.AccountID, commands []flags.Command) error {
	if len(commands) > MaxCommands {
		return ErrTooManyInOne
	}
	for _, c := range commands {
		if math.IsNaN(c.Want) || math.IsInf(c.Want, 0) || c.Activate < flags.NoPickup || c.Activate > flags.FirePickup {
			return ErrBadCommand
		}
	}
	found := m.of(account)
	if found == nil || found.id != id {
		return ErrNotInMatch
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	if found.over {
		return ErrNotInMatch
	}
	found.inputs[found.pilot(account)].Receive(commands, m.clock.Now())
	return nil
}

package loopmatches

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/inputs"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	IntroSeconds = 2.2
	MaxCommands  = 16
)

var (
	ErrInMatch      = errors.New("a player is in another match")
	ErrNotInMatch   = errors.New("the caller plays no such match")
	ErrBadCommand   = errors.New("a command turns to a number")
	ErrTooManyInOne = errors.New("a call carries at most a second of commands")
	ErrNoSuchMatch  = errors.New("no such match plays here")
	ErrOwnMatch     = errors.New("a pilot flies its match; it does not watch it")
)

type Grounds interface {
	Ground(ctx context.Context, province minigame.Province) ([]planes.WorldTile, float64, error)
}

type Teller interface {
	Tell(account minigame.AccountID, event live.Event)
	Show(match minigame.MatchID, event live.Event)
	EndWatch(match minigame.MatchID)
	Watchers(match minigame.MatchID) int
}

type Matches struct {
	grounds Grounds
	hub     Teller
	rules   loops.Rules
	clock   cptime.Clock

	mu        sync.Mutex
	byAccount map[minigame.AccountID]*match
	byID      map[minigame.MatchID]*match
}

var _ minigame.Minigame = (*Matches)(nil)

func New(grounds Grounds, hub Teller, rules loops.Rules, clock cptime.Clock) *Matches {
	return &Matches{
		grounds: grounds, hub: hub, rules: rules, clock: clock,
		byAccount: map[minigame.AccountID]*match{}, byID: map[minigame.MatchID]*match{},
	}
}

func (m *Matches) Play(ctx context.Context, setup minigame.Setup) (minigame.Ranking, error) {
	if err := setup.Validate(); err != nil {
		return nil, err //nolint:wrapcheck // the contract's own refusal.
	}
	var seats []*seat
	var teams []int
	for team, t := range setup.Teams {
		for _, account := range t.Players {
			seats = append(seats, &seat{account: account, team: team})
			teams = append(teams, team)
		}
	}
	world, spacing, err := m.grounds.Ground(ctx, setup.Province)
	if err != nil {
		return nil, fmt.Errorf("failed to read the ground of province %d on %s: %w", setup.Province.ID, setup.Province.Board, err)
	}
	ground, err := planes.NewGround(world, spacing, len(seats), m.rules.TilesPerPlayer)
	if err != nil {
		return nil, fmt.Errorf("failed to lay the match over province %d on %s: %w", setup.Province.ID, setup.Province.Board, err)
	}
	now := m.clock.Now()
	for _, s := range seats {
		s.inputs = inputs.New[loops.Command](kind{}, now)
	}
	found := &match{
		setup: setup, ground: ground, battle: loops.NewBattle(loops.NewField(ground), teams, m.rules, setup.Seed),
		seats: seats, intro: IntroSeconds, hub: m.hub, clock: m.clock, done: make(chan minigame.Ranking, 1),
	}
	if err := m.seat(found); err != nil {
		return nil, err
	}
	defer m.unseat(found)
	defer found.callOff()

	found.start()
	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err() //nolint:wrapcheck // the caller's own cancel.
		case ranking := <-found.done:
			return ranking, nil
		case due := <-ticker.C:
			setup.Ticks.Observe(m.clock.Now().Sub(due))
			found.tick()
		}
	}
}

func (m *Matches) seat(found *match) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range found.seats {
		if _, ok := m.byAccount[s.account]; ok {
			return fmt.Errorf("%w: %s", ErrInMatch, s.account)
		}
	}
	for _, s := range found.seats {
		m.byAccount[s.account] = found
	}
	m.byID[found.setup.Match] = found
	return nil
}

func (m *Matches) unseat(found *match) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range found.seats {
		if m.byAccount[s.account] == found {
			delete(m.byAccount, s.account)
		}
	}
	if m.byID[found.setup.Match] == found {
		delete(m.byID, found.setup.Match)
	}
}

func (m *Matches) of(account minigame.AccountID) (*match, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	found, ok := m.byAccount[account]
	return found, ok
}

func (m *Matches) Playing(account minigame.AccountID) bool {
	_, ok := m.of(account)
	return ok
}

func (m *Matches) Current(account minigame.AccountID) (live.LoopStarted, bool) {
	found, ok := m.of(account)
	if !ok {
		return live.LoopStarted{}, false
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	return found.started(account), true
}

func (m *Matches) Watch(id minigame.MatchID, account minigame.AccountID) (live.LoopStarted, error) {
	m.mu.Lock()
	found, ok := m.byID[id]
	m.mu.Unlock()
	if !ok {
		return live.LoopStarted{}, ErrNoSuchMatch
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	if found.over {
		return live.LoopStarted{}, ErrNoSuchMatch
	}
	for _, s := range found.seats {
		if s.account == account {
			return live.LoopStarted{}, ErrOwnMatch
		}
	}
	started := found.started(minigame.AccountID{})
	started.Watching = true
	return started, nil
}

func (m *Matches) Send(id minigame.MatchID, account minigame.AccountID, commands []loops.Command) error {
	if len(commands) > MaxCommands {
		return ErrTooManyInOne
	}
	for _, c := range commands {
		if math.IsNaN(c.Want) || math.IsInf(c.Want, 0) {
			return ErrBadCommand
		}
	}
	found, ok := m.of(account)
	if !ok || found.setup.Match != id {
		return ErrNotInMatch
	}
	found.receive(account, commands)
	return nil
}

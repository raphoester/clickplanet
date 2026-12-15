package moves

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Window struct {
	Season      string
	ResetID     string
	ExpiresAt   time.Time
	StartedAt   time.Time
	DayEndsAt   time.Time
	RoundEndsAt time.Time
}

type State int

const (
	Paused State = iota
	Available
	Used
	Empty
)

type Status struct {
	State        State
	DecidedAt    time.Time
	Window       Window
	ClosesAt     time.Time
	ChangeableAt time.Time
	Tiles        int
	AllHeldFor   string
	Offer        string
}

type Holdings interface {
	HeldFor(account AccountID) (tiles int, allHeldFor string, world bool)
	Movable(account AccountID, flag string) (tiles int, world bool)
	Stands(flag string) bool
}

type Allegiances interface {
	Allegiance(ctx context.Context, account allegiances.Account) (allegiances.Allegiance, error)
}

type Destinations interface {
	clicks.Flags
	HoldOpen(ctx context.Context, flag string) error
}

type Policy struct {
	Store       Store
	Flags       Destinations
	Allegiances Allegiances
	Map         Holdings
	Locked      func() bool
	Clock       cptime.Clock
}

func (p Policy) Decide(w Window, a allegiances.Allegiance, usage Usage, world bool, tiles int) Status {
	return p.account(w, a, usage).withTiles(tiles, world)
}

// Decision is the one that spends: run under the allegiance's lock, on the tiles the move would change now.
func (p Policy) Decision(ctx context.Context, account AccountID, w Window, a allegiances.Allegiance, flag string) (Status, error) {
	usage, err := p.Store.Usage(ctx, account, w)
	if err != nil {
		return Status{}, fmt.Errorf("could not read move usage: %w", err)
	}
	tiles, world := p.Map.Movable(account, flag)
	return p.Decide(w, a, usage, world, tiles), nil
}

func (s Status) withTiles(tiles int, world bool) Status {
	s.Tiles = tiles
	if s.State == Available {
		switch {
		case !world:
			s.State = Paused
		case tiles == 0:
			s.State = Empty
		}
	}
	return s
}

func (p Policy) account(w Window, a allegiances.Allegiance, usage Usage) Status {
	now := p.Clock.Now()
	s := Status{Window: w, DecidedAt: now, ChangeableAt: a.ChangeableAt()}
	if !w.DayEndsAt.IsZero() {
		s.ClosesAt = w.DayEndsAt.Add(-time.Hour)
	}
	switch {
	case usage.Used:
		s.State = Used
	case !usage.CurrentMap, p.Locked():
		s.State = Paused
	case !w.active(now), !now.Before(s.ClosesAt), now.Before(s.ChangeableAt):
		s.State = Paused
	default:
		s.State = Available
	}
	return s
}

func (w Window) active(now time.Time) bool {
	return w.Season != "" && !w.StartedAt.IsZero() && !now.Before(w.StartedAt) && now.Before(w.ExpiresAt)
}

func (p Policy) Preflight(ctx context.Context, account AccountID, w Window) (Status, error) {
	if w.Season == "" {
		return Status{State: Paused}, nil
	}
	usage, err := p.Store.Usage(ctx, account, w)
	if err != nil {
		return Status{}, fmt.Errorf("could not read move usage: %w", err)
	}
	a, err := p.Allegiances.Allegiance(ctx, allegiances.Account(account.String()))
	if err != nil {
		return Status{}, fmt.Errorf("could not read allegiance: %w", err)
	}
	return p.account(w, a, usage), nil
}

func (p Policy) Status(ctx context.Context, account AccountID, w Window) (Status, error) {
	s, err := p.Preflight(ctx, account, w)
	if err != nil || w.Season == "" {
		return s, err
	}
	tiles, all, world := p.Map.HeldFor(account)
	s = s.withTiles(tiles, world)
	s.AllHeldFor = all
	if s.State != Available {
		return s, nil
	}
	prompts, err := p.Store.Waiting(ctx, account, w.StartedAt)
	if err != nil {
		return Status{}, fmt.Errorf("could not read acquisitions: %w", err)
	}
	for _, flag := range prompts {
		if flag == s.AllHeldFor || !p.Map.Stands(flag) {
			continue
		}
		playable, err := p.Flags.Playable(ctx, flag)
		if err != nil {
			return Status{}, fmt.Errorf("could not check offered flag: %w", err)
		}
		if playable {
			s.Offer = flag
			break
		}
	}
	return s, nil
}

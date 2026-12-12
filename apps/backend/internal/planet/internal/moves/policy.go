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
	Window       Window
	ClosesAt     time.Time
	ChangeableAt time.Time
	Tiles        int
	AllHeldFor   string
	Offer        string
}

type Holdings interface {
	HeldFor(account AccountID) (tiles int, allHeldFor string, world bool)
	Stands(flag string) bool
}

type Allegiances interface {
	Allegiance(ctx context.Context, account allegiances.Account) (allegiances.Allegiance, error)
}

type Policy struct {
	Store       Store
	Flags       clicks.Flags
	Allegiances Allegiances
	Map         Holdings
	Locked      func() bool
	Clock       cptime.Clock
}

// Decide is also run inside the write, with the locked allegiance and only the tiles that would change.
func (p Policy) Decide(w Window, a allegiances.Allegiance, usage Usage, world bool, tiles int) Status {
	now := p.Clock.Now()
	s := Status{Window: w, Tiles: tiles, ChangeableAt: a.ChangeableAt()}
	if !w.DayEndsAt.IsZero() {
		s.ClosesAt = w.DayEndsAt.Add(-time.Hour)
	}
	switch {
	case usage.Used:
		s.State = Used
	case !usage.CurrentMap, !world, p.Locked():
		s.State = Paused
	case !w.active(now), !now.Before(s.ClosesAt), now.Before(s.ChangeableAt):
		s.State = Paused
	case tiles == 0:
		s.State = Empty
	default:
		s.State = Available
	}
	return s
}

func (w Window) active(now time.Time) bool {
	return w.Season != "" && !w.StartedAt.IsZero() && !now.Before(w.StartedAt) && now.Before(w.ExpiresAt)
}

func (p Policy) Eligibility(ctx context.Context, account AccountID, w Window) (Status, error) {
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
	tiles, all, world := p.Map.HeldFor(account)
	s := p.Decide(w, a, usage, world, tiles)
	s.AllHeldFor = all
	return s, nil
}

func (p Policy) Status(ctx context.Context, account AccountID, w Window) (Status, error) {
	s, err := p.Eligibility(ctx, account, w)
	if err != nil || s.State != Available {
		return s, err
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

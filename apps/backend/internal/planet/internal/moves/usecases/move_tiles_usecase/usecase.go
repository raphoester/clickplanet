package move_tiles_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Mover interface {
	Recolor(ctx context.Context, account moves.AccountID, flag string, until time.Time, commit clicks.CommitRecolor) (int, error)
}

type Events interface {
	AppendWith(ctx context.Context, on clicks.Stage, tx cpatomic.Transactioner, keep func(context.Context) ([]ledger.Event, error)) error
}

type Allegiances interface {
	TryChange(ctx context.Context, account allegiances.Account, change func(allegiances.Allegiance) (allegiances.Allegiance, error)) error
}

type In struct {
	Account        moves.AccountID
	Scope          string
	Flag           string
	Window         moves.Window
	ExpectedSeason string
}

type UseCase struct {
	Policy moves.Policy
	Tiles  Mover
	Events Events
	// Tx must resolve an uncertain commit before returning to the live map.
	Tx          cpatomic.Transactioner
	Allegiances Allegiances
	Pledges     allegiances.Teller
	Teller      moves.Teller
}

func (u UseCase) Execute(ctx context.Context, in In) (int, error) {
	if in.ExpectedSeason == "" || in.ExpectedSeason != in.Window.Season || in.Flag == "" {
		return 0, moves.ErrUnavailable
	}
	status, err := u.Policy.Preflight(ctx, in.Account, in.Window)
	if err != nil {
		return 0, fmt.Errorf("could not check move: %w", err)
	}
	if status.State != moves.Available {
		return 0, moves.ErrUnavailable
	}
	if err := clicks.CheckFlag(ctx, u.Policy.Flags, in.Flag); err != nil {
		return 0, fmt.Errorf("could not check destination: %w", err)
	}

	until := in.Window.ExpiresAt
	if status.ClosesAt.Before(until) {
		until = status.ClosesAt
	}
	remaining := until.Sub(u.Policy.Clock.Now())
	if remaining <= 0 {
		return 0, moves.ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), min(remaining, 4*time.Second))
	defer cancel()
	account := allegiances.Account(in.Account.String())
	var previous string
	commit := func(ctx context.Context, on clicks.Stage, tiles []clicks.Recolored, save func(context.Context) error) error {
		return u.Events.AppendWith(ctx, on, u.Tx, func(ctx context.Context) ([]ledger.Event, error) {
			if err := save(ctx); err != nil {
				return nil, err
			}
			at, from, err := u.pledge(ctx, in, on, len(tiles))
			if err != nil {
				return nil, err
			}
			previous = from
			return []ledger.Event{ledger.Moving{Scope: in.Scope, Account: in.Account.String(), Country: in.Flag, At: at, Moved: tiles}}, nil
		})
	}
	moved, err := u.Tiles.Recolor(ctx, in.Account, in.Flag, until, commit)
	if errors.Is(err, allegiances.ErrLocked) || errors.Is(err, clicks.ErrWorldBusy) || errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) || (err == nil && moved == 0) {
		return 0, moves.ErrUnavailable
	}
	if err != nil {
		return 0, fmt.Errorf("could not move the territory: %w", err)
	}
	if previous != in.Flag {
		u.Pledges.Pledged(account, in.Flag, previous)
	}
	u.Teller.Changed(in.Account)
	return moved, nil
}

func (u UseCase) pledge(ctx context.Context, in In, on clicks.Stage, tiles int) (time.Time, string, error) {
	if err := u.Policy.Flags.HoldOpen(ctx, in.Flag); err != nil {
		return time.Time{}, "", fmt.Errorf("could not check destination: %w", err)
	}
	var (
		at   time.Time
		from string
	)
	err := u.Allegiances.TryChange(ctx, allegiances.Account(in.Account.String()), func(a allegiances.Allegiance) (allegiances.Allegiance, error) {
		usage, err := u.Policy.Store.Usage(ctx, in.Account, in.Window)
		if err != nil {
			return a, fmt.Errorf("could not check the move: %w", err)
		}
		// The decision instant is shared by the event, spend and cooldown.
		// The stage, rules, destination and allegiance are all stable here.
		decision := u.Policy.Decide(in.Window, a, usage, on.Map == clicks.World, tiles)
		if decision.State != moves.Available {
			return a, moves.ErrUnavailable
		}
		at, from = decision.DecidedAt, a.TakeSnapshot().Flag
		if err := u.Policy.Store.Spend(ctx, in.Account, in.Window, in.Flag, at); err != nil {
			return a, fmt.Errorf("could not spend the move: %w", err)
		}
		return a.Moved(in.Flag, at), nil
	})
	if err != nil {
		return time.Time{}, "", fmt.Errorf("could not switch allegiance: %w", err)
	}
	return at, from, nil
}

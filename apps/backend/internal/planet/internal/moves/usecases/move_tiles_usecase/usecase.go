package move_tiles_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Mover interface {
	Recolor(ctx context.Context, account moves.AccountID, flag string, commit clicks.CommitRecolor) (int, error)
}

type Events interface {
	AppendWith(ctx context.Context, on clicks.Stage, event ledger.Event, tx cpatomic.Transactioner, keep func(context.Context) error) error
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
	Policy      moves.Policy
	Tiles       Mover
	Events      Events
	Tx          cpatomic.Transactioner
	Allegiances Allegiances
	Pledges     allegiances.Teller
	Teller      moves.Teller
}

func (u UseCase) Execute(ctx context.Context, in In) (int, error) {
	if in.ExpectedSeason == "" || in.ExpectedSeason != in.Window.Season || in.Flag == "" {
		return 0, moves.ErrUnavailable
	}
	status, err := u.Policy.Eligibility(ctx, in.Account, in.Window)
	if err != nil {
		return 0, fmt.Errorf("could not check move: %w", err)
	}
	if status.State != moves.Available || in.Flag == status.AllHeldFor || !u.Policy.Map.Stands(in.Flag) {
		return 0, moves.ErrUnavailable
	}
	if err := clicks.CheckFlag(ctx, u.Policy.Flags, in.Flag); err != nil {
		return 0, fmt.Errorf("could not check destination: %w", err)
	}

	// The client can leave mid-commit. The scoring cutoff and the plan's expiry still bound the transaction.
	now := u.Policy.Clock.Now()
	remaining := min(in.Window.ExpiresAt.Sub(now), status.ClosesAt.Sub(now))
	if remaining <= 0 {
		return 0, moves.ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), remaining)
	defer cancel()
	account := allegiances.Account(in.Account.String())
	var previous string
	moved, err := u.Tiles.Recolor(ctx, in.Account, in.Flag, func(on clicks.Stage, tiles []clicks.Recolored, save func(context.Context) error) error {
		event := ledger.Moving{Scope: in.Scope, Account: in.Account.String(), Country: in.Flag, At: u.Policy.Clock.Now(), Moved: tiles}
		return u.Events.AppendWith(ctx, on, event, u.Tx, func(ctx context.Context) error {
			err := u.Allegiances.TryChange(ctx, account, func(a allegiances.Allegiance) (allegiances.Allegiance, error) {
				previous = a.TakeSnapshot().Flag
				return u.spend(ctx, in, a, on, len(tiles))
			})
			if err != nil {
				return fmt.Errorf("could not switch allegiance: %w", err)
			}
			return save(ctx)
		})
	})
	if errors.Is(err, allegiances.ErrLocked) || (err == nil && moved == 0) {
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

func (u UseCase) spend(ctx context.Context, in In, a allegiances.Allegiance, on clicks.Stage, tiles int) (allegiances.Allegiance, error) {
	if err := clicks.CheckFlag(ctx, u.Policy.Flags, in.Flag); err != nil {
		return a, fmt.Errorf("could not check destination: %w", err)
	}
	usage, err := u.Policy.Store.Usage(ctx, in.Account, in.Window)
	if err != nil {
		return a, fmt.Errorf("could not check the move: %w", err)
	}
	if u.Policy.Decide(in.Window, a, usage, on.Map == clicks.World, tiles).State != moves.Available {
		return a, moves.ErrUnavailable
	}
	now := u.Policy.Clock.Now()
	if err := u.Policy.Store.Spend(ctx, in.Account, in.Window, in.Flag, now); err != nil {
		return a, fmt.Errorf("could not spend the move: %w", err)
	}
	return a.Moved(in.Flag, now), nil
}

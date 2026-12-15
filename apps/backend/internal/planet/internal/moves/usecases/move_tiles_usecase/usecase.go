package move_tiles_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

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
	Tx          cpatomic.Transactioner
	Allegiances Allegiances
	Pledges     allegiances.Teller
	Teller      moves.Teller
}

const spendTimeout = 4 * time.Second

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
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), min(remaining, spendTimeout))
	defer cancel()
	account := allegiances.Account(in.Account.String())
	var (
		tiles    int
		previous string
	)
	err = u.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.Policy.Flags.HoldOpen(ctx, in.Flag); err != nil {
			return fmt.Errorf("could not check destination: %w", err)
		}
		return u.Allegiances.TryChange(ctx, account, func(a allegiances.Allegiance) (allegiances.Allegiance, error) {
			decision, err := u.Policy.Decision(ctx, in.Account, in.Window, a, in.Flag)
			if err != nil {
				return a, fmt.Errorf("could not decide the move: %w", err)
			}
			move, err := decision.Spent(in.Account, in.Flag, in.Scope)
			if err != nil {
				return a, fmt.Errorf("could not spend the move: %w", err)
			}
			if err := u.Policy.Store.Spend(ctx, move); err != nil {
				return a, fmt.Errorf("could not spend the move: %w", err)
			}
			tiles, previous = decision.Tiles, a.TakeSnapshot().Flag
			return move.Pledged(a), nil
		})
	})
	// The driver names a statement its deadline cancelled by a code of its own, not the context's error.
	if errors.Is(err, allegiances.ErrLocked) || errors.Is(err, moves.ErrUnavailable) || (err != nil && ctx.Err() != nil) {
		return 0, moves.ErrUnavailable
	}
	if err != nil {
		return 0, fmt.Errorf("could not move the territory: %w", err)
	}
	if previous != in.Flag {
		u.Pledges.Pledged(account, in.Flag, previous)
	}
	u.Teller.Changed(in.Account)
	return tiles, nil
}

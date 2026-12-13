package settle_stakes_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Tiles interface {
	Settle(ctx context.Context, stake clicks.StakeID, country string, divide clicks.Divide, commit clicks.CommitSettle) ([]clicks.Won, error)
}

type Events interface {
	AppendWith(ctx context.Context, on clicks.Stage, tx cpatomic.Transactioner, keep func(context.Context) ([]ledger.Event, error)) error
}

type In struct {
	Stake     stakes.ID
	Winner    string
	Receivers []stakes.Receiver
}

type UseCase struct {
	Desk   stakes.Desk
	Tiles  Tiles
	Events Events
	Tx     cpatomic.Transactioner
	Flags  clicks.Flags
}

func (u UseCase) Execute(ctx context.Context, in In) (int, error) {
	settlement, err := stakes.NewSettlement(in.Receivers)
	if err != nil {
		return 0, err //nolint:wrapcheck // the settlement names it.
	}
	if err := clicks.CheckFlag(ctx, u.Flags, in.Winner); err != nil {
		return 0, fmt.Errorf("could not check the winner: %w", err)
	}
	moved := 0
	err = u.Desk.Hold(ctx, in.Stake, func(stake stakes.Stake) error {
		if kept := stake.TakeSnapshot(); kept.State == stakes.Settled && kept.Winner == in.Winner {
			moved = kept.Moved
			return nil
		}
		if _, err := stake.Settled(in.Winner, 0, u.Desk.Clock.Now()); err != nil {
			return err //nolint:wrapcheck // the stake names it.
		}
		var err error
		moved, err = u.settle(ctx, in, settlement, stake)
		return err
	})
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return 0, fmt.Errorf("%w: %w", clicks.ErrWorldBusy, err)
	}
	if err != nil {
		return 0, err //nolint:wrapcheck // the desk names it.
	}
	return moved, nil
}

func (u UseCase) settle(ctx context.Context, in In, settlement stakes.Settlement, stake stakes.Stake) (int, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Second)
	defer cancel()
	at := u.Desk.Clock.Now()
	moved, committed := 0, false
	commit := func(ctx context.Context, on clicks.Stage, won []clicks.Won, save func(context.Context) error) error {
		return u.Events.AppendWith(ctx, on, u.Tx, func(ctx context.Context) ([]ledger.Event, error) {
			if err := save(ctx); err != nil {
				return nil, err
			}
			events := settlingOf(in, won, at)
			moved = 0
			for _, award := range won {
				moved += len(award.Tiles)
			}
			if err := u.keep(ctx, stake, in.Winner, moved, at); err != nil {
				return nil, err
			}
			committed = true
			return events, nil
		})
	}
	if _, err := u.Tiles.Settle(ctx, in.Stake, in.Winner, settlement.Divide, commit); err != nil {
		return 0, fmt.Errorf("could not settle the tiles: %w", err)
	}
	if committed {
		return moved, nil
	}
	return 0, u.keep(ctx, stake, in.Winner, 0, at)
}

func (u UseCase) keep(ctx context.Context, stake stakes.Stake, winner string, moved int, at time.Time) error {
	settled, err := stake.Settled(winner, moved, at)
	if err != nil {
		return err //nolint:wrapcheck // the stake names it.
	}
	return u.Desk.Keep(ctx, settled) //nolint:wrapcheck // the desk names it.
}

func settlingOf(in In, won []clicks.Won, at time.Time) []ledger.Event {
	events := make([]ledger.Event, 0, len(won))
	for _, award := range won {
		if len(award.Tiles) == 0 {
			continue
		}
		events = append(events, ledger.Settling{
			Stake: in.Stake, Account: award.Account.String(), Country: in.Winner, At: at, Moved: award.Tiles,
		})
	}
	return events
}

package settle_stakes_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

type Tiles interface {
	During(write func(on clicks.Stage))
	Settle(stake clicks.StakeID, country string, divide clicks.Divide) ([]clicks.Won, error)
	Flush(ctx context.Context) error
}

type Events interface {
	Append(on clicks.Stage, event ledger.Event)
	Flush(ctx context.Context) error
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
		u.Tiles.During(func(on clicks.Stage) {
			moved, err = u.settle(ctx, on, in, settlement, stake)
		})
		return err
	})
	if err != nil {
		return 0, err //nolint:wrapcheck // the desk names it.
	}
	return moved, nil
}

func (u UseCase) settle(ctx context.Context, on clicks.Stage, in In, settlement stakes.Settlement, stake stakes.Stake) (int, error) {
	won, err := u.Tiles.Settle(in.Stake, in.Winner, settlement.Divide)
	if err != nil {
		return 0, fmt.Errorf("could not settle the tiles: %w", err)
	}
	at := u.Desk.Clock.Now()
	moved := 0
	for _, award := range won {
		if len(award.Tiles) == 0 {
			continue
		}
		u.Events.Append(on, ledger.Settling{
			Stake: in.Stake, Account: award.Account.String(), Country: in.Winner, At: at, Moved: award.Tiles,
		})
		moved += len(award.Tiles)
	}
	if err := u.Events.Flush(ctx); err != nil {
		return 0, fmt.Errorf("could not keep the settlement's events: %w", err)
	}
	if err := u.Tiles.Flush(ctx); err != nil {
		return 0, fmt.Errorf("could not keep the settled tiles: %w", err)
	}
	settled, err := stake.Settled(in.Winner, moved, at)
	if err != nil {
		return 0, err //nolint:wrapcheck // the stake names it.
	}
	return moved, u.Desk.Keep(ctx, settled) //nolint:wrapcheck // the desk names it.
}

package transfer_tiles_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type Tiles interface {
	Transfer(
		ctx context.Context, transfer clicks.TransferID, locks []clicks.LockID, board clicks.BoardName, items []clicks.Handover,
		commit clicks.CommitTransfer,
	) ([]clicks.Given, error)
}

type Events interface {
	AppendWith(ctx context.Context, on clicks.Stage, tx cpatomic.Transactioner, keep func(context.Context) ([]ledger.Event, error)) error
}

type In struct {
	Transfer locks.TransferID
	Locks    []locks.ID
	Board    clicks.BoardName
	Items    []clicks.Handover
}

type UseCase struct {
	Desk   locks.Desk
	Tiles  Tiles
	Events Events
	Tx     cpatomic.Transactioner
	Flags  clicks.Flags
}

func (u UseCase) Execute(ctx context.Context, in In) (int, error) {
	if err := locks.CheckTransfer(in.Locks, in.Items); err != nil {
		return 0, err //nolint:wrapcheck // the rule names it.
	}
	// A transfer asked again answers what it moved, even when a flag it gave tiles to closed since.
	if moved, found, err := u.kept(ctx, in.Transfer); err != nil || found {
		return moved, err
	}
	moved := 0
	err := u.Desk.Hold(func() error {
		done, found, err := u.kept(ctx, in.Transfer)
		if err != nil || found {
			moved = done
			return err
		}
		// Under the desk: a retry whose first try still commits must read its kept transfer, not a flag closed since.
		if err := u.checkFlags(ctx, in.Items); err != nil {
			return err
		}
		held, err := u.open(ctx, in.Locks)
		if err != nil {
			return err
		}
		moved, err = u.transfer(ctx, in, held)
		return err
	})
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return 0, fmt.Errorf("%w: %w", clicks.ErrWorldBusy, err)
	}
	if err != nil {
		return 0, err //nolint:wrapcheck // the steps name it.
	}
	return moved, nil
}

func (u UseCase) kept(ctx context.Context, transfer locks.TransferID) (int, bool, error) {
	done, found, err := u.Desk.Store.Transfer(ctx, transfer)
	if err != nil {
		return 0, false, fmt.Errorf("could not read transfer %s: %w", transfer, err)
	}
	if !found {
		return 0, false, nil
	}
	return done.TakeSnapshot().Moved, true, nil
}

func (u UseCase) checkFlags(ctx context.Context, items []clicks.Handover) error {
	checked := cpcolls.NewSet[string]()
	for _, item := range items {
		if checked.Contains(item.Country) {
			continue
		}
		if err := clicks.CheckFlag(ctx, u.Flags, item.Country); err != nil {
			return fmt.Errorf("could not check flag %q: %w", item.Country, err)
		}
		checked.Add(item.Country)
	}
	return nil
}

func (u UseCase) open(ctx context.Context, ids []locks.ID) ([]locks.Lock, error) {
	held := make([]locks.Lock, len(ids))
	for i, id := range ids {
		lock, found, err := u.Desk.Store.Lock(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("could not read lock %s: %w", id, err)
		}
		if !found {
			return nil, fmt.Errorf("%w: %s", locks.ErrUnknown, id)
		}
		if err := lock.CheckOpen(); err != nil {
			return nil, err //nolint:wrapcheck // the lock names it.
		}
		held[i] = lock
	}
	return held, nil
}

func (u UseCase) transfer(ctx context.Context, in In, held []locks.Lock) (int, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Second)
	defer cancel()
	at := u.Desk.Clock.Now()
	moved := 0
	commit := func(ctx context.Context, on clicks.Stage, given []clicks.Given, save func(context.Context) error) error {
		return u.Events.AppendWith(ctx, on, u.Tx, func(ctx context.Context) ([]ledger.Event, error) {
			moved = 0
			for _, gift := range given {
				moved += len(gift.Tiles)
			}
			// Before save takes the world lock, whose 500 ms a loaded machine spent on these rows alone.
			if err := u.keep(ctx, in.Transfer, held, moved, at); err != nil {
				return nil, err
			}
			if err := save(ctx); err != nil {
				return nil, err
			}
			return transferringOf(in.Transfer, given, at), nil
		})
	}
	if _, err := u.Tiles.Transfer(ctx, in.Transfer, in.Locks, in.Board, in.Items, commit); err != nil {
		return 0, fmt.Errorf("could not transfer the tiles: %w", err)
	}
	return moved, nil
}

func (u UseCase) keep(ctx context.Context, transfer locks.TransferID, held []locks.Lock, moved int, at time.Time) error {
	freed := make([]locks.Lock, len(held))
	for i, lock := range held {
		freed[i] = lock.Freed(at)
	}
	if err := u.Desk.Store.Save(ctx, freed...); err != nil {
		return fmt.Errorf("could not keep the locks of transfer %s freed: %w", transfer, err)
	}
	if err := u.Desk.Store.SaveTransfer(ctx, locks.Transferred(transfer, moved, at)); err != nil {
		return fmt.Errorf("could not keep transfer %s: %w", transfer, err)
	}
	return nil
}

func transferringOf(transfer locks.TransferID, given []clicks.Given, at time.Time) []ledger.Event {
	events := make([]ledger.Event, 0, len(given))
	for _, gift := range given {
		events = append(events, ledger.Transferring{
			Transfer: transfer, From: gift.From.String(), Account: gift.To.String(), Country: gift.Country, At: at, Moved: gift.Tiles,
		})
	}
	return events
}

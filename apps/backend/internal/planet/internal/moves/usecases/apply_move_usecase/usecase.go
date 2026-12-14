package apply_move_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	Pending(ctx context.Context) (moves.Move, bool, error)
	Save(ctx context.Context, move moves.Move) error
}

type Map interface {
	During(write func(on clicks.Stage))
	MoveHeld(account moves.AccountID, flag string) ([]clicks.Recolored, error)
	Flush(ctx context.Context) error
}

type Ledger interface {
	Append(on clicks.Stage, event ledger.Event)
	Flush(ctx context.Context) error
}

type Executor interface {
	Execute(ctx context.Context) (Out, error)
}

type Outcome int

const (
	Idle Outcome = iota
	Waiting
	Applied
	Dropped
)

type Out struct {
	Move    moves.Move
	Outcome Outcome
	Tiles   int
}

func (o Out) Ended() bool {
	return o.Outcome == Applied || o.Outcome == Dropped
}

const endTimeout = 10 * time.Second

func New(store Store, tiles Map, events Ledger, locked func() bool, clock cptime.Clock) *UseCase {
	return &UseCase{store: store, tiles: tiles, events: events, locked: locked, clock: clock}
}

// One runner only: a move it repainted but could not end is ended at its next run, whatever its day.
type UseCase struct {
	store  Store
	tiles  Map
	events Ledger
	locked func() bool
	clock  cptime.Clock

	ending *Out
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) (Out, error) {
	if u.ending == nil {
		move, found, err := u.store.Pending(ctx)
		if err != nil {
			return Out{}, fmt.Errorf("failed to read the next pending move: %w", err)
		}
		if !found {
			return Out{Outcome: Idle}, nil
		}
		out, err := u.repaint(move)
		if err != nil || out.Outcome == Waiting {
			return out, err
		}
		u.ending = &out
	}

	// A stop must not cut a repaint from its flush and its end.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), endTimeout)
	defer cancel()
	out, err := u.end(ctx, *u.ending)
	if err != nil {
		return out, err
	}
	u.ending = nil
	return out, nil
}

func (u *UseCase) end(ctx context.Context, out Out) (Out, error) {
	ended := out.Move.Dropped()
	if out.Outcome == Applied {
		if err := u.flush(ctx); err != nil {
			return out, err
		}
		ended = out.Move.Applied()
	}
	if err := u.store.Save(ctx, ended); err != nil {
		return out, fmt.Errorf("failed to keep the end of the move: %w", err)
	}
	out.Move = ended
	return out, nil
}

func (u *UseCase) repaint(move moves.Move) (Out, error) {
	kept := move.TakeSnapshot()
	out := Out{Move: move, Outcome: Waiting}
	var err error
	u.tiles.During(func(on clicks.Stage) {
		if move.Overdue(u.clock.Now()) {
			out.Outcome = Dropped
			return
		}
		if on.Map != clicks.World || u.locked() {
			return
		}
		var moved []clicks.Recolored
		moved, err = u.tiles.MoveHeld(kept.Account, kept.Flag)
		if err != nil {
			return
		}
		if len(moved) > 0 {
			u.events.Append(on, ledger.Moving{
				Scope: kept.Scope, Account: kept.Account.String(), Country: kept.Flag, At: u.clock.Now(), Moved: moved,
			})
		}
		out.Outcome, out.Tiles = Applied, len(moved)
	})
	if errors.Is(err, clicks.ErrWorldBusy) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("failed to repaint the tiles of %s: %w", kept.Account, err)
	}
	return out, nil
}

// The ledger first: a stop between the two flushes records the move twice at the next boot, rather than never.
func (u *UseCase) flush(ctx context.Context) error {
	if err := u.events.Flush(ctx); err != nil {
		return fmt.Errorf("failed to flush the event of the move: %w", err)
	}
	if err := u.tiles.Flush(ctx); err != nil {
		return fmt.Errorf("failed to flush the moved tiles: %w", err)
	}
	return nil
}

package apply_move_usecase

import (
	"cmp"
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
	Pending(ctx context.Context, most int) ([]moves.Move, error)
	Save(ctx context.Context, move moves.Move) error
}

type Map interface {
	During(write func(on clicks.Stage))
	MoveHeld(account moves.AccountID, flag string, stale time.Time) ([]clicks.Recolored, error)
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

const (
	endTimeout  = 10 * time.Second
	pendingRead = 100
)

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
	read   map[sighting]time.Time
}

type sighting struct {
	account moves.AccountID
	season  string
}

func sightingOf(move moves.Move) sighting {
	kept := move.TakeSnapshot()
	return sighting{account: kept.Account, season: kept.Season}
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) (Out, error) {
	if u.ending == nil {
		pending, err := u.store.Pending(ctx, pendingRead)
		if err != nil {
			return Out{}, fmt.Errorf("failed to read the pending moves: %w", err)
		}
		u.sight(pending)
		if len(pending) == 0 {
			return Out{Outcome: Idle}, nil
		}
		out, err := u.repaint(pending)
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

// The read saw the answer's commit: a play begun after it reads the destination as its account's flag.
func (u *UseCase) sight(pending []moves.Move) {
	now := u.clock.Now()
	read := make(map[sighting]time.Time, len(pending))
	for _, move := range pending {
		key := sightingOf(move)
		read[key] = cmp.Or(u.read[key], now)
	}
	u.read = read
}

// A move waits for the plays of its account begun before the runner first read it, and the moves after it go first.
func (u *UseCase) repaint(pending []moves.Move) (Out, error) {
	out := Out{Move: pending[0], Outcome: Waiting}
	var err error
	u.tiles.During(func(on clicks.Stage) {
		now := u.clock.Now()
		for _, move := range pending {
			if move.Overdue(now) {
				out = Out{Move: move, Outcome: Dropped}
				return
			}
		}
		if on.Map != clicks.World || u.locked() {
			return
		}
		for _, move := range pending {
			kept := move.TakeSnapshot()
			moved, moveErr := u.tiles.MoveHeld(kept.Account, kept.Flag, u.read[sightingOf(move)])
			if errors.Is(moveErr, clicks.ErrWorldBusy) {
				continue
			}
			if moveErr != nil {
				out, err = Out{Move: move, Outcome: Waiting}, fmt.Errorf("failed to repaint the tiles of %s: %w", kept.Account, moveErr)
				return
			}
			if len(moved) > 0 {
				u.events.Append(on, ledger.Moving{
					Scope: kept.Scope, Account: kept.Account.String(), Country: kept.Flag, At: now, Moved: moved,
				})
			}
			out = Out{Move: move, Outcome: Applied, Tiles: len(moved)}
			return
		}
	})
	return out, err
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

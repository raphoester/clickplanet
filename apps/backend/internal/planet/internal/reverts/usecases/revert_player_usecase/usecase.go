package revert_player_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

type Ledger interface {
	Flush(ctx context.Context) error
	Forget(caller ledger.Caller, read ledger.Span)
}

// World reads the world's ledger from its last blank map, every board, and answers the positions it read.
type World interface {
	Replay(ctx context.Context, start func(first clicks.Stage) ledger.Replayed) (ledger.Span, error)
}

// ErrArenaPlays is a revert asked while an arena's map plays: the world's waits aside, and Forget would hide its takes
// the revert did not undo.
var (
	ErrArenaPlays = errors.New("a revert waits for the world's map: an arena's plays")
	ErrMapChanged = errors.New("the map in play changed as the revert ran")
)

type Map interface {
	// During prevents a reset or a change of map or board for the duration of a batch.
	During(write func(clicks.Stage))
	Version() clicks.MapVersion
	Owner(tile uint32) (string, bool)
	Shields(tile uint32) int
	Restore(ctx context.Context, restorations []clicks.Restoration) (int, error)
	Flush(ctx context.Context) error
}

type In struct {
	Scope   string
	Account string
	DryRun  bool
}

type Out struct {
	Scope    string
	Account  string
	Touched  int
	Held     int
	Restored int
	Shields  int
}

func New(ledger Ledger, world World, tiles Map, pace clicks.Pacing) *UseCase {
	return &UseCase{ledger: ledger, world: world, tiles: tiles, pacing: pace}
}

type UseCase struct {
	ledger Ledger
	world  World
	tiles  Map
	pacing clicks.Pacing
}

func (u *UseCase) Execute(ctx context.Context, in In) (Out, error) {
	caller, err := ledger.ParseCaller(in.Scope, in.Account)
	if err != nil {
		return Out{}, fmt.Errorf("cannot revert: %w", err)
	}
	if u.pacing.Batch <= 0 {
		return Out{}, errors.New("revert batch must be positive")
	}

	var playing clicks.Stage
	var epoch uint32
	u.tiles.During(func(on clicks.Stage) {
		playing, epoch = on, u.tiles.Version().Epoch
	})
	if playing.Map != clicks.World {
		return Out{}, fmt.Errorf("%w: %s", ErrArenaPlays, playing.Map)
	}

	// A second revert can start before the ledger's next tick. Its replay must see the first revert's
	// forgotten marks or it may restore the very paint that revert removed.
	flushCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	err = u.ledger.Flush(flushCtx)
	cancel()
	if err != nil {
		return Out{}, fmt.Errorf("failed to flush the ledger before replay: %w", err)
	}

	var undoing *ledger.Undoing
	read, err := u.world.Replay(ctx, func(first clicks.Stage) ledger.Replayed {
		undoing = ledger.NewUndoing(caller, first)
		return undoing
	})
	if err != nil {
		return Out{}, fmt.Errorf("failed to read the world's ledger: %w", err)
	}
	if err := u.check(ctx, epoch); err != nil {
		return Out{}, err
	}

	restorations, touched, err := undoing.Restorations(u.tiles, playing)
	if err != nil {
		return Out{}, fmt.Errorf("failed to plan tile restorations: %w", err)
	}
	out := Out{Scope: caller.Scope, Account: caller.Account, Touched: touched, Held: len(restorations)}
	for _, restoration := range restorations {
		out.Shields += restoration.ShieldsBack()
	}

	if in.DryRun {
		return out, u.check(ctx, epoch)
	}

	for len(restorations) > 0 {
		batch := restorations[:min(u.pacing.Batch, len(restorations))]
		restorations = restorations[len(batch):]

		err := u.during(ctx, epoch, func() error {
			restored, err := u.tiles.Restore(ctx, batch)
			out.Restored += restored
			if err != nil {
				return fmt.Errorf("failed to restore tiles: %w", err)
			}
			return nil
		})
		if err != nil {
			return out, err
		}

		if len(restorations) > 0 {
			if err := u.pacing.Wait(ctx); err != nil {
				return out, fmt.Errorf("revert %w", err)
			}
		}
	}

	// A map change can happen after the last batch, or when there were no tiles to give back.
	err = u.during(ctx, epoch, func() error {
		u.ledger.Forget(caller, read)
		return nil
	})
	return out, err
}

// Hold the stage lock only for the check and write, never for a replay or a pacing pause.
func (u *UseCase) during(ctx context.Context, epoch uint32, write func() error) error {
	var err error
	u.tiles.During(func(clicks.Stage) {
		if err = u.check(ctx, epoch); err == nil {
			err = write()
		}
	})
	return err
}

func (u *UseCase) check(ctx context.Context, epoch uint32) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("revert stopped: %w", err)
	}
	if current := u.tiles.Version().Epoch; current != epoch {
		return fmt.Errorf("%w: epoch %d, now %d", ErrMapChanged, epoch, current)
	}
	return nil
}

// Flush waits for both effects of a completed revert before the runner records success. No stage
// lock spans a database write. A switch, arena or reset saves the outgoing map before replacing it.
func (u *UseCase) Flush(ctx context.Context) error {
	if err := u.tiles.Flush(ctx); err != nil {
		return fmt.Errorf("failed to flush restored tiles: %w", err)
	}
	if err := u.ledger.Flush(ctx); err != nil {
		return fmt.Errorf("failed to flush forgotten takes: %w", err)
	}
	return nil
}

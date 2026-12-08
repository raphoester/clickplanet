package ledger

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpipscope"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNotTheWorld = errors.New("tiles move on the world's map alone: an arena's plays")

type Recolors interface {
	Recolor(ctx context.Context, account cpsession.AccountID, flag string, most int) ([]clicks.Recolored, error)
}

func NewMoveRecording(tiles Recolors, stages Stages, events Storage, pacing clicks.Pacing, clock cptime.Clock) MoveRecording {
	return MoveRecording{tiles: tiles, stages: stages, events: events, pacing: pacing, clock: clock}
}

// MoveRecording moves every tile an account holds to a flag, a batch at a time so no stream falls behind, and records
// it as one event, on the one stage it ran on.
type MoveRecording struct {
	tiles  Recolors
	stages Stages
	events Storage
	pacing clicks.Pacing
	clock  cptime.Clock
}

// Move answers the tiles moved, the ones before a failure too, which it records.
func (r MoveRecording) Move(ctx context.Context, account cpsession.AccountID, flag string) (int, error) {
	if r.pacing.Batch <= 0 {
		return 0, errors.New("a move's batch must be positive")
	}
	var (
		moved []clicks.Recolored
		err   error
	)
	r.stages.During(func(on clicks.Stage) {
		if on.Map != clicks.World {
			err = fmt.Errorf("%w: %s", ErrNotTheWorld, on.Map)
			return
		}
		moved, err = r.recolor(ctx, account, flag)
		if len(moved) > 0 {
			r.events.Append(on, Moving{
				Scope: cpipscope.Of(cpctx.GetSourceIP(ctx)), Account: account.String(), Country: flag, At: r.clock.Now(),
				Moved: moved,
			})
		}
	})
	return len(moved), err
}

func (r MoveRecording) recolor(ctx context.Context, account cpsession.AccountID, flag string) ([]clicks.Recolored, error) {
	var moved []clicks.Recolored
	for {
		batch, err := r.tiles.Recolor(ctx, account, flag, r.pacing.Batch)
		moved = append(moved, batch...)
		if err != nil {
			return moved, fmt.Errorf("failed to move tiles to %s: %w", flag, err)
		}
		if len(batch) < r.pacing.Batch {
			return moved, nil
		}
		if err := r.pacing.Wait(ctx); err != nil {
			return moved, fmt.Errorf("the move %w", err)
		}
	}
}

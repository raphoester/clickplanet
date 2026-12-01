// Package save_scenario_usecase saves a scenario whole, checked whole, or with a dry run says what the save would
// change and every refusal, saving nothing. Each running sequence reads the edit at its next step.
package save_scenario_usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	Scenario(ctx context.Context, name scenarios.Name) (scenarios.Scenario, error)
	Save(ctx context.Context, scenario scenarios.Scenario, at time.Time) error
}

type Sequences interface {
	Running(ctx context.Context) ([]sequences.Sequence, error)
}

func New(store Store, running Sequences, clock cptime.Clock) UseCase {
	return UseCase{store: store, running: running, clock: clock}
}

type UseCase struct {
	store   Store
	running Sequences
	clock   cptime.Clock
}

type In struct {
	Scenario scenarios.Snapshot
	DryRun   bool
}

type Out struct {
	Changes  []string
	Refusals []string
	// The running sequences that read the edit at their next step, and those of them waiting on a step it removes.
	Running, Ending int
}

func (u UseCase) Execute(ctx context.Context, in In) (Out, error) {
	out := Out{Refusals: in.Scenario.Refusals()}
	before, err := u.store.Scenario(ctx, in.Scenario.Name)
	switch {
	case errors.Is(err, scenarios.ErrUnknownScenario):
	case err != nil:
		return Out{}, err //nolint:wrapcheck // the store names it.
	default:
		out.Changes = scenarios.Changes(before.TakeSnapshot(), in.Scenario)
	}
	if err != nil {
		out.Changes = scenarios.Changes(scenarios.Snapshot{}, in.Scenario)
	}

	running, err := u.running.Running(ctx)
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the store names it.
	}
	for _, sequence := range running {
		if sequence.Scenario() != in.Scenario.Name {
			continue
		}
		out.Running++
		if sequence.Step() >= len(in.Scenario.Steps) {
			out.Ending++
		}
	}

	if in.DryRun {
		return out, nil
	}
	if len(out.Refusals) > 0 {
		return out, fmt.Errorf("%w: %s", scenarios.ErrInvalidScenario, strings.Join(out.Refusals, "; "))
	}
	scenario, err := in.Scenario.Restore()
	if err != nil {
		return out, err //nolint:wrapcheck // the rules name it.
	}
	if err := u.store.Save(ctx, scenario, u.clock.Now()); err != nil {
		return out, err //nolint:wrapcheck // the store names it.
	}
	return out, nil
}

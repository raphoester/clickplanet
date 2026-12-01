// Package list_due_usecase is the mails due next, for the operator: each running sequence's step by its due time.
package list_due_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Scenarios interface {
	All(ctx context.Context) ([]scenarios.Scenario, error)
}

type Sequences interface {
	Running(ctx context.Context) ([]sequences.Sequence, error)
}

func New(store Scenarios, running Sequences, sale sales.Reader, clock cptime.Clock) UseCase {
	return UseCase{store: store, running: running, sale: sale, clock: clock}
}

type UseCase struct {
	store   Scenarios
	running Sequences
	sale    sales.Reader
	clock   cptime.Clock
}

func (u UseCase) Execute(ctx context.Context, within time.Duration) ([]rounds.Due, error) {
	facts := rounds.Facts{Now: u.clock.Now()}
	var err error
	if facts.Scenarios, err = u.store.All(ctx); err != nil {
		return nil, fmt.Errorf("failed to read the scenarios: %w", err)
	}
	if facts.Running, err = u.running.Running(ctx); err != nil {
		return nil, err //nolint:wrapcheck // the store names it.
	}
	if facts.Sale, err = u.sale.Sale(ctx); err != nil {
		return nil, err //nolint:wrapcheck // the adapter names it.
	}
	return rounds.DueWithin(facts, within), nil
}

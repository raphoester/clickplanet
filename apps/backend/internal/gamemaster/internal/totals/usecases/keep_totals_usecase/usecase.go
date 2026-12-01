package keep_totals_usecase

import (
	"context"
	"fmt"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/totals"
)

type Plans interface {
	Plan(ctx context.Context) (moments.Plan, error)
}

type Store interface {
	Kept(ctx context.Context) ([]season.Number, error)
	Keep(ctx context.Context, number season.Number, totals *planetv1.LedgerTotals) error
}

// Ledger is planet's totals over a season's window.
type Ledger interface {
	Totals(ctx context.Context, window season.Window) (*planetv1.LedgerTotals, error)
}

type Executor interface {
	Execute(ctx context.Context) ([]season.Number, error)
}

// Planet reads a season's rows in a few seconds.
const askTimeout = 2 * time.Minute

func New(plans Plans, store Store, ledger Ledger) *UseCase {
	return &UseCase{plans: plans, store: store, ledger: ledger}
}

// UseCase keeps each sealed season's totals once, oldest first, so a season's rows can leave planet's ledger.
type UseCase struct {
	plans  Plans
	store  Store
	ledger Ledger
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) ([]season.Number, error) {
	plan, err := u.plans.Plan(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to plan the seasons: %w", err)
	}
	kept, err := u.store.Kept(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store names the read.
	}
	var done []season.Number
	for _, window := range totals.DueOf(plan.Sealed(), kept) {
		if err := u.keep(ctx, window); err != nil {
			return done, err
		}
		done = append(done, window.Number)
	}
	return done, nil
}

func (u *UseCase) keep(ctx context.Context, window season.Window) error {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	read, err := u.ledger.Totals(ctx, window)
	if err != nil {
		return err //nolint:wrapcheck // the adapter names the season.
	}
	return u.store.Keep(ctx, window.Number, read) //nolint:wrapcheck // the store names the season.
}

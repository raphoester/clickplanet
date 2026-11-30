package backfill_takes_by_country_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
)

type Stats interface {
	StatsAfter(ctx context.Context, after accounts.AccountID, limit int) ([]stats.Stats, error)
}

type Projection interface {
	UnfilledBounds(ctx context.Context, accounts []accounts.AccountID) (map[accounts.AccountID]takes_by_country.Bound, error)
	Fill(ctx context.Context, account accounts.AccountID, below takes_by_country.Position, read takes_by_country.LedgerTakes) error
}

type Ledger interface {
	Ledger(ctx context.Context, bounds map[accounts.AccountID]takes_by_country.Bound) (takes_by_country.Ledger, error)
}

type Executor interface {
	Execute(ctx context.Context, dryRun bool) (Backfilled, error)
}

type Backfilled struct {
	Accounts int
	Filled   int
	Skipped  int
}

// Planet's GetAccountTakes takes 500 accounts at most.
const pageSize = 500

type UseCase struct {
	stats      Stats
	projection Projection
	ledger     Ledger
}

var _ Executor = (*UseCase)(nil)

func New(stats Stats, projection Projection, ledger Ledger) *UseCase {
	return &UseCase{stats: stats, projection: projection, ledger: ledger}
}

func (u *UseCase) Execute(ctx context.Context, dryRun bool) (Backfilled, error) {
	var (
		backfilled Backfilled
		after      accounts.AccountID
	)
	for {
		page, err := u.stats.StatsAfter(ctx, after, pageSize)
		if err != nil {
			return backfilled, fmt.Errorf("failed to read a page of stats: %w", err)
		}
		if len(page) == 0 {
			return backfilled, nil
		}
		backfilled.Accounts += len(page)
		if err := u.fill(ctx, stats.AccountsOf(page), dryRun, &backfilled); err != nil {
			return backfilled, err
		}
		if len(page) < pageSize {
			return backfilled, nil
		}
		after = page[len(page)-1].Account()
	}
}

func (u *UseCase) fill(ctx context.Context, page []accounts.AccountID, dryRun bool, backfilled *Backfilled) error {
	bounds, err := u.projection.UnfilledBounds(ctx, page)
	if err != nil {
		return fmt.Errorf("failed to read a page's bounds: %w", err)
	}
	if len(bounds) == 0 {
		return nil
	}
	if dryRun {
		backfilled.Filled += len(bounds)
		return nil
	}

	ledger, err := u.ledger.Ledger(ctx, bounds)
	if err != nil {
		return fmt.Errorf("failed to read a page's takes: %w", err)
	}
	for _, account := range page {
		bound, unfilled := bounds[account]
		if !unfilled {
			continue
		}
		err := u.projection.Fill(ctx, account, ledger.Below(bound), ledger.Of(account))
		switch {
		case errors.Is(err, takes_by_country.ErrHeardBelow):
			backfilled.Skipped++
		case err != nil:
			return fmt.Errorf("failed to fill an account's takes by country: %w", err)
		default:
			backfilled.Filled++
		}
	}
	return nil
}

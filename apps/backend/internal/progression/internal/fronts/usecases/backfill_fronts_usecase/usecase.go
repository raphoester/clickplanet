package backfill_fronts_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
)

type Stats interface {
	StatsAfter(ctx context.Context, after accounts.AccountID, limit int) ([]stats.Stats, error)
}

type Fronts interface {
	Fronts(ctx context.Context, accounts []accounts.AccountID) ([]fronts.Front, error)
	Record(ctx context.Context, account accounts.AccountID, change fronts.Change) error
}

type Ledger interface {
	Ledger(ctx context.Context, bounds map[accounts.AccountID]fronts.Bound) (fronts.Ledger, error)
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
	stats  Stats
	fronts Fronts
	ledger Ledger
}

var _ Executor = (*UseCase)(nil)

func New(stats Stats, fronts Fronts, ledger Ledger) *UseCase {
	return &UseCase{stats: stats, fronts: fronts, ledger: ledger}
}

// Execute fills every account's front with planet's ledger, below the first take a fact told. An account that took a
// tile below its bound while the ledger was read is skipped, and filled by the next run.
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
	read, err := u.fronts.Fronts(ctx, page)
	if err != nil {
		return fmt.Errorf("failed to read a page of fronts: %w", err)
	}
	bounds := map[accounts.AccountID]fronts.Bound{}
	for i, front := range read {
		if front.Unfilled() {
			bounds[page[i]] = front.Bound()
		}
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
		err := u.fronts.Record(ctx, account, ledger.Filling(account, bound))
		switch {
		case errors.Is(err, fronts.ErrHeardBelow):
			backfilled.Skipped++
		case err != nil:
			return fmt.Errorf("failed to fill an account's front: %w", err)
		default:
			backfilled.Filled++
		}
	}
	return nil
}

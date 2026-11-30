package postgres_ledger_positions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// A write reads its time before it takes the ledger's lock: positions follow time to a few milliseconds.
const slack = time.Minute

// From is a position no event at or after a time comes before: a read from it skips the events of before.
func From(ctx context.Context, db cppg.Querier, at time.Time) (ledger.Position, error) {
	if at.IsZero() {
		return 0, nil
	}
	return firstAtOrAfter(ctx, db, at.Add(-slack))
}

// Until is a position no event before a time comes at or after: a read up to it skips the events of after.
func Until(ctx context.Context, db cppg.Querier, at time.Time) (ledger.Position, error) {
	return firstAtOrAfter(ctx, db, at.Add(slack))
}

func firstAtOrAfter(ctx context.Context, db cppg.Querier, at time.Time) (ledger.Position, error) {
	var end int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(max(position) + 1, 0) FROM ledger_events`).Scan(&end); err != nil {
		return 0, fmt.Errorf("failed to read the ledger's end: %w", err)
	}
	low, high := int64(0), end
	for low < high {
		middle := low + (high-low)/2
		var (
			position int64
			takenAt  time.Time
		)
		err := db.QueryRowContext(ctx,
			`SELECT position, taken_at FROM ledger_events WHERE position >= $1 ORDER BY position LIMIT 1`, middle,
		).Scan(&position, &takenAt)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			high = middle
		case err != nil:
			return 0, fmt.Errorf("failed to read the ledger at %d: %w", middle, err)
		case takenAt.Before(at):
			low = position + 1
		default:
			high = middle
		}
	}
	return ledger.Position(low), nil //nolint:gosec // CHECK (position >= 0).
}

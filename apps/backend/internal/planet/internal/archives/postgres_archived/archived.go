package postgres_archived

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// Before is the time of the last reset ordered to R2: a read that starts before it needs rows that may have left the
// ledger. The zero time when none was ordered.
func Before(ctx context.Context, db cppg.Querier) (time.Time, error) {
	var at sql.NullTime
	if err := db.QueryRowContext(ctx, `
		SELECT max(resets.at) FROM ledger_archive_orders orders JOIN map_resets resets ON resets.id = orders.reset
	`).Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("failed to read the last reset ordered to R2: %w", err)
	}
	return at.Time.UTC(), nil
}

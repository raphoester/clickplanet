package season_replay_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Snapshots interface {
	Open(ctx context.Context, key replays.Key) (replays.Snapshot, error)
}

func NewPostgresQuery(db cppg.Conn, snapshots Snapshots) *PostgresQuery {
	return &PostgresQuery{db: db, snapshots: snapshots}
}

type PostgresQuery struct {
	db        cppg.Conn
	snapshots Snapshots
}

// Snapshot is none for a season not sealed yet, nor for a finale it did not have.
func (q *PostgresQuery) Snapshot(ctx context.Context, part replays.Part) (replays.Snapshot, error) {
	var key string
	err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT object_key FROM season_replays
		WHERE season = $1 AND part = CASE WHEN $2 THEN 'finale' ELSE 'season' END::replay_part
	`, int64(part.Season), part.Finale).Scan(&key)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return replays.Snapshot{}, fmt.Errorf("season %d (finale %t): %w", part.Season, part.Finale, replays.ErrNotBuilt)
	case err != nil:
		return replays.Snapshot{}, fmt.Errorf("failed to read where the replay of season %d is: %w", part.Season, err)
	}
	return q.snapshots.Open(ctx, replays.Key(key)) //nolint:wrapcheck // the bucket names the key.
}

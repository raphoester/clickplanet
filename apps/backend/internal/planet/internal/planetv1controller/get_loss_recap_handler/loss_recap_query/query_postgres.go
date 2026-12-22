package loss_recap_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"iter"
	"math"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_positions"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	// The ledger's 72 hours in memory: the operator's tools read no further back either.
	longestAway = 72 * time.Hour
	// Each replay builds a map of changed tiles. Bound the memory used by simultaneous returns.
	readsAtOnce = 2
)

type Tiles interface {
	Stage() clicks.Stage
	StateBatchDense(start uint32, end uint32) (clicks.DenseBatch, error)
}

type Ledger interface {
	SavedEntries(from ledger.Position) (ledger.Position, iter.Seq[ledger.Entry])
}

type Eras interface {
	Latest(ctx context.Context, played clicks.MapID) (eras.Era, error)
}

type Resets interface {
	After(ctx context.Context, at time.Time) ([]resets.Reset, error)
}

func NewPostgresQuery(db cppg.Conn, tiles Tiles, kept Ledger, ground Ground, eras Eras, resets Resets, clock cptime.Clock) *PostgresQuery {
	return &PostgresQuery{
		db: db, tiles: tiles, kept: kept, ground: ground, eras: eras, resets: resets, clock: clock,
		reading: make(chan struct{}, readsAtOnce),
	}
}

type PostgresQuery struct {
	db     cppg.Conn
	tiles  Tiles
	kept   Ledger
	ground Ground
	eras   Eras
	resets Resets
	clock  cptime.Clock

	reading chan struct{}
}

func (q *PostgresQuery) Recap(
	ctx context.Context, account allegiances.Account, flag string, since time.Time,
) (*planetv1.GetLossRecapResponse, error) {
	nothing := &planetv1.GetLossRecapResponse{}
	since = latest(since, q.clock.Now().Add(-longestAway))
	if account == allegiances.NoAccount || flag == "" || since.After(q.clock.Now()) || q.tiles.Stage().Map != clicks.World {
		return nothing, nil
	}
	played, err := q.playedSince(ctx, account, flag, since)
	if err != nil || !played {
		return nothing, err
	}
	world, err := q.eras.Latest(ctx, clicks.World)
	if err != nil {
		return nil, fmt.Errorf("failed to read the board the world plays: %w", err)
	}
	unbroken, err := q.unbroken(ctx, since)
	if err != nil || !unbroken || world.StartedAt.After(since) {
		return nothing, err
	}
	scale, err := cpboards.ScaleOf(string(world.Board.Name))
	if err != nil {
		return nil, fmt.Errorf("failed to scale to the world's board: %w", err)
	}

	select {
	case q.reading <- struct{}{}:
		defer func() { <-q.reading }()
	case <-ctx.Done():
		return nil, fmt.Errorf("stopped waiting to read the ledger: %w", ctx.Err())
	}
	now, err := q.tiles.StateBatchDense(1, math.MaxUint32)
	if err != nil {
		return nil, fmt.Errorf("failed to read the map: %w", err)
	}
	read := newLosses(since, world.Stage())
	if err := q.replay(ctx, read, since); err != nil {
		return nil, err
	}
	recap := read.recap(flag, now, q.ground, scale)
	if recap == nil {
		return nothing, nil
	}
	recap.Board = string(world.Board.Name)
	return &planetv1.GetLossRecapResponse{Recap: recap}, nil
}

func latest(a, b time.Time) time.Time {
	if a.Before(b) {
		return b
	}
	return a
}

func (q *PostgresQuery) playedSince(ctx context.Context, account allegiances.Account, flag string, since time.Time) (bool, error) {
	var (
		held      string
		changedAt sql.NullTime
	)
	err := q.db.On(ctx).QueryRowContext(ctx, `SELECT flag, changed_at FROM allegiances WHERE account = $1`, string(account)).
		Scan(&held, &changedAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("failed to read the allegiance of %s: %w", account, err)
	}
	return held == flag && !changedAt.Time.After(since), nil
}

// No reset and no arena since: the world's map now is the one played then.
func (q *PostgresQuery) unbroken(ctx context.Context, since time.Time) (bool, error) {
	after, err := q.resets.After(ctx, since)
	if err != nil {
		return false, fmt.Errorf("failed to read the map's resets: %w", err)
	}
	var arena bool
	if err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM arenas WHERE opened_at > $1) OR EXISTS (SELECT 1 FROM closed_arenas WHERE closed_at > $1)`,
		since).Scan(&arena); err != nil {
		return false, fmt.Errorf("failed to read the arenas: %w", err)
	}
	return len(after) == 0 && !arena, nil
}

const events = `
	SELECT map, board, kind, tile, country, previous, taken_at, payload, forgotten
	FROM ledger_events
	WHERE position >= $1 AND position < $2
	ORDER BY position
`

func (q *PostgresQuery) replay(ctx context.Context, read *losses, since time.Time) error {
	from, err := postgres_ledger_positions.From(ctx, q.db.On(ctx), since)
	if err != nil {
		return fmt.Errorf("failed to find the ledger's first event since %s: %w", since, err)
	}
	// Keep the same start position, including the slack before since that seeds the erasure.
	// Retention or the event cap can leave part of the window only in PostgreSQL.
	head, entries := q.kept.SavedEntries(from)
	if from < head {
		if err := q.prefix(ctx, read, from, head); err != nil {
			return err
		}
	}
	for entry := range entries {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("stopped reading the ledger: %w", err)
		}
		if err := read.record(entry); err != nil {
			return err
		}
	}
	return nil
}

func (q *PostgresQuery) prefix(ctx context.Context, read *losses, from, head ledger.Position) error {
	rows, err := q.db.On(ctx).QueryContext(ctx, events, int64(from), int64(head)) //nolint:gosec // positions fit.
	if err != nil {
		return fmt.Errorf("failed to read the ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var entry ledger.Entry
		if err := rows.Scan(&entry.Stage.Map, &entry.Stage.Board, &entry.Kind, &entry.Tile, &entry.Country, &entry.Previous,
			&entry.At, &entry.Payload, &entry.Forgotten); err != nil {
			return fmt.Errorf("failed to scan an event: %w", err)
		}
		entry.At = entry.At.UTC()
		if err := read.record(entry); err != nil {
			return fmt.Errorf("failed to read an event: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the ledger: %w", err)
	}
	return nil
}

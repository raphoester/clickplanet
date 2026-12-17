package recent_history_query

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrUnavailable = errors.New("no recent map history is ready")

type Tiles interface {
	Stage() clicks.Stage
	StateBatchDense(start uint32, end uint32) (clicks.DenseBatch, error)
}

type Eras interface {
	Covering(ctx context.Context, played clicks.MapID, since, until time.Time) ([]eras.Era, error)
}

func NewPostgresQuery(db cppg.Conn, tiles Tiles, eras Eras, clock cptime.Clock) *PostgresQuery {
	return &PostgresQuery{db: db, tiles: tiles, eras: eras, clock: clock, rest: sleep, requests: make(chan request, 1)}
}

type PostgresQuery struct {
	db    cppg.Conn
	tiles Tiles
	eras  Eras
	clock cptime.Clock
	rest  rest

	mu       sync.Mutex
	kept     *built
	busy     bool
	requests chan request
}

type revision struct {
	forgotten int64
	resets    int64
	resetAt   time.Time
	board     clicks.BoardID
	startedAt time.Time
}

type checkpoint struct {
	before ledger.Position
	hidden []ledger.HiddenPaint
}

type request struct {
	revision
	recent ledger.Recent
	checkpoint
}

type built struct {
	request
	history     *planetv1.MapHistory
	raw, zipped []byte
}

func (q *PostgresQuery) revision(ctx context.Context) (revision, error) {
	var r revision
	err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT COALESCE((SELECT forgetting FROM ledger_forgetting), 0),
			resets.total, resets.latest, board, started_at
		FROM eras CROSS JOIN (SELECT count(*) AS total, COALESCE(max(at), 'epoch') AS latest FROM map_resets) resets
		WHERE map = 'world' ORDER BY started_at DESC LIMIT 1
	`).Scan(&r.forgotten, &r.resets, &r.resetAt, &r.board, &r.startedAt)
	if err != nil {
		return revision{}, fmt.Errorf("failed to read the recent history revision: %w", err)
	}
	r.resetAt, r.startedAt = r.resetAt.UTC(), r.startedAt.UTC()
	return r, nil
}

func (q *PostgresQuery) RecentHistory(ctx context.Context) (*planetv1.MapHistory, time.Time, error) {
	current, err := q.revision(ctx)
	if err != nil {
		return nil, time.Time{}, err
	}
	recent := ledger.RecentAt(q.clock.Now())
	q.mu.Lock()
	defer q.mu.Unlock()
	kept := q.kept
	safe := kept != nil && kept.revision == current
	if !q.busy && (!safe || kept.recent.Until.Before(recent.Until)) {
		req := request{revision: current, recent: recent}
		if safe {
			req.checkpoint = kept.checkpoint
		}
		q.busy = true
		q.requests <- req
	}
	// Older checkpoints still shorten the build, but the page could announce
	// yesterday's loss as today's if it used an arbitrarily old video.
	if !safe || kept.recent.Next().Before(recent.Until) {
		return nil, time.Time{}, ErrUnavailable
	}
	return kept.history, kept.recent.Next(), nil
}

func (q *PostgresQuery) Compressed(raw []byte) ([]byte, bool) {
	q.mu.Lock()
	kept := q.kept
	q.mu.Unlock()
	if kept != nil && bytes.Equal(raw, kept.raw) {
		return kept.zipped, true
	}
	return nil, false
}

func (q *PostgresQuery) Encoded(history *planetv1.MapHistory) ([]byte, bool) {
	q.mu.Lock()
	kept := q.kept
	q.mu.Unlock()
	if kept != nil && history == kept.history {
		return kept.raw, true
	}
	return nil, false
}

func (q *PostgresQuery) Next(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("stopped waiting for a history request: %w", ctx.Err())
	case req := <-q.requests:
		answer, err := q.build(ctx, req)
		q.mu.Lock()
		if err == nil {
			q.kept = answer
		}
		q.busy = false
		q.mu.Unlock()
		return err
	}
}

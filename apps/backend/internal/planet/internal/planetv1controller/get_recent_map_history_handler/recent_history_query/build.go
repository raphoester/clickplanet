package recent_history_query

import (
	"context"
	"fmt"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_positions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func (q *PostgresQuery) build(ctx context.Context, req request) (*built, error) {
	p := newPace(cptime.SystemClock{}, q.rest)
	req.recent = req.recent.Wiped(req.resetAt).Wiped(req.startedAt)
	b := &built{request: req, history: &planetv1.MapHistory{}}
	if !req.recent.Empty() {
		if err := q.rewind(ctx, p, b); err != nil {
			return nil, err
		}
	}
	if err := b.encode(ctx, p); err != nil {
		return nil, err
	}
	current, err := q.revision(ctx)
	if err != nil {
		return nil, err
	}
	if current != req.revision {
		return nil, ErrUnavailable
	}
	if err := q.save(ctx, b); err != nil {
		return nil, err
	}
	return b, p.yield(ctx)
}

func (q *PostgresQuery) rewind(ctx context.Context, p *pace, b *built) error {
	recent := b.recent
	world := clicks.World.On(b.board)
	covering, err := q.eras.Covering(ctx, clicks.World, recent.Since, recent.Until)
	if err != nil {
		return fmt.Errorf("failed to read the world's eras: %w", err)
	}
	start, err := postgres_ledger_positions.From(ctx, q.db.On(ctx), recent.Since)
	if err != nil {
		return fmt.Errorf("failed to find the start of the day: %w", err)
	}
	if err := p.yield(ctx); err != nil {
		return err
	}

	blank := b.resetAt
	if b.startedAt.After(blank) {
		blank = b.startedAt
	}
	if b.before == 0 || b.before > start {
		from, err := postgres_ledger_positions.From(ctx, q.db.On(ctx), blank)
		if err != nil {
			return fmt.Errorf("failed to find the blank map: %w", err)
		}
		b.checkpoint = checkpoint{before: from}
	}
	erasure := ledger.RestoreErasure(world, b.hidden)
	if err := p.yield(ctx); err != nil {
		return err
	}
	if err := q.advance(ctx, p, ledger.Span{From: b.before, Before: start}, world, blank, erasure); err != nil {
		return err
	}
	b.checkpoint = checkpoint{before: start, hidden: erasure.Snapshot(world)}
	rewind, err := ledger.NewRewind(recent.Since, recent.Until, recent.Step, world, erasure)
	if err != nil {
		return fmt.Errorf("failed to start the map's recent history: %w", err)
	}

	// Only the ledger after this snapshot can rewind changes made during the read.
	now, err := q.world(ctx, p, world)
	if err != nil {
		return err
	}
	var end ledger.Position
	if err := q.db.On(ctx).QueryRowContext(ctx, `SELECT COALESCE(max(position) + 1, 0) FROM ledger_events`).Scan(&end); err != nil {
		return fmt.Errorf("failed to read the ledger's end: %w", err)
	}
	if err := p.yield(ctx); err != nil {
		return err
	}
	for from := start; from < end; from += batch {
		page := ledger.Span{From: from, Before: min(from+batch, end)}
		if err := q.page(ctx, page, world, blank, rewind.Record); err != nil {
			return err
		}
		if err := p.yield(ctx); err != nil {
			return err
		}
	}
	b.history, err = frames(ctx, p, recent, rewind, now, covering)
	return err
}

const batch = 320

const events = `
	SELECT map, board, kind, tile, country, previous, taken_at, payload, forgotten
	FROM ledger_events
	WHERE position >= $1 AND position < $2
	ORDER BY position
`

// Until the first forgotten take there is no paint a kept event could cover.
const firstForgotten = `
	SELECT COALESCE(min(position), $2) FROM ledger_events
	WHERE position >= $1 AND position < $2 AND forgotten
`

func (q *PostgresQuery) advance(ctx context.Context, p *pace, span ledger.Span, world clicks.Stage, blank time.Time, erasure *ledger.Erasure) error {
	record := func(entry ledger.Entry) error {
		if _, _, err := erasure.Read(entry); err != nil {
			return fmt.Errorf("failed to advance the erasure: %w", err)
		}
		return nil
	}
	for from := span.From; from < span.Before; {
		if erasure.Empty() {
			before := min(from+1536, span.Before)
			if err := q.db.On(ctx).QueryRowContext(ctx, firstForgotten, int64(from), int64(before)).Scan(&from); err != nil {
				return fmt.Errorf("failed to find forgotten events: %w", err)
			}
			if err := p.yield(ctx); err != nil {
				return err
			}
			if from == before {
				continue
			}
		}
		page := ledger.Span{From: from, Before: min(from+batch, span.Before)}
		if err := q.page(ctx, page, world, blank, record); err != nil {
			return err
		}
		from = page.Before
		if err := p.yield(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (q *PostgresQuery) page(ctx context.Context, page ledger.Span, world clicks.Stage, blank time.Time, record func(ledger.Entry) error) error {
	rows, err := q.db.On(ctx).QueryContext(ctx, events, int64(page.From), int64(page.Before))
	if err != nil {
		return fmt.Errorf("failed to read the ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var entry ledger.Entry
	for rows.Next() {
		if err := rows.Scan(&entry.Stage.Map, &entry.Stage.Board, &entry.Kind, &entry.Tile, &entry.Country, &entry.Previous, &entry.At, &entry.Payload, &entry.Forgotten); err != nil {
			return fmt.Errorf("failed to scan an event: %w", err)
		}
		if entry.Stage != world || entry.At.Before(blank) {
			continue
		}
		entry.At = entry.At.UTC()
		if err := record(entry); err != nil {
			return fmt.Errorf("failed to rewind an event: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the ledger: %w", err)
	}
	return nil
}

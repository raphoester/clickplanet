package postgres_archive_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_positions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

// Store keeps the orders and the files beside the ledger, and reads and deletes the ledger's rows they move.
type Store struct {
	db cppg.Conn
}

// Before is the first position a map reset at a time kept: every row before it is from before the reset.
func (s *Store) Before(ctx context.Context, at time.Time) (ledger.Position, error) {
	return postgres_ledger_positions.From(ctx, s.db.On(ctx), at) //nolint:wrapcheck // From names the read.
}

func (s *Store) Head(ctx context.Context) (ledger.Position, error) {
	var head int64
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT COALESCE((SELECT head FROM ledger_head), 0)`).Scan(&head); err != nil {
		return 0, fmt.Errorf("failed to read the ledger's head: %w", err)
	}
	return ledger.Position(head), nil //nolint:gosec // a position is never negative.
}

func (s *Store) Count(ctx context.Context, before ledger.Position) (archives.Count, error) {
	count := archives.Count{Before: before}
	if err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT (SELECT count(*) FROM ledger_events WHERE position < $1),
			(SELECT COALESCE(sum(rows), 0) FROM ledger_archive_files WHERE before_position <= $1)
	`, int64(before)).Scan(&count.Left, &count.Archived); err != nil { //nolint:gosec // a position fits a bigint.
		return archives.Count{}, fmt.Errorf("failed to count the rows before position %d: %w", before, err)
	}
	return count, nil
}

// Order keeps an order once: the first kept for a reset stays.
func (s *Store) Order(ctx context.Context, order archives.Order) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO ledger_archive_orders (reset, before_position, ordered_at) VALUES ($1, $2, $3)
		ON CONFLICT (reset) DO NOTHING
	`, string(order.Reset), int64(order.Before), order.At); err != nil { //nolint:gosec // a position fits a bigint.
		return fmt.Errorf("failed to keep the order to archive the rows before %q: %w", order.Reset, err)
	}
	return nil
}

// Bound is the position every row before goes: the highest an order kept, 0 for none.
func (s *Store) Bound(ctx context.Context) (ledger.Position, error) {
	var bound int64
	if err := s.db.On(ctx).QueryRowContext(ctx,
		`SELECT COALESCE(max(before_position), 0) FROM ledger_archive_orders`).Scan(&bound); err != nil {
		return 0, fmt.Errorf("failed to read the archive's bound: %w", err)
	}
	return ledger.Position(bound), nil //nolint:gosec // a position is never negative.
}

// First is the first row left before a position, false for none.
func (s *Store) First(ctx context.Context, before ledger.Position) (ledger.Position, bool, error) {
	var first sql.NullInt64
	if err := s.db.On(ctx).QueryRowContext(ctx,
		`SELECT min(position) FROM ledger_events WHERE position < $1`, int64(before)).Scan(&first); err != nil { //nolint:gosec // a position fits a bigint.
		return 0, false, fmt.Errorf("failed to read the first row before position %d: %w", before, err)
	}
	return ledger.Position(first.Int64), first.Valid, nil //nolint:gosec // a position is never negative.
}

// Holding is the file kept that holds a position, false for none.
func (s *Store) Holding(ctx context.Context, position ledger.Position) (archives.File, bool, error) {
	var (
		from, before, rows int64
		key                string
	)
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT from_position, before_position, object_key, rows FROM ledger_archive_files
		WHERE from_position <= $1 ORDER BY from_position DESC LIMIT 1
	`, int64(position)).Scan(&from, &before, &key, &rows) //nolint:gosec // a position fits a bigint.
	if errors.Is(err, sql.ErrNoRows) {
		return archives.File{}, false, nil
	}
	if err != nil {
		return archives.File{}, false, fmt.Errorf("failed to read the file holding position %d: %w", position, err)
	}
	file := archives.File{
		Span: ledger.Span{From: ledger.Position(from), Before: ledger.Position(before)}, //nolint:gosec // never negative.
		Key:  archives.Key(key),
		Rows: rows,
	}
	return file, file.Span.Holds(position), nil
}

// Keep records a file once its rows are on R2.
func (s *Store) Keep(ctx context.Context, file archives.File) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO ledger_archive_files (from_position, before_position, object_key, rows) VALUES ($1, $2, $3, $4)
		ON CONFLICT (from_position) DO NOTHING
	`, int64(file.Span.From), int64(file.Span.Before), string(file.Key), file.Rows); err != nil { //nolint:gosec // positions fit a bigint.
		return fmt.Errorf("failed to keep the file of positions %d to %d: %w", file.Span.From, file.Span.Before, err)
	}
	return nil
}

// Dump writes a span's rows as postgres names their columns, a JSON object a line, by position.
func (s *Store) Dump(ctx context.Context, span ledger.Span, w io.Writer) (int64, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx,
		`SELECT to_jsonb(e)::text FROM ledger_events e WHERE position >= $1 AND position < $2 ORDER BY position`,
		int64(span.From), int64(span.Before)) //nolint:gosec // positions fit a bigint.
	if err != nil {
		return 0, fmt.Errorf("failed to read the rows of positions %d to %d: %w", span.From, span.Before, err)
	}
	defer func() { _ = rows.Close() }()

	var (
		dumped int64
		line   []byte
	)
	for rows.Next() {
		if err := rows.Scan(&line); err != nil {
			return dumped, fmt.Errorf("failed to read a row of positions %d to %d: %w", span.From, span.Before, err)
		}
		if _, err := w.Write(append(line, '\n')); err != nil {
			return dumped, fmt.Errorf("failed to write a row of positions %d to %d: %w", span.From, span.Before, err)
		}
		dumped++
	}
	if err := rows.Err(); err != nil {
		return dumped, fmt.Errorf("failed to read the rows of positions %d to %d: %w", span.From, span.Before, err)
	}
	return dumped, nil
}

func (s *Store) Delete(ctx context.Context, span ledger.Span) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM ledger_events WHERE position >= $1 AND position < $2`,
		int64(span.From), int64(span.Before)); err != nil { //nolint:gosec // positions fit a bigint.
		return fmt.Errorf("failed to delete the rows of positions %d to %d: %w", span.From, span.Before, err)
	}
	return nil
}

package recent_history_query

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

func (q *PostgresQuery) Restore(ctx context.Context) error {
	var (
		saved  built
		until  time.Time
		hidden []byte
	)
	err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT until_at, forgotten, resets, reset_at, board, started_at, before_position, erasure, answer
		FROM recent_map_history
	`).Scan(&until, &saved.forgotten, &saved.resets, &saved.resetAt, &saved.board, &saved.startedAt,
		&saved.before, &hidden, &saved.zipped)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to read the saved history: %w", err)
	}
	saved.recent = ledger.RecentAt(until)
	saved.resetAt, saved.startedAt = saved.resetAt.UTC(), saved.startedAt.UTC()
	current, err := q.revision(ctx)
	if err != nil {
		return err
	}
	if saved.revision != current {
		return nil
	}
	if err := json.Unmarshal(hidden, &saved.hidden); err != nil {
		return fmt.Errorf("failed to read the saved erasure: %w", err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(saved.zipped))
	if err != nil {
		return fmt.Errorf("failed to open the saved history: %w", err)
	}
	defer func() { _ = reader.Close() }()
	saved.raw, err = io.ReadAll(reader)
	if err != nil {
		return fmt.Errorf("failed to unpack the saved history: %w", err)
	}
	var answer planetv1.GetRecentMapHistoryResponse
	if err := proto.Unmarshal(saved.raw, &answer); err != nil {
		return fmt.Errorf("failed to decode the saved history: %w", err)
	}
	if answer.GetHistory() != nil {
		saved.history = answer.GetHistory()
		q.kept = &saved
	}
	return nil
}

// MapHistory's repeated fields can be encoded in pieces under a single response header.
func (b *built) marshal(ctx context.Context, p *pace) error {
	var body []byte
	part := func(fields *planetv1.MapHistory) error {
		var err error
		body, err = (proto.MarshalOptions{}).MarshalAppend(body, fields)
		if err != nil {
			return fmt.Errorf("failed to encode the recent history: %w", err)
		}
		return p.yield(ctx)
	}
	for frames := range slices.Chunk(b.history.Frames, 1) {
		if err := part(&planetv1.MapHistory{Frames: frames}); err != nil {
			return err
		}
	}
	for hits := range slices.Chunk(b.history.Hits, 4096) {
		if err := part(&planetv1.MapHistory{Hits: hits}); err != nil {
			return err
		}
	}
	if err := part(&planetv1.MapHistory{Eras: b.history.Eras}); err != nil {
		return err
	}
	const historyField = 1
	header := protowire.AppendTag(make([]byte, 0, protowire.SizeBytes(len(body))+1), historyField, protowire.BytesType)
	b.raw = protowire.AppendBytes(header, body)
	return nil
}

func (b *built) encode(ctx context.Context, p *pace) error {
	if err := b.marshal(ctx, p); err != nil {
		return err
	}
	raw := b.raw
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	for len(raw) > 0 {
		if err := p.yield(ctx); err != nil {
			return err
		}
		n, err := writer.Write(raw[:min(len(raw), 32<<10)])
		if err != nil {
			return fmt.Errorf("failed to compress the recent history: %w", err)
		}
		raw = raw[n:]
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to finish the compressed history: %w", err)
	}
	b.zipped = compressed.Bytes()
	return p.yield(ctx)
}

func (q *PostgresQuery) save(ctx context.Context, b *built) error {
	hidden, err := json.Marshal(b.hidden)
	if err != nil {
		return fmt.Errorf("failed to encode the erasure: %w", err)
	}
	_, err = q.db.On(ctx).ExecContext(ctx, `
		INSERT INTO recent_map_history (until_at, forgotten, resets, reset_at, board, started_at, before_position, erasure, answer)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (singleton) DO UPDATE SET
			until_at = excluded.until_at, forgotten = excluded.forgotten, resets = excluded.resets,
			reset_at = excluded.reset_at, board = excluded.board, started_at = excluded.started_at,
			before_position = excluded.before_position, erasure = excluded.erasure, answer = excluded.answer
	`, b.recent.Until, b.forgotten, b.resets, b.resetAt, b.board, b.startedAt, int64(b.before), hidden, b.zipped)
	if err != nil {
		return fmt.Errorf("failed to keep the recent history: %w", err)
	}
	return nil
}

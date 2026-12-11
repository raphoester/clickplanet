package postgres_call_store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ calls.Storage = (*Store)(nil)

func (s *Store) Save(ctx context.Context, saved ...calls.Call) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the write names it.
		tx := s.db.On(ctx)
		for _, call := range saved {
			if err := write(ctx, tx, call.TakeSnapshot()); err != nil {
				return err
			}
		}
		return nil
	})
}

func hashOf(text string) []byte {
	sum := sha256.Sum256([]byte(text))
	return sum[:]
}

func keep(ctx context.Context, tx cppg.Querier, text string) ([]byte, error) {
	hash := hashOf(text)
	if _, err := tx.ExecContext(ctx, `INSERT INTO texts (hash, text) VALUES ($1, $2) ON CONFLICT (hash) DO NOTHING`,
		hash, text); err != nil {
		return nil, fmt.Errorf("failed to keep a text: %w", err)
	}
	return hash, nil
}

func write(ctx context.Context, tx cppg.Querier, kept calls.Snapshot) error {
	schema, err := keep(ctx, tx, kept.Schema)
	if err != nil {
		return err
	}
	content, err := protojson.Marshal(kept.Content)
	if err != nil {
		return fmt.Errorf("failed to write the content: %w", err)
	}
	erased := sql.NullTime{Time: kept.ErasedAt.UTC(), Valid: !kept.ErasedAt.IsZero()}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO calls (id, task, subject, origin, model, effort, max_tokens, schema_hash, content, answer, stop_reason,
			input_tokens, cache_write_tokens, cache_read_tokens, output_tokens, dollars, asked_at, answered_at, erased_at)
		VALUES ($1, $2::task, $3, $4::call_origin, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
		ON CONFLICT (id) DO UPDATE SET
			task = EXCLUDED.task, subject = EXCLUDED.subject, origin = EXCLUDED.origin, model = EXCLUDED.model,
			effort = EXCLUDED.effort, max_tokens = EXCLUDED.max_tokens, schema_hash = EXCLUDED.schema_hash,
			content = EXCLUDED.content, answer = EXCLUDED.answer, stop_reason = EXCLUDED.stop_reason,
			input_tokens = EXCLUDED.input_tokens, cache_write_tokens = EXCLUDED.cache_write_tokens,
			cache_read_tokens = EXCLUDED.cache_read_tokens, output_tokens = EXCLUDED.output_tokens,
			dollars = EXCLUDED.dollars, asked_at = EXCLUDED.asked_at, answered_at = EXCLUDED.answered_at,
			erased_at = EXCLUDED.erased_at
	`,
		uuid.UUID(kept.ID), string(kept.Task), string(kept.Subject), string(kept.Origin), kept.Model, kept.Effort,
		kept.MaxTokens, schema, content, kept.Answer, kept.StopReason, kept.Usage.Input, kept.Usage.CacheWrite,
		kept.Usage.CacheRead, kept.Usage.Output, kept.Dollars, kept.AskedAt.UTC(), kept.AnsweredAt.UTC(), erased,
	); err != nil {
		return fmt.Errorf("failed to upsert a call: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM call_instructions WHERE call_id = $1 AND position >= $2`,
		uuid.UUID(kept.ID), len(kept.Instructions)); err != nil {
		return fmt.Errorf("failed to trim the call's instructions: %w", err)
	}
	for position, instruction := range kept.Instructions {
		hash, err := keep(ctx, tx, instruction.Text)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO call_instructions (call_id, position, hash, cached) VALUES ($1, $2, $3, $4)
			ON CONFLICT (call_id, position) DO UPDATE SET hash = EXCLUDED.hash, cached = EXCLUDED.cached
		`, uuid.UUID(kept.ID), position, hash, instruction.Cached); err != nil {
			return fmt.Errorf("failed to upsert an instruction: %w", err)
		}
	}
	return nil
}

func (s *Store) Call(ctx context.Context, id calls.CallID) (calls.Call, error) {
	found, err := s.restored(ctx, `WHERE c.id = $1`, uuid.UUID(id))
	if err != nil {
		return calls.Call{}, err
	}
	if len(found) == 0 {
		return calls.Call{}, fmt.Errorf("%w: %s", calls.ErrUnknownCall, id)
	}
	return found[0], nil
}

func (s *Store) CallsOf(ctx context.Context, task calls.Task, subject calls.Subject) ([]calls.Call, error) {
	return s.restored(ctx, `WHERE c.task = $1::task AND c.subject = $2`, string(task), string(subject))
}

func (s *Store) restored(ctx context.Context, where string, args ...any) ([]calls.Call, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT c.id, c.task, c.subject, c.origin, c.model, c.effort, c.max_tokens, t.text, c.content, c.answer,
			c.stop_reason, c.input_tokens, c.cache_write_tokens, c.cache_read_tokens, c.output_tokens, c.dollars,
			c.asked_at, c.answered_at, c.erased_at
		FROM calls c JOIN texts t ON t.hash = c.schema_hash
		`+where+` ORDER BY c.asked_at DESC, c.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to read calls: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var found []calls.Snapshot
	for rows.Next() {
		var (
			kept                  calls.Snapshot
			id                    uuid.UUID
			task, subject, origin string
			content               []byte
			askedAt, answeredAt   time.Time
			erasedAt              sql.NullTime
		)
		if err := rows.Scan(&id, &task, &subject, &origin, &kept.Model, &kept.Effort, &kept.MaxTokens, &kept.Schema,
			&content, &kept.Answer, &kept.StopReason, &kept.Usage.Input, &kept.Usage.CacheWrite, &kept.Usage.CacheRead,
			&kept.Usage.Output, &kept.Dollars, &askedAt, &answeredAt, &erasedAt); err != nil {
			return nil, fmt.Errorf("failed to read a call: %w", err)
		}
		kept.Content = &arbitrationv1.Content{}
		if err := protojson.Unmarshal(content, kept.Content); err != nil {
			return nil, fmt.Errorf("failed to read the content of the call %s: %w", id, err)
		}
		kept.ID, kept.Task, kept.Subject, kept.Origin = calls.CallID(id), calls.Task(task), calls.Subject(subject), calls.Origin(origin)
		kept.AskedAt, kept.AnsweredAt = askedAt.UTC(), answeredAt.UTC()
		if erasedAt.Valid {
			kept.ErasedAt = erasedAt.Time.UTC()
		}
		found = append(found, kept)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read calls: %w", err)
	}
	restored := make([]calls.Call, 0, len(found))
	for _, kept := range found {
		if kept.Instructions, err = s.instructionsOf(ctx, kept.ID); err != nil {
			return nil, err
		}
		call, err := kept.Restore()
		if err != nil {
			return nil, fmt.Errorf("failed to restore the call %s: %w", kept.ID, err)
		}
		restored = append(restored, call)
	}
	return restored, nil
}

func (s *Store) instructionsOf(ctx context.Context, id calls.CallID) ([]calls.Instruction, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT t.text, i.cached FROM call_instructions i JOIN texts t ON t.hash = i.hash
		WHERE i.call_id = $1 ORDER BY i.position
	`, uuid.UUID(id))
	if err != nil {
		return nil, fmt.Errorf("failed to read the call's instructions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var instructions []calls.Instruction
	for rows.Next() {
		var instruction calls.Instruction
		if err := rows.Scan(&instruction.Text, &instruction.Cached); err != nil {
			return nil, fmt.Errorf("failed to read an instruction: %w", err)
		}
		instructions = append(instructions, instruction)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the call's instructions: %w", err)
	}
	return instructions, nil
}

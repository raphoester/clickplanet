package postgres_decision_store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ decisions.Storage = (*Store)(nil)

func (s *Store) Save(ctx context.Context, saved ...decisions.Decision) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the write names it.
		tx := s.db.On(ctx)
		for _, decision := range saved {
			if err := write(ctx, tx, decision.TakeSnapshot()); err != nil {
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

func write(ctx context.Context, tx cppg.Querier, kept decisions.Snapshot) error {
	schema, err := keep(ctx, tx, kept.Schema)
	if err != nil {
		return err
	}
	content, err := protojson.Marshal(kept.Content)
	if err != nil {
		return fmt.Errorf("failed to write the content: %w", err)
	}
	marked := sql.NullTime{Time: kept.MarkedAt.UTC(), Valid: !kept.MarkedAt.IsZero()}
	erased := sql.NullTime{Time: kept.ErasedAt.UTC(), Valid: !kept.ErasedAt.IsZero()}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO decisions (id, task, subject, origin, model, effort, max_tokens, schema_hash, content, answer, stop_reason,
			input_tokens, cache_write_tokens, cache_read_tokens, output_tokens, dollars, asked_at, answered_at, erased_at, marked_at, note, learn)
		VALUES ($1, $2, $3, $4::decision_origin, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22)
		ON CONFLICT (id) DO UPDATE SET
			task = EXCLUDED.task, subject = EXCLUDED.subject, origin = EXCLUDED.origin, model = EXCLUDED.model,
			effort = EXCLUDED.effort, max_tokens = EXCLUDED.max_tokens, schema_hash = EXCLUDED.schema_hash,
			content = EXCLUDED.content, answer = EXCLUDED.answer, stop_reason = EXCLUDED.stop_reason,
			input_tokens = EXCLUDED.input_tokens, cache_write_tokens = EXCLUDED.cache_write_tokens,
			cache_read_tokens = EXCLUDED.cache_read_tokens, output_tokens = EXCLUDED.output_tokens,
			dollars = EXCLUDED.dollars, asked_at = EXCLUDED.asked_at, answered_at = EXCLUDED.answered_at,
			erased_at = EXCLUDED.erased_at, marked_at = EXCLUDED.marked_at, note = EXCLUDED.note, learn = EXCLUDED.learn
	`,
		uuid.UUID(kept.ID), string(kept.Task), string(kept.Subject), string(kept.Origin), kept.Model, kept.Effort,
		kept.MaxTokens, schema, content, kept.Answer, kept.StopReason, kept.Usage.Input, kept.Usage.CacheWrite,
		kept.Usage.CacheRead, kept.Usage.Output, kept.Dollars, kept.AskedAt.UTC(), kept.AnsweredAt.UTC(), erased,
		marked, kept.Note, kept.Learn,
	); err != nil {
		return fmt.Errorf("failed to upsert a decision: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM decision_instructions WHERE decision_id = $1 AND position >= $2`,
		uuid.UUID(kept.ID), len(kept.Instructions)); err != nil {
		return fmt.Errorf("failed to trim the decision's instructions: %w", err)
	}
	for position, instruction := range kept.Instructions {
		hash, err := keep(ctx, tx, instruction.Text)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO decision_instructions (decision_id, position, hash, cached) VALUES ($1, $2, $3, $4)
			ON CONFLICT (decision_id, position) DO UPDATE SET hash = EXCLUDED.hash, cached = EXCLUDED.cached
		`, uuid.UUID(kept.ID), position, hash, instruction.Cached); err != nil {
			return fmt.Errorf("failed to upsert an instruction: %w", err)
		}
	}
	return nil
}

func (s *Store) Decision(ctx context.Context, id decisions.DecisionID) (decisions.Decision, error) {
	found, err := s.restored(ctx, `WHERE c.id = $1`, uuid.UUID(id))
	if err != nil {
		return decisions.Decision{}, err
	}
	if len(found) == 0 {
		return decisions.Decision{}, fmt.Errorf("%w: %s", decisions.ErrUnknownDecision, id)
	}
	return found[0], nil
}

func (s *Store) restored(ctx context.Context, where string, args ...any) ([]decisions.Decision, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT c.id, c.task, c.subject, c.origin, c.model, c.effort, c.max_tokens, t.text, c.content, c.answer,
			c.stop_reason, c.input_tokens, c.cache_write_tokens, c.cache_read_tokens, c.output_tokens, c.dollars,
			c.asked_at, c.answered_at, c.erased_at, c.marked_at, c.note, c.learn
		FROM decisions c JOIN texts t ON t.hash = c.schema_hash
		`+where+` FOR UPDATE OF c`, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to read decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var found []decisions.Snapshot
	for rows.Next() {
		var (
			kept                  decisions.Snapshot
			id                    uuid.UUID
			task, subject, origin string
			content               []byte
			askedAt, answeredAt   time.Time
			erasedAt, markedAt    sql.NullTime
		)
		if err := rows.Scan(&id, &task, &subject, &origin, &kept.Model, &kept.Effort, &kept.MaxTokens, &kept.Schema,
			&content, &kept.Answer, &kept.StopReason, &kept.Usage.Input, &kept.Usage.CacheWrite, &kept.Usage.CacheRead,
			&kept.Usage.Output, &kept.Dollars, &askedAt, &answeredAt, &erasedAt, &markedAt, &kept.Note, &kept.Learn); err != nil {
			return nil, fmt.Errorf("failed to read a decision: %w", err)
		}
		kept.Content = &arbitrationv1.Content{}
		if err := protojson.Unmarshal(content, kept.Content); err != nil {
			return nil, fmt.Errorf("failed to read the content of the decision %s: %w", id, err)
		}
		kept.ID, kept.Task, kept.Subject, kept.Origin = decisions.DecisionID(id), decisions.Task(task), decisions.Subject(subject), decisions.Origin(origin)
		kept.AskedAt, kept.AnsweredAt = askedAt.UTC(), answeredAt.UTC()
		kept.MarkedAt = markedAt.Time.UTC()
		if erasedAt.Valid {
			kept.ErasedAt = erasedAt.Time.UTC()
		}
		found = append(found, kept)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read decisions: %w", err)
	}
	restored := make([]decisions.Decision, 0, len(found))
	for _, kept := range found {
		if kept.Instructions, err = s.instructionsOf(ctx, kept.ID); err != nil {
			return nil, err
		}
		decision, err := kept.Restore()
		if err != nil {
			return nil, fmt.Errorf("failed to restore the decision %s: %w", kept.ID, err)
		}
		restored = append(restored, decision)
	}
	return restored, nil
}

func (s *Store) instructionsOf(ctx context.Context, id decisions.DecisionID) ([]decisions.Instruction, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT t.text, i.cached FROM decision_instructions i JOIN texts t ON t.hash = i.hash
		WHERE i.decision_id = $1 ORDER BY i.position
	`, uuid.UUID(id))
	if err != nil {
		return nil, fmt.Errorf("failed to read the decision's instructions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var instructions []decisions.Instruction
	for rows.Next() {
		var instruction decisions.Instruction
		if err := rows.Scan(&instruction.Text, &instruction.Cached); err != nil {
			return nil, fmt.Errorf("failed to read an instruction: %w", err)
		}
		instructions = append(instructions, instruction)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the decision's instructions: %w", err)
	}
	return instructions, nil
}

func (s *Store) Reserve(ctx context.Context, task decisions.Task, limit int, at time.Time) error {
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, "LOCK TABLE request_starts IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return fmt.Errorf("lock request starts: %w", err)
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM request_starts WHERE started_at <= $1", at.Add(-time.Hour)); err != nil {
			return fmt.Errorf("expire requests: %w", err)
		}
		var used int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM request_starts WHERE task=$1", string(task)).Scan(&used); err != nil {
			return fmt.Errorf("count requests: %w", err)
		}
		if used >= limit {
			return decisions.ErrCapped
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO request_starts (task,started_at) VALUES ($1,$2)", string(task), at); err != nil {
			return fmt.Errorf("save request: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("reserve: %w", err)
	}
	return nil
}

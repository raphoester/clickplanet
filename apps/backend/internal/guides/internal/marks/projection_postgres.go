package marks

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

const accountLock = 0x67756964

func NewPostgresProjection(db cppg.Conn) *PostgresProjection {
	return &PostgresProjection{db: db}
}

type PostgresProjection struct {
	db cppg.Conn
}

// Keep upserts each mark at the later of its two times, then drops a touched guide's marks past its newest Kept.
func (p *PostgresProjection) Keep(ctx context.Context, account AccountID, marks []Mark) error {
	if len(marks) == 0 {
		return nil
	}
	guides := make([]string, 0, len(marks))
	keys := make([]string, 0, len(marks))
	times := make([]time.Time, 0, len(marks))
	for _, mark := range marks {
		guides, keys, times = append(guides, string(mark.Guide)), append(keys, string(mark.Key)), append(times, mark.At)
	}
	return p.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // wrapped inside.
		tx := p.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, accountLock, account.String()); err != nil {
			return fmt.Errorf("failed to lock the account's marks: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO marks (account_id, guide, key, marked_at)
			SELECT $1::uuid, guide::guide, key, max(marked_at)
			FROM unnest($2::text[], $3::text[], $4::timestamptz[]) AS given(guide, key, marked_at)
			GROUP BY guide, key
			ON CONFLICT (account_id, guide, key) DO UPDATE SET marked_at = GREATEST(marks.marked_at, EXCLUDED.marked_at)
		`, uuid.UUID(account), pq.Array(guides), pq.Array(keys), pq.Array(times)); err != nil {
			return fmt.Errorf("failed to keep the marks: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM marks
			WHERE account_id = $1 AND (guide, key) IN (
				SELECT guide, key FROM (
					SELECT guide, key, row_number() OVER (PARTITION BY guide ORDER BY marked_at DESC, key) AS newest
					FROM marks WHERE account_id = $1 AND guide = ANY($2::guide[])
				) ranked
				WHERE newest > $3
			)
		`, uuid.UUID(account), pq.Array(guides), Kept); err != nil {
			return fmt.Errorf("failed to drop the oldest marks: %w", err)
		}
		return nil
	})
}

func (p *PostgresProjection) Forget(ctx context.Context, account AccountID) error {
	if _, err := p.db.On(ctx).ExecContext(ctx, `DELETE FROM marks WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's marks: %w", err)
	}
	return nil
}

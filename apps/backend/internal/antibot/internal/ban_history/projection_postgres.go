// Package ban_history keeps each ban given and lifted with its cause, for the operator: no rule reads it.
package ban_history

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var _ bans.History = (*PostgresProjection)(nil)

func NewPostgresProjection(db cppg.Conn) *PostgresProjection {
	return &PostgresProjection{db: db}
}

type PostgresProjection struct {
	db cppg.Conn
}

func (p *PostgresProjection) Keep(ctx context.Context, entry bans.Entry) error {
	cause, err := protojson.Marshal(entry.Cause)
	if err != nil {
		return fmt.Errorf("failed to encode the ban's cause: %w", err)
	}

	caller, key := "scope", entry.Caller.Scope
	if entry.Caller.Account != "" {
		caller, key = "account", entry.Caller.Account
	}
	change := "given"
	if entry.Lifted {
		change = "lifted"
	}

	if _, err := p.db.On(ctx).ExecContext(ctx, `
		INSERT INTO ban_history (caller, key, at, change, offence, until, cause)
		VALUES ($1::ban_caller, $2, $3, $4::ban_change, $5, $6, $7)`,
		caller, key, entry.At, change, entry.Sentence.Offence, entry.Sentence.Until, cause); err != nil {
		return fmt.Errorf("failed to keep the ban's cause: %w", err)
	}
	return nil
}

// A ban ends at its end or at its lift, whichever comes first; a lift is kept as long as the ban it lifted.
func (p *PostgresProjection) DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	result, err := p.db.On(ctx).ExecContext(ctx, `
		DELETE FROM ban_history h
		WHERE (h.change = 'lifted' AND h.at < $1)
			OR (h.change = 'given' AND (h.until < $1 OR EXISTS (
				SELECT 1 FROM ban_history l
				WHERE l.change = 'lifted' AND l.caller = h.caller AND l.key = h.key AND l.at >= h.at AND l.at < $1)))`,
		cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to prune the ban history: %w", err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to count the pruned ban history: %w", err)
	}
	return deleted, nil
}

// Forget blanks the account wherever the history names it: as the key, in the jury's verdict, as the operator.
func (p *PostgresProjection) Forget(ctx context.Context, account AccountID) error {
	err := p.db.InTx(ctx, func(ctx context.Context) error {
		for _, blank := range []string{
			`UPDATE ban_history SET key = NULL WHERE caller = 'account' AND key = $1`,
			`UPDATE ban_history SET cause = cause #- '{jury,clickedBy}' WHERE cause->'jury'->>'clickedBy' = $1`,
			`UPDATE ban_history SET cause = jsonb_set(cause, '{jury,ring}', (
				SELECT jsonb_agg(CASE WHEN member = to_jsonb($1::text) THEN to_jsonb(''::text) ELSE member END ORDER BY i)
				FROM jsonb_array_elements(cause->'jury'->'ring') WITH ORDINALITY AS ring(member, i)))
			WHERE cause->'jury'->'ring' ? $1`,
			`UPDATE ban_history SET cause = cause #- '{operator,operatorAccountId}'
			WHERE cause->'operator'->>'operatorAccountId' = $1`,
		} {
			if _, err := p.db.On(ctx).ExecContext(ctx, blank, account.String()); err != nil {
				return err //nolint:wrapcheck // wrapped once below.
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to forget the account in the ban history: %w", err)
	}
	return nil
}

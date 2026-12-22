package postgres_stats_store

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
)

// DecideRepair commits the answer and the repaired run under the same account
// lock as a take. Only the transaction that inserted the grant can change stats.
func (s *Store) DecideRepair(ctx context.Context, account accounts.AccountID, id stats.RepairGrantID, repair func(stats.Stats) (stats.Stats, bool)) (stats.RepairDecision, error) {
	var decision stats.RepairDecision
	err := s.record(ctx, account, func(ctx context.Context, current stats.Stats) (stats.Stats, bool, error) {
		next, repaired := repair(current)
		tx := s.db.On(ctx)
		result, err := tx.ExecContext(ctx, `
			INSERT INTO paid_streak_repairs (grant_id, repaired) VALUES ($1, $2)
			ON CONFLICT (grant_id) DO NOTHING`, string(id), repaired)
		if err != nil {
			return current, false, fmt.Errorf("save streak repair decision: %w", err)
		}
		n, err := result.RowsAffected()
		if err != nil {
			return current, false, fmt.Errorf("read streak repair insertion: %w", err)
		}
		if n == 0 {
			if err := tx.QueryRowContext(ctx, "SELECT repaired FROM paid_streak_repairs WHERE grant_id = $1", string(id)).Scan(&decision.Repaired); err != nil {
				return current, false, fmt.Errorf("read streak repair decision: %w", err)
			}
			return current, false, nil
		}
		decision = stats.RepairDecision{Repaired: repaired, Changed: repaired}
		return next, repaired, nil
	})
	if err != nil {
		return stats.RepairDecision{}, fmt.Errorf("decide paid streak repair: %w", err)
	}
	return decision, nil
}

// DecideFreeze serializes a paid grant and its retries, even for an account with no stats row.
// Record joins this transaction. A transient failure rolls both the grant and the decision back.
func (s *Store) DecideFreeze(ctx context.Context, id stats.FreezeGrantID, give func(context.Context) error) error {
	var decision error
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		result, err := tx.ExecContext(ctx, `
			INSERT INTO paid_freeze_decisions (grant_id, outcome) VALUES ($1, 'granted')
			ON CONFLICT (grant_id) DO NOTHING`, string(id))
		if err != nil {
			return fmt.Errorf("reserve freeze grant: %w", err)
		}
		n, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("read freeze reservation: %w", err)
		}
		if n == 0 {
			var outcome string
			if err := tx.QueryRowContext(ctx, "SELECT outcome FROM paid_freeze_decisions WHERE grant_id = $1", string(id)).Scan(&outcome); err != nil {
				return fmt.Errorf("read freeze decision: %w", err)
			}
			switch outcome {
			case "granted":
				decision = stats.ErrGrantedAlready
			case "full":
				decision = stats.ErrFreezesFull
			case "no_stats":
				decision = stats.ErrNoStats
			default:
				return fmt.Errorf("unknown freeze decision %q", outcome)
			}
			return nil
		}

		decision = give(ctx)
		var refusal string
		switch {
		case decision == nil, errors.Is(decision, stats.ErrGrantedAlready):
			return nil
		case errors.Is(decision, stats.ErrFreezesFull):
			refusal = "full"
		case errors.Is(decision, stats.ErrNoStats):
			refusal = "no_stats"
		default:
			return decision
		}
		if _, err := tx.ExecContext(ctx, "UPDATE paid_freeze_decisions SET outcome = $2 WHERE grant_id = $1", string(id), refusal); err != nil {
			return fmt.Errorf("save freeze refusal: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("decide paid freeze: %w", err)
	}
	return decision
}

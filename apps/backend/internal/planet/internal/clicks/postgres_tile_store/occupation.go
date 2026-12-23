package postgres_tile_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func (s *Store) LoadOccupation(ctx context.Context, played clicks.MapID) ([]byte, error) {
	var data []byte
	err := s.db.On(ctx).QueryRowContext(ctx, "SELECT state FROM world_void WHERE map = $1", string(played)).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read world occupation: %w", err)
	}
	return data, nil
}

func (s *Store) SaveOccupation(ctx context.Context, played clicks.Stage, data []byte) error {
	_, err := s.db.On(ctx).ExecContext(ctx, `
  INSERT INTO world_void (map,board,state) VALUES ($1,$2,$3)
  ON CONFLICT (map) DO UPDATE SET board=EXCLUDED.board, state=EXCLUDED.state
 `, string(played.Map), played.Board, data)
	if err != nil {
		return fmt.Errorf("save world occupation: %w", err)
	}
	return nil
}

// Only the latest flush can be retried. A retry may include further hits
// made before the previous commit was acknowledged.
func (s *Store) CountOccupationStrikes(ctx context.Context, strikes clicks.OccupationStrikes) (map[cpsession.AccountID]uint64, error) {
	accounts := make([]string, 0, len(strikes.Hits))
	hits := make([]int64, 0, len(strikes.Hits))
	for account, n := range strikes.Hits {
		accounts = append(accounts, account.String())
		hits = append(hits, n)
	}
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		INSERT INTO void_strikes AS kept (account_id, total, last_batch, last_count)
		SELECT account, hits, $1, hits FROM unnest($2::uuid[], $3::bigint[]) AS batch(account, hits)
		ON CONFLICT (account_id) DO UPDATE SET
			total = kept.total + excluded.last_count -
				CASE WHEN kept.last_batch = excluded.last_batch THEN kept.last_count ELSE 0 END,
			last_batch = excluded.last_batch,
			last_count = excluded.last_count
		WHERE kept.last_batch <> excluded.last_batch OR kept.last_count < excluded.last_count
		RETURNING account_id, total
	`, strikes.Batch, pq.Array(accounts), pq.Array(hits))
	if err != nil {
		return nil, fmt.Errorf("count occupation strikes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	totals := make(map[cpsession.AccountID]uint64, len(accounts))
	for rows.Next() {
		var account uuid.UUID
		var total uint64
		if err := rows.Scan(&account, &total); err != nil {
			return nil, fmt.Errorf("scan Occupation strike total: %w", err)
		}
		totals[cpsession.AccountID(account)] = total
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read Occupation strike totals: %w", err)
	}
	return totals, nil
}

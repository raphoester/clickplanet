package postgres_move_store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store { return &Store{db: db} }

type Store struct{ db cppg.Conn }

var _ moves.Store = (*Store)(nil)

func (s *Store) Offer(ctx context.Context, account moves.AccountID, flag string, at time.Time) (bool, error) {
	result, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO move_offers (account_id, flag, state, decided_at) VALUES ($1, $2, 'waiting', $3)
		ON CONFLICT (account_id, flag) DO UPDATE SET state = 'waiting', decided_at = EXCLUDED.decided_at
		WHERE move_offers.decided_at < EXCLUDED.decided_at
	`, uuid.UUID(account), flag, at.UTC())
	if err != nil {
		return false, fmt.Errorf("failed to offer the move: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to count offers: %w", err)
	}
	return n != 0, nil
}

func (s *Store) Waiting(ctx context.Context, account moves.AccountID, since time.Time) ([]string, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT flag FROM move_offers WHERE account_id = $1 AND state = 'waiting' AND decided_at >= $2
		ORDER BY decided_at DESC, flag
	`, uuid.UUID(account), since.UTC())
	if err != nil {
		return nil, fmt.Errorf("failed to read offers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var flags []string
	for rows.Next() {
		var flag string
		if err := rows.Scan(&flag); err != nil {
			return nil, fmt.Errorf("failed to read an offered flag: %w", err)
		}
		flags = append(flags, flag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to finish reading offers: %w", err)
	}
	return flags, nil
}

func (s *Store) Dismiss(ctx context.Context, account moves.AccountID, flag string, at time.Time) error {
	result, err := s.db.On(ctx).ExecContext(ctx, `
		UPDATE move_offers SET state = 'kept', decided_at = $3
		WHERE account_id = $1 AND flag = $2 AND state = 'waiting'
	`, uuid.UUID(account), flag, at.UTC())
	if err != nil {
		return fmt.Errorf("failed to dismiss offer: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to count dismissed offers: %w", err)
	}
	if n == 0 {
		return moves.ErrNoOffer
	}
	return nil
}

func (s *Store) Usage(ctx context.Context, account moves.AccountID, w moves.Window) (moves.Usage, error) {
	var usage moves.Usage
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT EXISTS (SELECT FROM season_moves WHERE account_id = $1
		AND (season_id = $2 OR (season_id IS NULL AND moved_at >= $3))),
		COALESCE((SELECT id FROM map_resets ORDER BY at DESC LIMIT 1), '') = $4
	`,
		uuid.UUID(account), w.Season, w.StartedAt.UTC(), w.ResetID).Scan(&usage.Used, &usage.CurrentMap)
	if err != nil {
		return usage, fmt.Errorf("failed to read the seasonal move: %w", err)
	}
	return usage, nil
}

func (s *Store) Spend(ctx context.Context, move moves.Move) error {
	kept := move.TakeSnapshot()
	result, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO season_moves (account_id, season_id, moved_at, flag, progress, scope, apply_by)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7)
		ON CONFLICT DO NOTHING
	`, uuid.UUID(kept.Account), kept.Season, kept.At.UTC(), kept.Flag, string(kept.Progress), kept.Scope, timeOrNull(kept.Until))
	if err != nil {
		return fmt.Errorf("failed to keep the seasonal move: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to count seasonal moves: %w", err)
	}
	if n == 0 {
		return moves.ErrUnavailable
	}
	return nil
}

func (s *Store) Pending(ctx context.Context, most int) ([]moves.Move, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT account_id, season_id, flag, scope, moved_at, apply_by, progress FROM season_moves
		WHERE progress = 'pending' ORDER BY moved_at, account_id LIMIT $1
	`, most)
	if err != nil {
		return nil, fmt.Errorf("failed to read the pending moves: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var pending []moves.Move
	for rows.Next() {
		var (
			account  uuid.UUID
			scope    sql.NullString
			progress string
			kept     moves.Snapshot
		)
		if err := rows.Scan(&account, &kept.Season, &kept.Flag, &scope, &kept.At, &kept.Until, &progress); err != nil {
			return nil, fmt.Errorf("failed to read a pending move: %w", err)
		}
		kept.Account, kept.Scope, kept.Progress = moves.AccountID(account), scope.String, moves.Progress(progress)
		move, err := kept.Restore()
		if err != nil {
			return nil, fmt.Errorf("failed to read the pending move of %s: %w", kept.Account, err)
		}
		pending = append(pending, move)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the pending moves: %w", err)
	}
	return pending, nil
}

func (s *Store) Save(ctx context.Context, move moves.Move) error {
	kept := move.TakeSnapshot()
	result, err := s.db.On(ctx).ExecContext(ctx, `
		UPDATE season_moves SET progress = $3, scope = NULLIF($4, '') WHERE account_id = $1 AND season_id = $2
	`, uuid.UUID(kept.Account), kept.Season, string(kept.Progress), kept.Scope)
	if err != nil {
		return fmt.Errorf("failed to keep the progress of the move of %s: %w", kept.Account, err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to count the moves kept: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("no move of %s in season %q to keep", kept.Account, kept.Season)
	}
	return nil
}

func timeOrNull(at time.Time) sql.NullTime {
	return sql.NullTime{Time: at.UTC(), Valid: !at.IsZero()}
}

func (s *Store) Offered(ctx context.Context, flag string) ([]moves.AccountID, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT account_id FROM move_offers WHERE flag = $1 AND state = 'waiting'
	`, flag)
	if err != nil {
		return nil, fmt.Errorf("failed to find outstanding offers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var accounts []moves.AccountID
	for rows.Next() {
		var account uuid.UUID
		if err := rows.Scan(&account); err != nil {
			return nil, fmt.Errorf("failed to read the account offered: %w", err)
		}
		accounts = append(accounts, moves.AccountID(account))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to finish reading accounts: %w", err)
	}
	return accounts, nil
}

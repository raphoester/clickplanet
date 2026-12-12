package postgres_move_store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

// Settle waits out a previous writer that lost its connection during COMMIT. Boot must
// not read the tiles or the ledger while that transaction can still become visible.
func (s *Store) Settle(ctx context.Context) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.db.On(ctx).ExecContext(ctx, "LOCK TABLE season_moves IN SHARE MODE"); err != nil {
			return fmt.Errorf("failed to settle outstanding moves: %w", err)
		}
		return nil
	})
}

// InTx is the outer transaction for a move. By commit, the caller holds both
// the map and ledger locks. Only a definitive outcome can release them.
func (s *Store) InTx(ctx context.Context, do func(context.Context) error) error {
	var xid string
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.db.On(ctx).ExecContext(ctx, "SET LOCAL lock_timeout = '25ms'; SET LOCAL statement_timeout = '500ms'"); err != nil {
			return fmt.Errorf("failed to bound move writes: %w", err)
		}
		if err := do(ctx); err != nil {
			return err
		}
		if err := s.db.On(ctx).QueryRowContext(ctx, "SELECT pg_current_xact_id()::text").Scan(&xid); err != nil {
			return fmt.Errorf("failed to identify the move transaction: %w", err)
		}
		return nil
	})
	if err == nil || xid == "" {
		var pg *pq.Error
		if errors.As(err, &pg) && (pg.Code == "55P03" || pg.Code == "57014") {
			return moves.ErrUnavailable
		}
		return err
	}

	// COMMIT may have succeeded even if the request timed out. A spend by another
	// request is not proof of success. Ask for the outcome of this exact transaction.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	var status string
	check := s.Settle(ctx)
	if check == nil {
		check = s.db.On(ctx).QueryRowContext(ctx, "SELECT pg_xact_status($1::xid8)", xid).Scan(&status)
	}
	cancel()
	switch status {
	case "committed":
		return nil
	case "aborted":
		return err
	default:
		// Even a graceful shutdown would flush the old ledger over a possible commit.
		slog.Error("cannot resolve a move commit, stopping before any flush", slog.String("xid", xid),
			slog.String("status", status), slog.Any("commit", err), slog.Any("check", check))
		os.Exit(1)
		return err
	}
}

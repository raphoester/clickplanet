package postgres_stake_store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

func (s *Store) AwaitSettlements(ctx context.Context) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.db.On(ctx).ExecContext(ctx, "LOCK TABLE stakes IN SHARE MODE"); err != nil {
			return fmt.Errorf("failed to wait for outstanding settlements: %w", err)
		}
		return nil
	})
}

func (s *Store) InTx(ctx context.Context, do func(context.Context) error) error {
	var xid string
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.db.On(ctx).ExecContext(ctx, "SET LOCAL lock_timeout = '25ms'; SET LOCAL statement_timeout = '500ms'"); err != nil {
			return fmt.Errorf("failed to bound settlement writes: %w", err)
		}
		if err := do(ctx); err != nil {
			return err
		}
		if err := s.db.On(ctx).QueryRowContext(ctx, "SELECT pg_current_xact_id()::text").Scan(&xid); err != nil {
			return fmt.Errorf("failed to identify the settlement transaction: %w", err)
		}
		return nil
	})
	if err == nil || xid == "" {
		var pg *pq.Error
		if errors.As(err, &pg) && (pg.Code == "55P03" || pg.Code == "57014") {
			return clicks.ErrWorldBusy
		}
		return err
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	var status string
	check := s.AwaitSettlements(ctx)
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
		slog.Error("cannot resolve a settlement commit, stopping before any flush", slog.String("xid", xid),
			slog.String("status", status), slog.Any("commit", err), slog.Any("check", check))
		os.Exit(1)
		return err
	}
}

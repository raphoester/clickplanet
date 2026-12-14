package postgres_journey_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys"
)

type Store struct {
	db     cppg.Conn
	clock  cptime.Clock
	logger *slog.Logger
}

func New(db cppg.Conn, clock cptime.Clock, logger *slog.Logger) Store {
	return Store{db: db, clock: clock, logger: logger}
}

// Only the first delivery spends budget. Exceeding either limit rolls the insert and both counters back together.
const insert = `
    WITH kept AS (
        INSERT INTO journey_events (account_hash, event_id, journey_id, received_at, event, product, entry, device,
            source, experiment, promo, tenure, account_type, method)
        VALUES (sha256(uuid_send($1::uuid)), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14::wallet_payment_method)
        ON CONFLICT DO NOTHING RETURNING day, account_hash
    )
    INSERT INTO journey_budgets (day, account_hash, reports)
    SELECT day, budget, 1 FROM kept CROSS JOIN LATERAL (VALUES (''::bytea), (account_hash)) AS keys(budget)
    ON CONFLICT (day, account_hash) DO UPDATE SET reports = journey_budgets.reports + 1
`

func (s Store) Record(ctx context.Context, account uuid.UUID, linked bool, created time.Time, report *shopv1.RecordJourneyRequest) error {
	now := s.clock.Now().UTC()
	kind := "guest"
	if linked {
		kind = "registered"
	}
	_, err := s.db.On(ctx).ExecContext(ctx, insert, account, report.GetEventId(), report.GetJourneyId(), now,
		report.GetEvent(), report.GetProduct(), report.GetEntry(), report.GetDevice(), report.GetSource(), report.GetExperiment(),
		report.Promo, journeys.Tenure(created, now), kind, method(report.GetMethod()))
	if err != nil {
		var pg *pq.Error
		if errors.As(err, &pg) && pg.Constraint == "journey_daily_limit" {
			return journeys.ErrFull
		}
		return fmt.Errorf("record shop journey: %w", err)
	}
	return nil
}

// The enum's names are the column's labels. No method is no label.
func method(m shopv1.WalletPaymentMethod) sql.NullString {
	if m == shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_UNSPECIFIED {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.ToLower(strings.TrimPrefix(m.String(), "WALLET_PAYMENT_METHOD_")), Valid: true}
}

func (s Store) Prune(ctx context.Context) error {
	since := journeys.Start(s.clock.Now(), journeys.RetentionDays)
	if _, err := s.db.On(ctx).ExecContext(ctx, "DELETE FROM journey_events WHERE received_at < $1", since); err != nil {
		return fmt.Errorf("expire shop reports: %w", err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, "DELETE FROM journey_budgets WHERE day < $1", since.Format(time.DateOnly)); err != nil {
		return fmt.Errorf("expire shop report budgets: %w", err)
	}
	return nil
}

func (s Store) Name() string { return "shop-journey-prune" }

func (s Store) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := s.Prune(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("failed to expire shop reports", slog.Any("error", err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

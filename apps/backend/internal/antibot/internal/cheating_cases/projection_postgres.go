package cheating_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresProjection(db cppg.Conn) *PostgresProjection {
	return &PostgresProjection{db: db}
}

// PostgresProjection keeps each frozen case once, for good, and forgets a deleted account by blanking it.
type PostgresProjection struct {
	db cppg.Conn
}

func (p *PostgresProjection) Frozen(ctx context.Context, report ReportID) (bool, error) {
	var frozen bool
	if err := p.db.On(ctx).QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM cheating_cases WHERE report_id = $1)`, uuid.UUID(report)).Scan(&frozen); err != nil {
		return false, fmt.Errorf("failed to read whether the report's case is frozen: %w", err)
	}
	return frozen, nil
}

func (p *PostgresProjection) FrozenAtReportSince(ctx context.Context, since time.Time) (int, error) {
	var frozen int
	if err := p.db.On(ctx).QueryRowContext(ctx,
		`SELECT count(*) FROM cheating_cases WHERE capture = 'report' AND frozen_at >= $1`, since.UTC()).Scan(&frozen); err != nil {
		return 0, fmt.Errorf("failed to count the cases frozen at report time: %w", err)
	}
	return frozen, nil
}

// Keep writes a case and its accounts in one transaction; a case kept already is left as it is.
func (p *PostgresProjection) Keep(ctx context.Context, frozen Case) error {
	accounts := make([][]byte, len(frozen.Accounts))
	for i, account := range frozen.Accounts {
		encoded, err := EncodedTakes(account.Takes)
		if err != nil {
			return fmt.Errorf("failed to write the takes of %s: %w", account.Label, err)
		}
		accounts[i] = encoded
	}

	err := p.db.InTx(ctx, func(ctx context.Context) error {
		report := frozen.Report
		result, err := p.db.On(ctx).ExecContext(ctx, `
			INSERT INTO cheating_cases (report_id, reporter, text, reported_at, frozen_at, capture, since, until)
			VALUES ($1, $2, $3, $4, $5, $6::cheating_case_capture, $7, $8)
			ON CONFLICT (report_id) DO NOTHING`,
			uuid.UUID(report.ID), nullable(report.Reporter), report.Text, report.At.UTC(), frozen.FrozenAt.UTC(),
			string(frozen.Capture), frozen.Since.UTC(), frozen.Until.UTC())
		if err != nil {
			return fmt.Errorf("failed to keep the case: %w", err)
		}
		kept, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to keep the case: %w", err)
		}
		if kept == 0 {
			return nil
		}

		for i, account := range frozen.Accounts {
			if _, err := p.db.On(ctx).ExecContext(ctx, `
				INSERT INTO cheating_case_accounts (report_id, label, account, reported, made_at, takes)
				VALUES ($1, $2, $3, $4, $5, $6)`,
				uuid.UUID(report.ID), account.Label, nullable(account.Account), account.Reported, nullableTime(account.MadeAt),
				accounts[i]); err != nil {
				return fmt.Errorf("failed to keep the account %s of the case: %w", account.Label, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to keep the case of report %s: %w", frozen.Report.ID, err)
	}
	return nil
}

// Forget blanks the account wherever a case names it, as reporter or in a ring: its label and takes stay.
func (p *PostgresProjection) Forget(ctx context.Context, account AccountID) error {
	err := p.db.InTx(ctx, func(ctx context.Context) error {
		if _, err := p.db.On(ctx).ExecContext(ctx,
			`UPDATE cheating_cases SET reporter = NULL WHERE reporter = $1`, uuid.UUID(account)); err != nil {
			return fmt.Errorf("failed to forget the reporter: %w", err)
		}
		if _, err := p.db.On(ctx).ExecContext(ctx,
			`UPDATE cheating_case_accounts SET account = NULL WHERE account = $1`, uuid.UUID(account)); err != nil {
			return fmt.Errorf("failed to forget the account in the rings: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to forget the account in the cheating cases: %w", err)
	}
	return nil
}

func nullable(account AccountID) *uuid.UUID {
	if account == NoAccount {
		return nil
	}
	id := uuid.UUID(account)
	return &id
}

func nullableTime(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}
	utc := at.UTC()
	return &utc
}

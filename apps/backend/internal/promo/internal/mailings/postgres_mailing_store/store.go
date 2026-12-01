package postgres_mailing_store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ mailings.Store = (*Store)(nil)

// An item as the mailing keeps it, and the operator's list reads it.
type item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Store) Keep(ctx context.Context, mailing mailings.Mailing) (bool, error) {
	kept := mailing.TakeSnapshot()
	items := make([]item, 0, len(kept.Items))
	for _, about := range kept.Items {
		items = append(items, item{ID: string(about.ID), Name: about.Name})
	}
	written, err := json.Marshal(items)
	if err != nil {
		return false, fmt.Errorf("failed to write what the mail is about: %w", err)
	}
	result, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO mailings (mail_id, sequence_id, step, account_id, scenario, version, language, items, kept_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (sequence_id, step) DO NOTHING
	`, uuid.UUID(kept.ID), uuid.UUID(kept.Sequence), kept.Step, uuid.UUID(kept.Account), string(kept.Scenario),
		string(kept.Kind), string(kept.Language), written, kept.KeptAt.UTC())
	if err != nil {
		return false, fmt.Errorf("failed to keep the mail: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to read whether the mail was kept: %w", err)
	}
	return inserted == 1, nil
}

func (s *Store) Settle(ctx context.Context, id mailings.MailID, outcome mailings.Outcome) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `UPDATE mailings SET outcome = $2 WHERE mail_id = $1`,
		uuid.UUID(id), string(outcome)); err != nil {
		return fmt.Errorf("failed to keep what came of the mail's send: %w", err)
	}
	return nil
}

func (s *Store) Click(ctx context.Context, id mailings.MailID, at time.Time) error {
	if _, err := s.db.On(ctx).ExecContext(ctx,
		`UPDATE mailings SET clicked_at = $2 WHERE mail_id = $1 AND clicked_at IS NULL`, uuid.UUID(id), at.UTC()); err != nil {
		return fmt.Errorf("failed to keep the mail's click: %w", err)
	}
	return nil
}

func (s *Store) LatestSince(ctx context.Context, since time.Time) (map[mailings.AccountID]time.Time, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx,
		`SELECT account_id, max(kept_at) FROM mailings WHERE kept_at >= $1 GROUP BY account_id`, since.UTC())
	if err != nil {
		return nil, fmt.Errorf("failed to read each account's latest mail: %w", err)
	}
	defer func() { _ = rows.Close() }()
	latest := map[mailings.AccountID]time.Time{}
	for rows.Next() {
		var (
			account uuid.UUID
			at      time.Time
		)
		if err := rows.Scan(&account, &at); err != nil {
			return nil, fmt.Errorf("failed to read an account's latest mail: %w", err)
		}
		latest[mailings.AccountID(account)] = at.UTC()
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read each account's latest mail: %w", err)
	}
	return latest, nil
}

func (s *Store) LatestByEntry(ctx context.Context) (map[sequences.Entry]time.Time, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx,
		`SELECT account_id, scenario, max(kept_at) FROM mailings GROUP BY account_id, scenario`)
	if err != nil {
		return nil, fmt.Errorf("failed to read each scenario's latest mail: %w", err)
	}
	defer func() { _ = rows.Close() }()
	latest := map[sequences.Entry]time.Time{}
	for rows.Next() {
		var (
			account  uuid.UUID
			scenario string
			at       time.Time
		)
		if err := rows.Scan(&account, &scenario, &at); err != nil {
			return nil, fmt.Errorf("failed to read a scenario's latest mail: %w", err)
		}
		latest[sequences.Entry{Account: mailings.AccountID(account), Scenario: scenarios.Name(scenario)}] = at.UTC()
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read each scenario's latest mail: %w", err)
	}
	return latest, nil
}

func (s *Store) Forget(ctx context.Context, account mailings.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM mailings WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's mails: %w", err)
	}
	return nil
}

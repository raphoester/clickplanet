package postgres_push_store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var (
	_ push.Store     = (*Store)(nil)
	_ push.SendStore = (*Store)(nil)
)

const subscriptionColumns = `id, account_id, endpoint, p256dh, auth, device, flag, language, created_at`

func (s *Store) SubscriptionOf(ctx context.Context, endpoint push.Endpoint) (push.Subscription, error) {
	found, err := s.subscriptions(ctx, `SELECT `+subscriptionColumns+` FROM push_subscriptions WHERE endpoint = $1`,
		string(endpoint))
	if err != nil {
		return push.Subscription{}, err
	}
	if len(found) == 0 {
		return push.Subscription{}, push.ErrNoSubscription
	}
	return found[0], nil
}

func (s *Store) SubscriptionsOf(ctx context.Context, account push.AccountID) (push.Subscriptions, error) {
	return s.subscriptions(ctx, `
		SELECT `+subscriptionColumns+` FROM push_subscriptions WHERE account_id = $1 ORDER BY created_at, id
	`, uuid.UUID(account))
}

func (s *Store) SubscriptionsOfFlag(ctx context.Context, flag nations.Flag) (push.Subscriptions, error) {
	return s.subscriptions(ctx, `
		SELECT `+subscriptionColumns+` FROM push_subscriptions WHERE flag = $1 ORDER BY created_at, id
	`, string(flag))
}

func (s *Store) subscriptions(ctx context.Context, query string, arg any) (push.Subscriptions, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("failed to read the push subscriptions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var found push.Subscriptions
	for rows.Next() {
		var (
			id, account                      uuid.UUID
			endpoint, p256dh, auth, language string
			device                           string
			flag                             sql.NullString
			createdAt                        time.Time
		)
		if err := rows.Scan(&id, &account, &endpoint, &p256dh, &auth, &device, &flag, &language, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to read a push subscription: %w", err)
		}
		subscription, err := push.SubscriptionSnapshot{
			ID: push.SubscriptionID(id), Account: push.AccountID(account), Endpoint: push.Endpoint(endpoint),
			Keys: push.Keys{P256dh: p256dh, Auth: auth}, Device: push.Device(device), Flag: nations.Flag(flag.String),
			Language: push.Language(language), CreatedAt: createdAt.UTC(),
		}.Restore()
		if err != nil {
			return nil, fmt.Errorf("failed to restore the push subscription %s: %w", id, err)
		}
		found = append(found, subscription)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the push subscriptions: %w", err)
	}
	return found, nil
}

// By its endpoint: one browser, one row, whatever id the caller read.
func (s *Store) SaveSubscriptions(ctx context.Context, saved ...push.Subscription) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		for _, subscription := range saved {
			kept := subscription.TakeSnapshot()
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO push_subscriptions (`+subscriptionColumns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				ON CONFLICT (endpoint) DO UPDATE SET
					account_id = EXCLUDED.account_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth,
					device = EXCLUDED.device, flag = EXCLUDED.flag, language = EXCLUDED.language,
					created_at = EXCLUDED.created_at
			`, uuid.UUID(kept.ID), uuid.UUID(kept.Account), string(kept.Endpoint), kept.Keys.P256dh, kept.Keys.Auth,
				string(kept.Device), sql.NullString{String: string(kept.Flag), Valid: kept.Flag != ""},
				string(kept.Language), kept.CreatedAt.UTC()); err != nil {
				return fmt.Errorf("failed to upsert a push subscription: %w", err)
			}
		}
		return nil
	})
}

func (s *Store) ForgetSubscriptions(ctx context.Context, ids ...push.SubscriptionID) error {
	if len(ids) == 0 {
		return nil
	}
	forgotten := make([]string, 0, len(ids))
	for _, id := range ids {
		forgotten = append(forgotten, uuid.UUID(id).String())
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id = ANY($1::uuid[])`,
		pq.Array(forgotten)); err != nil {
		return fmt.Errorf("failed to forget push subscriptions: %w", err)
	}
	return nil
}

func (s *Store) ForgetSubscriptionsOf(ctx context.Context, account push.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM push_subscriptions WHERE account_id = $1`,
		uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's push subscriptions: %w", err)
	}
	return nil
}

func (s *Store) SaveSends(ctx context.Context, saved ...push.Send) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		for _, send := range saved {
			kept := send.TakeSnapshot()
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO push_sends (id, account_id, device, ping_id, sent_at, opened_at) VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (id) DO UPDATE SET
					account_id = EXCLUDED.account_id, device = EXCLUDED.device, ping_id = EXCLUDED.ping_id,
					sent_at = EXCLUDED.sent_at, opened_at = EXCLUDED.opened_at
			`, uuid.UUID(kept.ID), holder(kept.Account), string(kept.Device), uuid.UUID(kept.Ping), kept.SentAt.UTC(),
				sql.NullTime{Time: kept.OpenedAt.UTC(), Valid: !kept.OpenedAt.IsZero()}); err != nil {
				return fmt.Errorf("failed to upsert a push send: %w", err)
			}
		}
		return nil
	})
}

func holder(account push.AccountID) uuid.NullUUID {
	return uuid.NullUUID{UUID: uuid.UUID(account), Valid: account != push.AccountID{}}
}

const sendColumns = `id, account_id, device, ping_id, sent_at, opened_at`

func (s *Store) SendOf(ctx context.Context, id push.SendID) (push.Send, error) {
	found, err := s.sends(ctx, `SELECT `+sendColumns+` FROM push_sends WHERE id = $1`, uuid.UUID(id))
	if err != nil {
		return push.Send{}, err
	}
	if len(found) == 0 {
		return push.Send{}, push.ErrNoSend
	}
	return found[0], nil
}

func (s *Store) SendsOf(ctx context.Context, account push.AccountID) ([]push.Send, error) {
	return s.sends(ctx, `SELECT `+sendColumns+` FROM push_sends WHERE account_id = $1 ORDER BY sent_at, id`,
		uuid.UUID(account))
}

func (s *Store) sends(ctx context.Context, query string, arg any) ([]push.Send, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("failed to read the push sends: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var found []push.Send
	for rows.Next() {
		var (
			id, ping uuid.UUID
			account  uuid.NullUUID
			device   string
			sentAt   time.Time
			openedAt sql.NullTime
		)
		if err := rows.Scan(&id, &account, &device, &ping, &sentAt, &openedAt); err != nil {
			return nil, fmt.Errorf("failed to read a push send: %w", err)
		}
		var opened time.Time
		if openedAt.Valid {
			opened = openedAt.Time.UTC()
		}
		send, err := push.SendSnapshot{
			ID: push.SendID(id), Account: push.AccountID(account.UUID), Device: push.Device(device), Ping: pings.PingID(ping),
			SentAt: sentAt.UTC(), OpenedAt: opened,
		}.Restore()
		if err != nil {
			return nil, fmt.Errorf("failed to restore the push send %s: %w", id, err)
		}
		found = append(found, send)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the push sends: %w", err)
	}
	return found, nil
}

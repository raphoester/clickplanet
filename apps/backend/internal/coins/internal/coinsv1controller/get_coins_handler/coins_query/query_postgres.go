package coins_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

var sources = map[string]coinsv1.EntrySource{
	string(wallets.FromMissions): coinsv1.EntrySource_ENTRY_SOURCE_MISSIONS,
	string(wallets.FromOperator): coinsv1.EntrySource_ENTRY_SOURCE_OPERATOR,
	string(wallets.ForPurchase):  coinsv1.EntrySource_ENTRY_SOURCE_PURCHASE,
	string(wallets.FromRefund):   coinsv1.EntrySource_ENTRY_SOURCE_REFUND,
}

var ErrUnknownSource = errors.New("an entry source the wire does not name")

func (q *PostgresQuery) Coins(ctx context.Context, account wallets.AccountID, limit int) (*coinsv1.GetCoinsResponse, error) {
	coins := &coinsv1.GetCoinsResponse{}
	var balance int64
	err := q.db.On(ctx).QueryRowContext(ctx, `SELECT balance FROM wallets WHERE account_id = $1`, uuid.UUID(account)).Scan(&balance)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("failed to read the balance: %w", err)
	}
	coins.Balance = uint64(balance) //nolint:gosec // a bigint column with a CHECK (>= 0).

	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT id, coins, source, at, operator_account, operator_client, reason FROM ledger
		WHERE account_id = $1 ORDER BY at DESC, id DESC LIMIT $2
	`, uuid.UUID(account), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to read the ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			id       uuid.UUID
			amount   int64
			source   string
			at       time.Time
			operator uuid.NullUUID
			client   string
			reason   string
		)
		if err := rows.Scan(&id, &amount, &source, &at, &operator, &client, &reason); err != nil {
			return nil, fmt.Errorf("failed to read an entry: %w", err)
		}
		wire, known := sources[source]
		if !known {
			return nil, fmt.Errorf("%w: %q", ErrUnknownSource, source)
		}
		entry := &coinsv1.LedgerEntry{
			Id: id.String(), Coins: amount, Source: wire, At: timestamppb.New(at), Client: client, Reason: reason,
		}
		if operator.Valid {
			entry.OperatorAccountId = operator.UUID.String()
		}
		coins.Entries = append(coins.Entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the ledger: %w", err)
	}
	if coins.Purchases, err = q.purchases(ctx, account, limit); err != nil {
		return nil, err
	}
	coins.FlagTimePurchases, err = q.flagTimePurchases(ctx, account, limit)
	return coins, err
}

func (q *PostgresQuery) flagTimePurchases(
	ctx context.Context, account wallets.AccountID, limit int,
) ([]*coinsv1.FlagTimePurchase, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT id, period, price, bought_at, delivered, refunded FROM flag_time_purchases
		WHERE account_id = $1 ORDER BY bought_at DESC, id DESC LIMIT $2
	`, uuid.UUID(account), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to read the flag time purchases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var purchases []*coinsv1.FlagTimePurchase
	for rows.Next() {
		var (
			id        uuid.UUID
			period    string
			purchase  coinsv1.FlagTimePurchase
			boughtAt  time.Time
			delivered bool
		)
		if err := rows.Scan(&id, &period, &purchase.Price, &boughtAt, &delivered, &purchase.Refunded); err != nil {
			return nil, fmt.Errorf("failed to read a flag time purchase: %w", err)
		}
		purchase.Id, purchase.Period = id.String(), flagtime.Period(period).Theirs()
		purchase.BoughtAt = timestamppb.New(boughtAt)
		purchase.State = coinsv1.PurchaseState_PURCHASE_STATE_PAID
		if delivered {
			purchase.State = coinsv1.PurchaseState_PURCHASE_STATE_DELIVERED
		}
		purchases = append(purchases, &purchase)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the flag time purchases: %w", err)
	}
	return purchases, nil
}

func (q *PostgresQuery) purchases(ctx context.Context, account wallets.AccountID, limit int) ([]*coinsv1.Purchase, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT id, item, quantity, price, bought_at, delivered, kept, refunded FROM purchases
		WHERE account_id = $1 ORDER BY bought_at DESC, id DESC LIMIT $2
	`, uuid.UUID(account), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to read the purchases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var purchases []*coinsv1.Purchase
	for rows.Next() {
		var (
			id        uuid.UUID
			item      string
			quantity  uint32
			price     uint64
			purchase  coinsv1.Purchase
			boughtAt  time.Time
			delivered bool
		)
		if err := rows.Scan(&id, &item, &quantity, &price, &boughtAt, &delivered, &purchase.Kept,
			&purchase.Refunded); err != nil {
			return nil, fmt.Errorf("failed to read a purchase: %w", err)
		}
		purchase.Id, purchase.BoughtAt = id.String(), timestamppb.New(boughtAt)
		purchase.Offer = offers.Offer{Item: offers.Item(item), Quantity: quantity, Price: price}.Snapshot()
		purchase.State = coinsv1.PurchaseState_PURCHASE_STATE_PAID
		if delivered {
			purchase.State = coinsv1.PurchaseState_PURCHASE_STATE_DELIVERED
		}
		purchases = append(purchases, &purchase)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the purchases: %w", err)
	}
	return purchases, nil
}

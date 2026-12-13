package postgres_wallet

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

// Store all pages in a batch. No observation can move a refund to another
// payment, change its amount or turn a terminal failure back into a success.
func (s Store) keepRefunds(ctx context.Context, db cppg.Querier, intent payments.IntentID, refunds []wallet.Refund, at time.Time) error {
	if len(refunds) == 0 {
		return nil
	}
	seen := cpcolls.NewSetWithCapacity[string](len(refunds))
	for _, refund := range refunds {
		if refund.ID == "" || refund.Cents == 0 || seen.Contains(refund.ID) {
			return wallet.ErrMismatch
		}
		seen.Add(refund.ID)
	}

	data, err := json.Marshal(refunds)
	if err != nil {
		return fmt.Errorf("encode wallet refunds: %w", err)
	}
	const evidence = `WITH evidence AS (
		SELECT sha256(convert_to("ID",'UTF8')) AS refund_hash, "Cents" AS cents, "Failed" AS failed
		FROM jsonb_to_recordset($1::jsonb) AS r("ID" text, "Cents" bigint, "Failed" boolean)
	) `
	key := s.reversalKey(intent)
	_, err = db.ExecContext(ctx, evidence+`
	INSERT INTO wallet_refunds(livemode,refund_hash,intent_hash,cents,failed,observed_at)
	SELECT $2,refund_hash,sha256($3::bytea),cents,failed,COALESCE($4::timestamptz,clock_timestamp())
	FROM evidence ORDER BY refund_hash
	ON CONFLICT (livemode,refund_hash) DO UPDATE SET failed=true,observed_at=excluded.observed_at
	WHERE NOT wallet_refunds.failed AND excluded.failed
		AND wallet_refunds.intent_hash=excluded.intent_hash AND wallet_refunds.cents=excluded.cents`,
		data, s.live, key, sql.NullTime{Time: at, Valid: !at.IsZero()})
	if err != nil {
		return fmt.Errorf("keep wallet refunds: %w", err)
	}

	// The upsert skips both harmless replays and conflicting IDs. Reject
	// the entire batch on a conflict, including a concurrent first binding.
	var matched int
	err = db.QueryRowContext(ctx, evidence+`
	SELECT count(*) FROM evidence e JOIN wallet_refunds r USING (refund_hash,cents)
	WHERE r.livemode=$2 AND r.intent_hash=sha256($3::bytea)`, data, s.live, key).Scan(&matched)
	if err != nil {
		return fmt.Errorf("check wallet refund identities: %w", err)
	}
	if matched != len(refunds) {
		return wallet.ErrMismatch
	}
	return nil
}

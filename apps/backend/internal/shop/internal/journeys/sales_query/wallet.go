package sales_query

import (
	"context"
	"fmt"
	"time"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// Segment applies the same product and mail-tag filters to direct orders and sandbox funding.
const Segment = `
    WHERE ($3 = '' OR product = $3 OR ($3 = 'flag' AND product LIKE 'flag.%'))
      AND ($4 = '' OR COALESCE(source ~ '^mail:[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$', false) = ($4 = 'mail'))
`

// Even a shortfall for a named item only funds the wallet. Count the payments separately
// from their postings, since a single top-up can have several partial reversals.
const fundingSQL = `
    WITH pages AS (
        SELECT id, account_id, state, cents, refunded_cents, 'shekels' AS product, source,
            agreed_at >= $1 AND agreed_at < $2 AS opened, paid_at >= $1 AND paid_at < $2 AS paid
        FROM wallet_orders WHERE kind = 'topup' AND session_id IS NOT NULL
          AND ((agreed_at >= $1 AND agreed_at < $2) OR (paid_at >= $1 AND paid_at < $2))
    ), matching AS (SELECT * FROM pages` + Segment + `), postings AS (
        SELECT sum(delta) FILTER (WHERE reason = 'credit') AS credited,
            -sum(delta) FILTER (WHERE reason = 'reversal') AS revoked
        FROM matching m JOIN wallet_entries e ON e.order_id = m.id WHERE paid
    )
    SELECT count(*) FILTER (WHERE opened),
        count(*) FILTER (WHERE opened AND state IN ('pending','processing')),
        count(*) FILTER (WHERE opened AND state = 'failed'), count(*) FILTER (WHERE opened AND state = 'expired'),
        count(*) FILTER (WHERE paid), count(DISTINCT account_id) FILTER (WHERE paid),
        COALESCE(sum(cents) FILTER (WHERE paid), 0), COALESCE(sum(refunded_cents) FILTER (WHERE paid), 0),
        (SELECT COALESCE(credited, 0) FROM postings), (SELECT COALESCE(revoked, 0) FROM postings)
    FROM matching
`

const spendsSQL = `
    SELECT sku, count(DISTINCT account_id) FILTER (WHERE state = 'delivered'),
        count(*) FILTER (WHERE state = 'delivered'), count(*) FILTER (WHERE state = 'processing'),
        count(*) FILTER (WHERE state = 'refunded'), COALESCE(sum(quantity) FILTER (WHERE state = 'delivered'), 0),
        COALESCE(sum(quantity) FILTER (WHERE state = 'refunded'), 0)
    FROM wallet_orders WHERE kind = 'spend' AND agreed_at >= $1 AND agreed_at < $2
      AND ($3 = '' OR sku = $3 OR ($3 = 'flag' AND sku LIKE 'flag.%'))
    GROUP BY sku ORDER BY sku
`

func Wallet(ctx context.Context, db cppg.Querier, since, until time.Time, product, source string) (*shopv1.TestWalletReport, error) {
	report := &shopv1.TestWalletReport{}
	if product == "" || product == "shekels" {
		f := &shopv1.TestWalletFunding{}
		if err := db.QueryRowContext(ctx, fundingSQL, since, until, product, source).Scan(
			&f.Checkouts, &f.Pending, &f.Failed, &f.Expired, &f.TopUps, &f.Funders,
			&f.GrossEurCents, &f.ReversedEurCents, &f.CreditedShekels, &f.RevokedShekels,
		); err != nil {
			return nil, fmt.Errorf("read test wallet funding: %w", err)
		}
		report.Funding = f
	}
	// A spend has no source. A tag on a top-up cannot identify what the buyer spent it on.
	if source != "" || product == "shekels" {
		return report, nil
	}
	rows, err := db.QueryContext(ctx, spendsSQL, since, until, product)
	if err != nil {
		return nil, fmt.Errorf("query test purchases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		p := &shopv1.TestWalletProduct{}
		if err := rows.Scan(&p.Product, &p.Buyers, &p.Delivered, &p.Processing, &p.Refunded, &p.SpentShekels, &p.ReturnedShekels); err != nil {
			return nil, fmt.Errorf("read test purchase totals: %w", err)
		}
		report.Products = append(report.Products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read test purchases: %w", err)
	}
	return report, nil
}

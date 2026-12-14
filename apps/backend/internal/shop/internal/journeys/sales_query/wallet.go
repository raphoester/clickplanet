package sales_query

import (
	"context"
	"fmt"
	"time"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// WithTopUps supplies the same hosted live pages to all three reports. Only settlement
// sets paid_at. A spend never has a session, and even an exact shortfall is funding.
// A nil mode denotes a direct-only installation, which can predate the wallet tables.
// Sandbox funding stays in its own report. A card-free top-up is Xsolla's sale: only a funnel counts it.
func WithTopUps(walletLive *bool) string {
	if walletLive == nil || !*walletLive {
		return `WITH live_topups(account_id, paid_at, cents, source, method) AS (
			SELECT NULL::uuid, NULL::timestamptz, NULL::integer, NULL::text, NULL::text WHERE false
		)`
	}
	// The monthly report reads these twice, by date and by buyer. Keep both lookups indexable.
	return `WITH live_topups AS NOT MATERIALIZED (
		SELECT account_id, paid_at, cents, source, payment_method::text AS method FROM wallet_orders
		WHERE kind = 'topup' AND livemode AND session_id IS NOT NULL
	)`
}

// Segment applies the same product and mail-tag filters to direct orders and wallet funding.
const Segment = `
    WHERE ($3 = '' OR product = $3 OR ($3 = 'flag' AND product LIKE 'flag.%'))
      AND ($4 = '' OR COALESCE(source ~ '^mail:[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$', false) = ($4 = 'mail'))
`

// A single order can have many postings. Count each payment once and keep sandbox
// reversals with their original payment, including historical sub-Shekel refunds.
const fundingSQL = `
    WITH pages AS (
        SELECT id, account_id, state, cents, refunded_cents, 'shekels' AS product, source,
            agreed_at >= $1 AND agreed_at < $2 AS opened, paid_at >= $1 AND paid_at < $2 AS paid
        FROM wallet_orders WHERE kind = 'topup' AND session_id IS NOT NULL AND livemode = $5
          AND ((agreed_at >= $1 AND agreed_at < $2) OR (paid_at >= $1 AND paid_at < $2))
    ), matching AS (SELECT * FROM pages` + Segment + `), postings AS (
        SELECT sum(delta) FILTER (WHERE reason = 'credit') AS credited,
            -sum(delta) FILTER (WHERE reason = 'reversal' AND NOT $5) AS revoked
        FROM matching m JOIN wallet_entries e ON e.order_id = m.id WHERE paid
    )
    SELECT count(*) FILTER (WHERE opened),
        count(*) FILTER (WHERE opened AND state IN ('pending','processing')),
        count(*) FILTER (WHERE opened AND state = 'failed'), count(*) FILTER (WHERE opened AND state = 'expired'),
        count(*) FILTER (WHERE paid), count(DISTINCT account_id) FILTER (WHERE paid),
        COALESCE(sum(cents) FILTER (WHERE paid), 0), COALESCE(sum(refunded_cents) FILTER (WHERE paid AND NOT $5), 0),
        (SELECT COALESCE(credited, 0) FROM postings), (SELECT COALESCE(revoked, 0) FROM postings)
    FROM matching
`

const paidByMethodSQL = `
    WITH matching AS (
        SELECT * FROM (
            SELECT id, payment_method, cents, refunded_cents, 'shekels' AS product, source FROM wallet_orders
            WHERE kind = 'topup' AND session_id IS NOT NULL AND livemode = $5 AND paid_at >= $1 AND paid_at < $2
        ) paid` + Segment + `
    )
`

const methodsSQL = paidByMethodSQL + `
    SELECT 'WALLET_PAYMENT_METHOD_' || upper(payment_method::text), count(*), sum(cents)
    FROM matching GROUP BY payment_method ORDER BY payment_method
`

// Xsolla states each amount in its own currency, so sums never cross one.
const payoutsSQL = paidByMethodSQL + `
    SELECT 'WALLET_PAYMENT_METHOD_' || upper(m.payment_method::text), x.payout_currency,
        round(sum(x.payout * (m.cents - m.refunded_cents) / m.cents), 4)::text,
        x.xsolla_fee_currency, sum(x.xsolla_fee)::text, x.method_fee_currency, sum(x.method_fee)::text, count(*),
        x.payment_method_id, x.payment_method_name
    FROM matching m JOIN wallet_xsolla_payments x ON x.order_id = m.id
    GROUP BY m.payment_method, x.payment_method_id, x.payment_method_name, x.payout_currency, x.xsolla_fee_currency,
        x.method_fee_currency
    ORDER BY m.payment_method, x.payment_method_id, x.payment_method_name, x.payout_currency, x.xsolla_fee_currency,
        x.method_fee_currency
`

// A failed refund can restore funds and a later refund can reach the same
// cumulative amount again. Count signed changes in the window they were posted.
const reversalsSQL = `
    WITH adjustments AS (
        SELECT 'shekels' AS product, o.source, e.refund_delta_cents, e.delta
        FROM wallet_entries e JOIN wallet_orders o ON o.id = e.order_id
        WHERE o.kind = 'topup' AND o.livemode AND o.paid_at IS NOT NULL
          AND e.reason = 'reversal' AND e.recorded_at >= $1 AND e.recorded_at < $2
    )
    SELECT COALESCE(sum(refund_delta_cents), 0), COALESCE(-sum(delta), 0)
    FROM adjustments` + Segment

const spendsSQL = `
    SELECT sku, count(DISTINCT account_id) FILTER (WHERE state = 'delivered'),
        count(*) FILTER (WHERE state = 'delivered'), count(*) FILTER (WHERE state = 'processing'),
        count(*) FILTER (WHERE state = 'refunded'), COALESCE(sum(quantity) FILTER (WHERE state = 'delivered'), 0),
        COALESCE(sum(quantity) FILTER (WHERE state = 'refunded'), 0)
    FROM wallet_orders WHERE kind = 'spend' AND agreed_at >= $1 AND agreed_at < $2 AND livemode = $4
      AND ($3 = '' OR sku = $3 OR ($3 = 'flag' AND sku LIKE 'flag.%'))
    GROUP BY sku ORDER BY sku
`

type Reports struct {
	Live *shopv1.WalletReport
	Test *shopv1.WalletReport
}

// Wallets uses the mode checked against order history at startup, even while
// checkout is paused. A supported filter returns a report before the first order.
func Wallets(ctx context.Context, db cppg.Querier, since, until time.Time, product, source string, live bool) (Reports, error) {
	report, err := wallet(ctx, db, since, until, product, source, live)
	if err != nil {
		return Reports{}, err
	}
	if live {
		return Reports{Live: report}, nil
	}
	return Reports{Test: report}, nil
}

func wallet(ctx context.Context, db cppg.Querier, since, until time.Time, product, source string, live bool) (*shopv1.WalletReport, error) {
	var err error
	report := &shopv1.WalletReport{}
	if product == "" || product == "shekels" {
		f := &shopv1.WalletFunding{}
		if err := db.QueryRowContext(ctx, fundingSQL, since, until, product, source, live).Scan(
			&f.Checkouts, &f.Pending, &f.Failed, &f.Expired, &f.TopUps, &f.Funders,
			&f.GrossEurCents, &f.ReversedEurCents, &f.CreditedShekels, &f.RevokedShekels,
		); err != nil {
			return nil, fmt.Errorf("read wallet funding: %w", err)
		}
		if live {
			if err := db.QueryRowContext(ctx, reversalsSQL, since, until, product, source).Scan(
				&f.ReversedEurCents, &f.RevokedShekels,
			); err != nil {
				return nil, fmt.Errorf("read wallet reversals: %w", err)
			}
		}
		if f.Methods, err = byMethod(ctx, db, since, until, product, source, live); err != nil {
			return nil, err
		}
		report.Funding = f
	}
	// A spend has no source. A tag on a top-up cannot identify what the buyer spent it on.
	if source != "" || product == "shekels" {
		return report, nil
	}
	rows, err := db.QueryContext(ctx, spendsSQL, since, until, product, live)
	if err != nil {
		return nil, fmt.Errorf("query wallet purchases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		p := &shopv1.WalletProduct{}
		if err := rows.Scan(&p.Product, &p.Buyers, &p.Delivered, &p.Processing, &p.Refunded, &p.SpentShekels, &p.ReturnedShekels); err != nil {
			return nil, fmt.Errorf("read wallet purchase totals: %w", err)
		}
		report.Products = append(report.Products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read wallet purchases: %w", err)
	}
	return report, nil
}

// A split by method appears once a card-free top-up was paid. Before that, the funding total says it all.
func byMethod(ctx context.Context, db cppg.Querier, since, until time.Time, product, source string, live bool,
) ([]*shopv1.WalletMethodFunding, error) {
	rows, err := db.QueryContext(ctx, methodsSQL, since, until, product, source, live)
	if err != nil {
		return nil, fmt.Errorf("query wallet funding by method: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var methods []*shopv1.WalletMethodFunding
	index := map[shopv1.WalletPaymentMethod]*shopv1.WalletMethodFunding{}
	for rows.Next() {
		var name string
		m := &shopv1.WalletMethodFunding{}
		if err := rows.Scan(&name, &m.TopUps, &m.GrossEurCents); err != nil {
			return nil, fmt.Errorf("read wallet funding by method: %w", err)
		}
		m.Method = shopv1.WalletPaymentMethod(shopv1.WalletPaymentMethod_value[name])
		index[m.Method] = m
		methods = append(methods, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read wallet funding by method: %w", err)
	}
	if len(methods) == 1 && methods[0].Method == shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD {
		return nil, nil
	}
	payouts, err := db.QueryContext(ctx, payoutsSQL, since, until, product, source, live)
	if err != nil {
		return nil, fmt.Errorf("query Xsolla payouts: %w", err)
	}
	defer func() { _ = payouts.Close() }()
	for payouts.Next() {
		var name string
		p := &shopv1.XsollaPayouts{}
		if err := payouts.Scan(&name, &p.PayoutCurrency, &p.Payout, &p.XsollaFeeCurrency, &p.XsollaFee,
			&p.MethodFeeCurrency, &p.MethodFee, &p.Payments, &p.PaidMethodId, &p.PaidMethodName); err != nil {
			return nil, fmt.Errorf("read Xsolla payouts: %w", err)
		}
		if m := index[shopv1.WalletPaymentMethod(shopv1.WalletPaymentMethod_value[name])]; m != nil {
			m.Xsolla = append(m.Xsolla, p)
		}
	}
	if err := payouts.Err(); err != nil {
		return nil, fmt.Errorf("read Xsolla payouts: %w", err)
	}
	return methods, nil
}

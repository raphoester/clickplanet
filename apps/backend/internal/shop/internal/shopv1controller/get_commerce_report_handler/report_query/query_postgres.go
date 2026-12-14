package report_query

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys/sales_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler"
)

type PostgresQuery struct {
	db         cppg.Conn
	walletLive *bool
}

func NewPostgresQuery(db cppg.Conn, walletLive *bool) PostgresQuery {
	return PostgresQuery{db: db, walletLive: walletLive}
}

const maxCharges = 50_000

// Count buyers once across currencies. Keep money grouped by currency, even for a cost-only month.
// The first invoice carries the checkout reference or source. Older untagged renewals can only be inferred.
// Only what we charged counts: a card-free top-up was sold by Xsolla, and its payout is in the wallet's report.
const report = `
	, receipts AS (
		SELECT p.account_id, p.paid_at, p.currency, p.amount, p.state::text, p.livemode,
			CASE WHEN p.plan = 'week' THEN 'once'
				WHEN p.checkout_id IS NOT NULL OR p.source IS NOT NULL THEN 'first'
				WHEN EXISTS (SELECT 1 FROM payments i
					WHERE i.account_id = p.account_id AND i.agreed_at = p.agreed_at AND i.plan = p.plan
					AND i.target_kind = p.target_kind AND i.target = p.target
					AND i.plan <> 'week' AND i.amount > 0 AND i.livemode AND i.paid_at < p.paid_at) THEN 'renewal'
				ELSE 'unknown' END AS kind
		FROM payments p
		WHERE p.paid_at >= $1 AND p.paid_at < $2 AND p.amount > 0
		UNION ALL
		SELECT account_id, paid_at, currency, amount,
			CASE WHEN state = 'reversed' THEN 'taken_back' ELSE 'paid' END, livemode, 'cosmetic'
		FROM cosmetic_orders
		WHERE paid_at >= $1 AND paid_at < $2 AND state IN ('paid', 'reversed')
		UNION ALL
		SELECT account_id, paid_at, 'eur', cents, 'paid', true, 'topup'
		FROM live_topups WHERE method = 'card' AND paid_at >= $1 AND paid_at < $2
		LIMIT $4
	), charges AS (
		SELECT * FROM receipts WHERE livemode
	), last_charge AS (
		SELECT account_id, max(paid_at) AS paid_at FROM charges GROUP BY account_id
	), buyers AS (
		SELECT count(*) AS payers,
			count(*) FILTER (WHERE EXISTS (SELECT 1 FROM payments b
				WHERE b.account_id = c.account_id AND b.amount > 0 AND b.livemode AND b.paid_at < c.paid_at)
				OR EXISTS (SELECT 1 FROM cosmetic_orders o WHERE o.account_id = c.account_id
					AND o.livemode AND o.state IN ('paid', 'reversed') AND o.paid_at < c.paid_at)
				OR EXISTS (SELECT 1 FROM live_topups w
					WHERE w.account_id = c.account_id AND w.method = 'card' AND w.paid_at < c.paid_at)) AS repeats
		FROM last_charge c
	), coverage AS (
		SELECT count(*) AS receipt_count, count(*) FILTER (WHERE NOT livemode) AS test,
			count(*) FILTER (WHERE livemode IS NULL) AS unknown FROM receipts
	), sales AS (
		SELECT currency, count(*) AS charges, sum(amount) AS gross,
			count(*) FILTER (WHERE kind IN ('once', 'cosmetic', 'topup')) AS one_offs,
			count(*) FILTER (WHERE kind = 'cosmetic') AS cosmetic_orders,
			sum(amount) FILTER (WHERE kind = 'cosmetic') AS cosmetic_gross,
			count(*) FILTER (WHERE kind = 'first') AS first_invoices,
			count(*) FILTER (WHERE kind = 'renewal') AS renewals,
			count(*) FILTER (WHERE kind = 'unknown') AS unclassified,
			count(*) FILTER (WHERE state = 'taken_back') AS reversals,
			sum(amount) FILTER (WHERE state = 'taken_back') AS reversed_amount,
			count(*) FILTER (WHERE state = 'refused') AS refused
		FROM charges GROUP BY currency
	), inputs AS (
		SELECT DISTINCT ON (currency) currency, month_start, cost_names, cost_amounts,
			costs_complete, net_settlement, revision
		FROM commerce_inputs WHERE month_start <= $3::date ORDER BY currency, month_start DESC
	), visible_inputs AS (
		SELECT * FROM inputs WHERE month_start = $3 OR cardinality(cost_names) > 0
	)
	SELECT coverage.receipt_count, coverage.test, coverage.unknown, buyers.payers, buyers.repeats, currency,
		COALESCE(charges,0), COALESCE(gross,0), COALESCE(one_offs,0), COALESCE(first_invoices,0),
		COALESCE(renewals,0), COALESCE(unclassified,0), COALESCE(reversals,0), COALESCE(reversed_amount,0),
		COALESCE(refused,0), COALESCE(cosmetic_orders,0), COALESCE(cosmetic_gross,0), cost_names, cost_amounts,
		CASE WHEN month_start < $3 AND cardinality(cost_names) > 0 THEN to_char(month_start,'YYYY-MM') ELSE '' END,
		CASE WHEN month_start = $3 THEN costs_complete ELSE false END,
		CASE WHEN month_start = $3 THEN net_settlement END,
		CASE WHEN month_start = $3 THEN revision ELSE 0 END
	FROM coverage CROSS JOIN buyers
	LEFT JOIN (sales FULL JOIN visible_inputs USING (currency)) ON true
	ORDER BY currency`

func (q PostgresQuery) Report(ctx context.Context, start time.Time) (*shopv1.GetCommerceReportResponse, error) {
	end := start.AddDate(0, 1, 0)
	if q.walletLive == nil {
		return q.charges(ctx, q.db.On(ctx), start, end)
	}
	var answer *shopv1.GetCommerceReportResponse
	err := q.db.InTx(ctx, func(ctx context.Context) error {
		db := q.db.On(ctx)
		if _, err := db.ExecContext(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ, READ ONLY"); err != nil {
			return fmt.Errorf("start monthly report: %w", err)
		}
		var err error
		answer, err = q.charges(ctx, db, start, end)
		if err != nil {
			return err
		}
		wallets, err := sales_query.Wallets(ctx, db, start, end, "", "", *q.walletLive)
		if err != nil {
			return fmt.Errorf("read monthly wallet: %w", err)
		}
		answer.LiveWallet, answer.TestWallet = wallets.Live, wallets.Test
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read monthly report: %w", err)
	}
	return answer, nil
}

func (q PostgresQuery) charges(ctx context.Context, db cppg.Querier, start, end time.Time) (*shopv1.GetCommerceReportResponse, error) {
	rows, err := db.QueryContext(ctx, sales_query.WithTopUps(q.walletLive)+report, start, end, start.Format(time.DateOnly), maxCharges+1)
	if err != nil {
		return nil, fmt.Errorf("failed to read monthly charges: %w", err)
	}
	defer func() { _ = rows.Close() }()
	answer := &shopv1.GetCommerceReportResponse{Excluded: &shopv1.ExcludedReceipts{}}
	for rows.Next() {
		var n int
		var currency sql.NullString
		var names pq.StringArray
		var amounts pq.Int64Array
		inputs := &shopv1.CommerceInputs{}
		row := &shopv1.CommerceCurrency{Inputs: inputs}
		err := rows.Scan(&n, &answer.Excluded.Test, &answer.Excluded.Unknown, &answer.Payers, &answer.RepeatBuyers, &currency,
			&row.Charges, &row.Gross, &row.OneOffs, &row.FirstInvoices, &row.RenewalsByOrder, &row.UnclassifiedInvoices,
			&row.Reversals, &row.ReversedAmount, &row.Refused, &row.CosmeticOrders, &row.CosmeticGross,
			&names, &amounts, &row.CostsFrom,
			&inputs.CostsComplete, &inputs.NetSettlement, &inputs.Revision)
		if err != nil {
			return nil, fmt.Errorf("failed to read monthly figures: %w", err)
		}
		if n > maxCharges {
			return nil, get_commerce_report_handler.ErrTooLarge
		}
		// Coverage still has a row when no live currency or operator inputs exist.
		if !currency.Valid {
			continue
		}
		row.Currency = currency.String
		inputs.Costs = make([]*shopv1.RecurringCost, len(names))
		for i, name := range names {
			inputs.Costs[i] = &shopv1.RecurringCost{Name: name, Amount: amounts[i]}
		}
		answer.Currencies = append(answer.Currencies, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read monthly charges: %w", err)
	}
	return answer, nil
}

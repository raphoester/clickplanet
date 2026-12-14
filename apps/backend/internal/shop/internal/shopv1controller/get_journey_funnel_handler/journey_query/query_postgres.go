package journey_query

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys/sales_query"
)

type PostgresQuery struct {
	db         cppg.Conn
	clock      cptime.Clock
	walletLive *bool
}

func NewPostgresQuery(db cppg.Conn, clock cptime.Clock, walletLive *bool) PostgresQuery {
	return PostgresQuery{db: db, clock: clock, walletLive: walletLive}
}

func (q PostgresQuery) Funnel(ctx context.Context, filters *shopv1.GetJourneyFunnelRequest) (*shopv1.GetJourneyFunnelResponse, error) {
	until := q.clock.Now().UTC()
	since := journeys.Start(until, filters.GetDays())
	answer := &shopv1.GetJourneyFunnelResponse{Since: timestamppb.New(since), Until: timestamppb.New(until)}
	err := q.db.InTx(ctx, func(ctx context.Context) error {
		db := q.db.On(ctx)
		if _, err := db.ExecContext(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ, READ ONLY"); err != nil {
			return fmt.Errorf("start shop report: %w", err)
		}
		args := []any{
			since, until, filters.GetProduct(), filters.GetEntry(), filters.GetDevice(), filters.GetSource(),
			filters.GetExperiment(), filters.GetTenure(), filters.GetAccountType(), filters.Promo,
		}
		if err := steps(ctx, db, args, answer); err != nil {
			return err
		}
		if err := signIns(ctx, db, args, answer); err != nil {
			return err
		}
		if q.walletLive != nil {
			if err := methods(ctx, db, args, answer); err != nil {
				return err
			}
		}
		if !canReadSales(filters) {
			return nil
		}
		if err := q.sales(ctx, db, since, until, filters, answer); err != nil || q.walletLive == nil {
			return err
		}
		wallets, err := sales_query.Wallets(ctx, db, since, until, filters.GetProduct(), filters.GetSource(), *q.walletLive)
		if err != nil {
			return fmt.Errorf("read wallet funnel: %w", err)
		}
		answer.LiveWallet, answer.TestWallet = wallets.Live, wallets.Test
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read shop journey: %w", err)
	}
	return answer, nil
}

const matches = `
    FROM journey_events
    WHERE received_at >= $1 AND received_at < $2
      AND ($3 = '' OR product = $3 OR ($3 = 'flag' AND product LIKE 'flag.%'))
      AND ($4 = '' OR entry = $4) AND ($5 = '' OR device = $5)
      AND ($6 = '' OR source = $6) AND ($7 = '' OR experiment = $7)
      AND ($8 = '' OR tenure = $8) AND ($9 = '' OR account_type = $9)
      AND ($10::boolean IS NULL OR promo = $10)
`

func steps(ctx context.Context, db cppg.Querier, args []any, answer *shopv1.GetJourneyFunnelResponse) error {
	rows, err := db.QueryContext(ctx, `SELECT event, count(DISTINCT account_hash), count(*)`+matches+` GROUP BY event ORDER BY event`, args...)
	if err != nil {
		return fmt.Errorf("count shop steps: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		step := &shopv1.JourneyStep{}
		if err := rows.Scan(&step.Event, &step.Accounts, &step.Interactions); err != nil {
			return fmt.Errorf("read shop step: %w", err)
		}
		answer.Steps = append(answer.Steps, step)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read shop steps: %w", err)
	}
	return nil
}

func methods(ctx context.Context, db cppg.Querier, args []any, answer *shopv1.GetJourneyFunnelResponse) error {
	rows, err := db.QueryContext(ctx, `SELECT 'WALLET_PAYMENT_METHOD_' || upper(method::text), count(DISTINCT account_hash), count(*)`+
		matches+` AND event = 'checkout' AND method IS NOT NULL GROUP BY method ORDER BY method`, args...)
	if err != nil {
		return fmt.Errorf("count shop methods: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var name string
		m := &shopv1.JourneyMethod{}
		if err := rows.Scan(&name, &m.Accounts, &m.Interactions); err != nil {
			return fmt.Errorf("read shop method: %w", err)
		}
		m.Method = shopv1.WalletPaymentMethod(shopv1.WalletPaymentMethod_value[name])
		answer.Methods = append(answer.Methods, m)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read shop methods: %w", err)
	}
	return nil
}

// Filter the prompt only. A return may use a different account and its tenure, status and route can all change.
const signInsSQL = `
    WITH prompts AS (
        SELECT journey_id, min(received_at) AS prompted` + matches + `
        AND event = 'auth_required' GROUP BY journey_id
    ), outcomes AS (
        SELECT prompted, EXISTS (
            SELECT FROM journey_events e
            WHERE e.event = 'auth_return' AND e.account_type = 'registered' AND e.journey_id = prompts.journey_id
              AND e.received_at >= prompted AND e.received_at < prompted + interval '30 minutes'
              AND e.received_at < $2
        ) AS returned FROM prompts
    )
    SELECT count(*), count(*) FILTER (WHERE returned),
        count(*) FILTER (WHERE NOT returned AND prompted + interval '30 minutes' > $2),
        (SELECT min(received_at) FROM journey_events WHERE received_at >= $1 AND received_at < $2),
        EXISTS (SELECT FROM journey_budgets WHERE day >= ($1 AT TIME ZONE 'UTC')::date
            AND account_hash = ''::bytea AND reports >= 50000)
    FROM outcomes
`

func signIns(ctx context.Context, db cppg.Querier, args []any, answer *shopv1.GetJourneyFunnelResponse) error {
	var first sql.NullTime
	if err := db.QueryRowContext(ctx, signInsSQL, args...).Scan(&answer.Prompted, &answer.Returned, &answer.Pending,
		&first, &answer.Capped); err != nil {
		return fmt.Errorf("read shop sign-ins: %w", err)
	}
	if first.Valid {
		answer.FirstReport = timestamppb.New(first.Time)
	}
	return nil
}

func canReadSales(f *shopv1.GetJourneyFunnelRequest) bool {
	return f.GetEntry() == "" && f.GetAccountType() == "" && f.GetDevice() == "" && f.GetTenure() == "" &&
		f.GetExperiment() == "" && f.Promo == nil
}

// A page must have a hosted session. The matching rules and precedence follow GetMyCheckout.
// A missing result remains pending regardless of age. Older pages without a reference remain unknown.
const checkoutsSQL = `
    WITH pages AS (
        SELECT c.account_id, COALESCE('flag.' || c.plan::text, 'flag') AS product, c.source,
            COALESCE(
                (SELECT CASE WHEN p.livemode THEN p.state::text ELSE 'unknown' END FROM payments p
                 WHERE p.checkout_id = c.checkout_id AND p.account_id = c.account_id
                   AND p.plan = c.plan AND p.target_kind = c.target_kind AND p.target = c.target
                   AND ((c.plan = 'week' AND p.id = c.session_id)
                        OR (c.plan IN ('month', 'year') AND left(p.id, 3) = 'in_'))),
                (SELECT e.outcome FROM stripe_events e
                 WHERE e.checkout_id = c.checkout_id AND e.session_id = c.session_id
                 ORDER BY e.received_at DESC, e.id DESC LIMIT 1),
                CASE WHEN c.checkout_id IS NULL THEN 'unknown'
                     WHEN c.expired_at IS NOT NULL THEN 'expired' ELSE 'pending' END) AS state
        FROM checkouts c
        WHERE c.session_id IS NOT NULL AND c.opened_at >= $1 AND c.opened_at < $2
        UNION ALL
        SELECT account_id, product_id, source,
            CASE WHEN state IN ('paid','reversed') AND livemode IS NOT TRUE THEN 'unknown'
                 WHEN state = 'processing' THEN 'pending' WHEN state = 'reversed' THEN 'taken_back' ELSE state END
        FROM cosmetic_orders WHERE session_id IS NOT NULL AND opened_at >= $1 AND opened_at < $2
    ), matching AS MATERIALIZED (SELECT account_id, state FROM pages` + sales_query.Segment + `)
    SELECT count(*), count(DISTINCT account_id),
        count(*) FILTER (WHERE state = 'paid'), count(*) FILTER (WHERE state = 'pending'),
        count(*) FILTER (WHERE state = 'failed'), count(*) FILTER (WHERE state = 'expired'),
        count(*) FILTER (WHERE state = 'taken_back'), count(*) FILTER (WHERE state = 'refused'),
        count(*) FILTER (WHERE state = 'unknown')
    FROM matching
`

// Charges count by payment date, independent of when the page opened. This includes renewals with no page.
const salesSQL = `
    , charges AS (
        SELECT account_id, 'flag.' || plan::text AS product, source, amount, currency, state::text, false AS cosmetic, livemode
        FROM payments WHERE paid_at >= $1 AND paid_at < $2 AND amount > 0
        UNION ALL
        SELECT account_id, product_id, source, amount, currency,
            CASE WHEN state = 'reversed' THEN 'taken_back' ELSE 'paid' END, true, livemode
        FROM cosmetic_orders WHERE paid_at >= $1 AND paid_at < $2 AND state IN ('paid', 'reversed')
        UNION ALL
        SELECT account_id, 'shekels', source, cents, 'eur', 'paid', false, true
        FROM live_topups WHERE paid_at >= $1 AND paid_at < $2
    ), matching AS (
        SELECT * FROM charges` + sales_query.Segment + `
    ), buyers AS (
        SELECT sha256(uuid_send(account_id)) AS account_hash, count(*) AS charges, sum(amount) AS gross,
            bool_and(currency = 'eur') AS eur,
            count(*) FILTER (WHERE state = 'taken_back') AS taken_back,
            count(*) FILTER (WHERE state = 'refused') AS refused,
            count(*) FILTER (WHERE cosmetic) AS cosmetics
        FROM matching WHERE livemode
        GROUP BY account_id
    ), active AS (
        SELECT DISTINCT account_hash FROM journey_events
        WHERE event = 'eligible' AND received_at >= $1 AND received_at < $2 AND $3 = '' AND $4 = ''
    )
    SELECT
        COALESCE(sum(charges), 0), count(b.account_hash), count(*) FILTER (WHERE charges > 1),
        COALESCE(sum(taken_back), 0), COALESCE(sum(refused), 0), COALESCE(sum(cosmetics), 0),
        count(a.account_hash), count(*) FILTER (WHERE a.account_hash IS NOT NULL AND b.account_hash IS NOT NULL),
        CASE WHEN bool_and(eur) FILTER (WHERE a.account_hash IS NOT NULL) IS NOT FALSE
             THEN COALESCE(sum(gross) FILTER (WHERE a.account_hash IS NOT NULL), 0) END,
        (SELECT count(*) FROM matching WHERE NOT livemode), (SELECT count(*) FROM matching WHERE livemode IS NULL)
    FROM buyers b FULL JOIN active a USING (account_hash)
`

func (q PostgresQuery) sales(ctx context.Context, db cppg.Querier, since, until time.Time, f *shopv1.GetJourneyFunnelRequest,
	answer *shopv1.GetJourneyFunnelResponse,
) error {
	checkouts := &shopv1.JourneyCheckouts{}
	totals := &shopv1.JourneySales{Outcomes: checkouts, Excluded: &shopv1.ExcludedReceipts{}}
	active := &shopv1.JourneyActiveSales{}
	args := []any{since, until, f.GetProduct(), f.GetSource()}
	if err := db.QueryRowContext(ctx, checkoutsSQL, args...).Scan(&totals.Created, &checkouts.KnownBuyers,
		&checkouts.Paid, &checkouts.Pending, &checkouts.Failed, &checkouts.Expired, &checkouts.Reversed,
		&checkouts.Refused, &checkouts.Unknown); err != nil {
		return fmt.Errorf("read shop checkout outcomes: %w", err)
	}
	if err := db.QueryRowContext(ctx, sales_query.WithTopUps(q.walletLive)+salesSQL, args...).Scan(&totals.Payments, &totals.Payers, &totals.RepeatPayers,
		&totals.TakenBack, &totals.Refused, &totals.CosmeticPayments, &active.Accounts, &active.Payers,
		&active.GrossEurCents, &totals.Excluded.Test, &totals.Excluded.Unknown); err != nil {
		return fmt.Errorf("read shop sales: %w", err)
	}
	if f.GetProduct() == "" && f.GetSource() == "" {
		totals.Active = active
	}
	answer.Sales = totals
	return nil
}

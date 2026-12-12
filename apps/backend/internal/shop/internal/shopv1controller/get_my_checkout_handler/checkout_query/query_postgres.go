package checkout_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/renewalmessage"
)

var ErrUnknown = errors.New("no such checkout")

func NewPostgresQuery(db cppg.Conn) PostgresQuery {
	return PostgresQuery{db: db}
}

type PostgresQuery struct {
	db      cppg.Conn
	expiry  Expiry
	limiter cpconnect.Limiter
}

type Expiry interface {
	CheckExpiry(ctx context.Context, id orders.CheckoutID, order orders.Snapshot, session string) error
}

func (q PostgresQuery) WithExpiryCheck(expiry Expiry, limiter cpconnect.Limiter) PostgresQuery {
	q.expiry, q.limiter = expiry, limiter
	return q
}

// Mine returns nothing unless the caller opened the page. A paid session or first invoice takes precedence over
// any failure notification. A renewal has no checkout id. Multiple matching payments are an error, never a guess.
func (q PostgresQuery) Mine(
	ctx context.Context, buyer orders.AccountID, id orders.CheckoutID,
) (*shopv1.GetMyCheckoutResponse, error) {
	receipt, err := q.local(ctx, buyer, id)
	if err != nil {
		return nil, err
	}
	if receipt.state != "pending" || receipt.session == "" || q.expiry == nil {
		return receipt.message()
	}
	if allowed, _ := q.limiter.Take(buyer.String()); !allowed {
		return receipt.message()
	}
	to, err := orders.TargetOf(orders.TargetKind(receipt.kind), receipt.target)
	if err != nil {
		return nil, fmt.Errorf("read the pending target: %w", err)
	}
	order := orders.Snapshot{Buyer: buyer, Plan: plans.Plan(receipt.plan), Target: to, AgreedAt: receipt.opened.UTC()}
	if err := q.expiry.CheckExpiry(ctx, id, order, receipt.session); err != nil {
		return nil, fmt.Errorf("check pending checkout: %w", err)
	}
	// A receipt may have arrived during inspection. Read it locally, without another probe.
	receipt, err = q.local(ctx, buyer, id)
	if err != nil {
		return nil, err
	}
	return receipt.message()
}

type checkout struct {
	plan, kind, target, state, session string
	opened                             time.Time
}

func (q PostgresQuery) local(ctx context.Context, buyer orders.AccountID, id orders.CheckoutID) (checkout, error) {
	var c checkout
	err := q.db.On(ctx).QueryRowContext(ctx, `
        SELECT c.plan::text, c.target_kind::text, c.target, COALESCE(c.session_id, ''), c.opened_at, COALESCE(
            (SELECT p.state::text FROM payments p
             WHERE p.checkout_id = c.checkout_id AND p.account_id = c.account_id
                AND p.plan = c.plan AND p.target_kind = c.target_kind AND p.target = c.target
                AND ((c.plan = 'week' AND p.id = c.session_id) OR
                    (c.plan IN ('month', 'year') AND left(p.id, 3) = 'in_'))),
            (SELECT e.outcome FROM stripe_events e
             WHERE e.checkout_id = c.checkout_id AND e.session_id = c.session_id
             ORDER BY e.received_at DESC, e.id DESC LIMIT 1),
            CASE WHEN c.expired_at IS NOT NULL THEN 'expired' ELSE 'pending' END)
        FROM checkouts c WHERE c.account_id = $1 AND c.checkout_id = $2
    `, uuid.UUID(buyer), string(id)).Scan(&c.plan, &c.kind, &c.target, &c.session, &c.opened, &c.state)
	if errors.Is(err, sql.ErrNoRows) {
		return checkout{}, ErrUnknown
	}
	if err != nil {
		return checkout{}, fmt.Errorf("failed to read the buyer's checkout: %w", err)
	}
	return c, nil
}

func (c checkout) message() (*shopv1.GetMyCheckoutResponse, error) {
	result := &shopv1.GetMyCheckoutResponse{Plan: renewalmessage.Plan(plans.Plan(c.plan))}
	if result.Plan == shopv1.Plan_PLAN_UNSPECIFIED {
		return nil, fmt.Errorf("unknown checkout plan %q", c.plan)
	}
	switch c.kind {
	case "submission":
		result.Target = &shopv1.GetMyCheckoutResponse_SubmissionId{SubmissionId: c.target}
	case "flag":
		result.Target = &shopv1.GetMyCheckoutResponse_Flag{Flag: c.target}
	default:
		return nil, fmt.Errorf("unknown checkout target %q", c.kind)
	}
	switch c.state {
	case "pending":
		result.State = shopv1.CheckoutState_CHECKOUT_STATE_PENDING
	case "paid":
		result.State = shopv1.CheckoutState_CHECKOUT_STATE_PAID
	case "taken_back":
		result.State = shopv1.CheckoutState_CHECKOUT_STATE_REVERSED
	case "failed":
		result.State = shopv1.CheckoutState_CHECKOUT_STATE_FAILED
	case "expired":
		result.State = shopv1.CheckoutState_CHECKOUT_STATE_EXPIRED
	case "refused":
		result.State = shopv1.CheckoutState_CHECKOUT_STATE_REFUND_PENDING
	default:
		return nil, fmt.Errorf("unknown checkout state %q", c.state)
	}
	return result, nil
}

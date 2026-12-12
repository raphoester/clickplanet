package checkout_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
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
	db cppg.Conn
}

// Mine returns nothing unless the caller opened the page. A paid session or first invoice takes precedence over
// any failure notification. A renewal has no checkout id. Multiple matching payments are an error, never a guess.
func (q PostgresQuery) Mine(
	ctx context.Context, buyer orders.AccountID, id orders.CheckoutID,
) (*shopv1.GetMyCheckoutResponse, error) {
	var plan, kind, target, state string
	err := q.db.On(ctx).QueryRowContext(ctx, `
        SELECT c.plan::text, c.target_kind::text, c.target, COALESCE(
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
    `, uuid.UUID(buyer), string(id)).Scan(&plan, &kind, &target, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUnknown
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the buyer's checkout: %w", err)
	}
	result := &shopv1.GetMyCheckoutResponse{Plan: renewalmessage.Plan(plans.Plan(plan))}
	if result.Plan == shopv1.Plan_PLAN_UNSPECIFIED {
		return nil, fmt.Errorf("unknown checkout plan %q", plan)
	}
	switch kind {
	case "submission":
		result.Target = &shopv1.GetMyCheckoutResponse_SubmissionId{SubmissionId: target}
	case "flag":
		result.Target = &shopv1.GetMyCheckoutResponse_Flag{Flag: target}
	default:
		return nil, fmt.Errorf("unknown checkout target %q", kind)
	}
	switch state {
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
		return nil, fmt.Errorf("unknown checkout state %q", state)
	}
	return result, nil
}

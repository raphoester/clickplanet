package rpc_planet_grants

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
)

type Planet interface {
	GrantCharges(context.Context, *connect.Request[planetv1.InternalGrantChargesRequest],
	) (*connect.Response[planetv1.InternalGrantChargesResponse], error)
}

func New(planet Planet) Grants {
	return Grants{planet: planet}
}

// Grants asks planet's wallet for a purchase's charges, kept for good under the purchase's id.
type Grants struct {
	planet Planet
}

var _ purchases.Keeper = Grants{}

func (g Grants) Grant(ctx context.Context, grant purchases.Grant) (uint32, error) {
	res, err := g.planet.GrantCharges(ctx, connect.NewRequest(&planetv1.InternalGrantChargesRequest{
		GrantId:   grant.Purchase.String(),
		AccountId: uuid.UUID(grant.Account).String(),
		Kind:      grant.Item.Theirs(),
		Amount:    grant.Quantity,
		Lasting:   true,
		Capacity:  grant.Item.Capacity(),
	}))
	if code := connect.CodeOf(err); code == connect.CodeInvalidArgument || code == connect.CodeFailedPrecondition {
		return 0, fmt.Errorf("%w: %w", purchases.ErrRefused, err)
	}
	if err != nil {
		return 0, fmt.Errorf("planet did not grant purchase %s: %w", grant.Purchase, err)
	}
	return res.Msg.GetKept(), nil
}

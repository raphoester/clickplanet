package rpc_progression_freezes

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
)

type Progression interface {
	GrantFreezes(context.Context, *connect.Request[progressionv1.InternalGrantFreezesRequest],
	) (*connect.Response[progressionv1.InternalGrantFreezesResponse], error)
}

func New(progression Progression) Freezes {
	return Freezes{progression: progression}
}

// Freezes asks progression for a purchase's streak freezes, under the purchase's id.
type Freezes struct {
	progression Progression
}

var _ purchases.Keeper = Freezes{}

func (f Freezes) Grant(ctx context.Context, grant purchases.Grant) (uint32, error) {
	res, err := f.progression.GrantFreezes(ctx, connect.NewRequest(&progressionv1.InternalGrantFreezesRequest{
		GrantId:   grant.Purchase.String(),
		AccountId: uuid.UUID(grant.Account).String(),
		Freezes:   grant.Quantity,
	}))
	if code := connect.CodeOf(err); code == connect.CodeInvalidArgument || code == connect.CodeFailedPrecondition {
		return 0, fmt.Errorf("%w: %w", purchases.ErrRefused, err)
	}
	if err != nil {
		return 0, fmt.Errorf("progression did not grant purchase %s: %w", grant.Purchase, err)
	}
	return res.Msg.GetKept(), nil
}

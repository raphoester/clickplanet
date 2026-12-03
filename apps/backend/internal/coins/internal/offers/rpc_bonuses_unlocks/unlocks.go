package rpc_bonuses_unlocks

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var ErrUnknownKind = errors.New("a kind of charge this build does not know")

type Bonuses interface {
	GetUnlockedKinds(context.Context, *connect.Request[bonusesv1.GetUnlockedKindsRequest],
	) (*connect.Response[bonusesv1.GetUnlockedKindsResponse], error)
}

func New(bonuses Bonuses) Unlocks {
	return Unlocks{bonuses: bonuses}
}

type Unlocks struct {
	bonuses Bonuses
}

var _ offers.Unlocks = Unlocks{}

func (u Unlocks) Unlocked(ctx context.Context, account cpsession.AccountID) ([]offers.Item, error) {
	res, err := u.bonuses.GetUnlockedKinds(ctx, connect.NewRequest(&bonusesv1.GetUnlockedKindsRequest{
		AccountId: uuid.UUID(account).String(),
	}))
	if err != nil {
		return nil, fmt.Errorf("the bonuses did not say what %s has unlocked: %w", account, err)
	}
	unlocked := make([]offers.Item, 0, len(res.Msg.GetKinds()))
	for _, theirs := range res.Msg.GetKinds() {
		kind, known := offers.ChargeOf(theirs)
		if !known {
			return nil, fmt.Errorf("%w: %s", ErrUnknownKind, theirs)
		}
		unlocked = append(unlocked, kind)
	}
	return unlocked, nil
}

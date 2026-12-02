package rpc_progression_locks

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var ErrUnknownKind = errors.New("a kind of charge this build does not know")

type Progression interface {
	GetLockedKinds(context.Context, *connect.Request[progressionv1.GetLockedKindsRequest],
	) (*connect.Response[progressionv1.GetLockedKindsResponse], error)
}

func New(progression Progression) Locks {
	return Locks{progression: progression}
}

type Locks struct {
	progression Progression
}

var _ offers.Locks = Locks{}

func (l Locks) Locked(ctx context.Context, account cpsession.AccountID) ([]offers.Kind, error) {
	res, err := l.progression.GetLockedKinds(ctx, connect.NewRequest(&progressionv1.GetLockedKindsRequest{
		AccountId: uuid.UUID(account).String(),
	}))
	if err != nil {
		return nil, fmt.Errorf("progression did not say what %s has not unlocked: %w", account, err)
	}
	locked := make([]offers.Kind, 0, len(res.Msg.GetKinds()))
	for _, theirs := range res.Msg.GetKinds() {
		kind, known := offers.KindOf(theirs)
		if !known {
			return nil, fmt.Errorf("%w: %s", ErrUnknownKind, theirs)
		}
		locked = append(locked, kind)
	}
	return locked, nil
}

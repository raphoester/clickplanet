package keep_unlocks_handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonuses"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/planetwords"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/unlocks"
)

var ErrUnknownKind = errors.New("not a kind the bonuses module draws")

type UseCase interface {
	Execute(ctx context.Context, account bonuses.Account, decision unlocks.Decision) error
}

func New(useCase UseCase) KeepUnlocksHandler {
	return KeepUnlocksHandler{useCase: useCase}
}

type KeepUnlocksHandler struct {
	useCase UseCase
}

func (h KeepUnlocksHandler) KeepUnlocks(
	ctx context.Context,
	req *connect.Request[bonusesv1.KeepUnlocksRequest],
) (*connect.Response[bonusesv1.KeepUnlocksResponse], error) {
	account, err := bonuses.ParseAccount(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	kinds, err := kindsOf(req.Msg.GetKinds())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = h.useCase.Execute(ctx, account, unlocks.DecisionOf(kinds, decidedAt(req.Msg)))
	switch {
	case errors.Is(err, unlocks.ErrNoTime):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&bonusesv1.KeepUnlocksResponse{}), nil
}

func kindsOf(theirs []planetv1.BonusKind) (bonuses.Unlocked, error) {
	kinds := make(bonuses.Unlocked, 0, len(theirs))
	for _, bonusKind := range theirs {
		kind, ok := planetwords.KindOf(bonusKind)
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrUnknownKind, bonusKind)
		}
		kinds = append(kinds, kind)
	}
	return kinds, nil
}

// A call with no time reads as the zero time, which the use case refuses, not as 1970.
func decidedAt(msg *bonusesv1.KeepUnlocksRequest) time.Time {
	if msg.GetDecidedAt() == nil {
		return time.Time{}
	}
	return msg.GetDecidedAt().AsTime()
}

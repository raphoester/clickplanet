package pay_level_up_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonuses"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/planetwords"
)

var ErrUnknownKind = errors.New("not a kind the bonuses module draws")

type UseCase interface {
	Execute(ctx context.Context, levelUp bonuses.LevelUp) error
}

func New(useCase UseCase) PayLevelUpHandler {
	return PayLevelUpHandler{useCase: useCase}
}

type PayLevelUpHandler struct {
	useCase UseCase
}

func (h PayLevelUpHandler) PayLevelUp(
	ctx context.Context,
	req *connect.Request[bonusesv1.PayLevelUpRequest],
) (*connect.Response[bonusesv1.PayLevelUpResponse], error) {
	levelUp, err := levelUpOf(req.Msg)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, levelUp); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it, planet's code kept.
	}
	return connect.NewResponse(&bonusesv1.PayLevelUpResponse{}), nil
}

func levelUpOf(msg *bonusesv1.PayLevelUpRequest) (bonuses.LevelUp, error) {
	account, err := bonuses.ParseAccount(msg.GetAccountId())
	if err != nil {
		return bonuses.LevelUp{}, err //nolint:wrapcheck // the parse names it.
	}
	grant, err := bonuses.GrantIDOf(msg.GetGrantId())
	if err != nil {
		return bonuses.LevelUp{}, err //nolint:wrapcheck // the parse names it.
	}
	unlocked := make(bonuses.Unlocked, 0, len(msg.GetUnlocked()))
	for _, bonusKind := range msg.GetUnlocked() {
		kind, ok := planetwords.KindOf(bonusKind)
		if !ok {
			return bonuses.LevelUp{}, fmt.Errorf("%w: %s", ErrUnknownKind, bonusKind)
		}
		unlocked = append(unlocked, kind)
	}
	return bonuses.LevelUp{Account: account, Grant: grant, Unlocked: unlocked}, nil
}

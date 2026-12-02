package get_unlocked_kinds_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonuses"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/planetwords"
)

var ErrInvalidAccount = errors.New("not an account id")

type Unlocks interface {
	Unlocked(ctx context.Context, account bonuses.Account) (bonuses.Unlocked, error)
}

func New(unlocks Unlocks, rules func() bonuses.Rules) GetUnlockedKindsHandler {
	return GetUnlockedKindsHandler{unlocks: unlocks, rules: rules}
}

// GetUnlockedKindsHandler answers the kinds an account has whatever the gates, for the coins' shop.
type GetUnlockedKindsHandler struct {
	unlocks Unlocks
	rules   func() bonuses.Rules
}

func (h GetUnlockedKindsHandler) GetUnlockedKinds(
	ctx context.Context, req *connect.Request[bonusesv1.GetUnlockedKindsRequest],
) (*connect.Response[bonusesv1.GetUnlockedKindsResponse], error) {
	id, err := uuid.Parse(req.Msg.GetAccountId())
	if err != nil || id == uuid.Nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: %q", ErrInvalidAccount, req.Msg.GetAccountId()))
	}
	unlocked, err := h.unlocks.Unlocked(ctx, bonuses.Account(id.String()))
	if err != nil {
		return nil, err //nolint:wrapcheck // the store named it; the error net keeps it off the wire.
	}

	available := h.rules().Available(unlocked)
	kinds := make([]planetv1.BonusKind, 0, len(available))
	for _, kind := range available {
		kinds = append(kinds, planetwords.Kind(kind))
	}
	return connect.NewResponse(&bonusesv1.GetUnlockedKindsResponse{Kinds: kinds}), nil
}

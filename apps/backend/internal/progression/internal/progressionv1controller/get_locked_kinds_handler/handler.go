package get_locked_kinds_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/planetwords"
)

type Levels interface {
	Levels(ctx context.Context, accounts []accounts.AccountID) (levels.ByAccount, error)
}

func New(levels Levels) GetLockedKindsHandler {
	return GetLockedKindsHandler{levels: levels}
}

type GetLockedKindsHandler struct {
	levels Levels
}

func (h GetLockedKindsHandler) GetLockedKinds(
	ctx context.Context, req *connect.Request[progressionv1.GetLockedKindsRequest],
) (*connect.Response[progressionv1.GetLockedKindsResponse], error) {
	account, err := accounts.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	kept, err := h.levels.Levels(ctx, []accounts.AccountID{account})
	if err != nil {
		return nil, fmt.Errorf("failed to read the level of %s: %w", account, err)
	}

	locked := levels.Ladder{}.LockedAt(kept[account])
	kinds := make([]planetv1.BonusKind, 0, len(locked))
	for _, kind := range locked {
		theirs, err := planetwords.BonusKind(kind)
		if err != nil {
			return nil, err //nolint:wrapcheck // the sentinel names the kind.
		}
		kinds = append(kinds, theirs)
	}
	return connect.NewResponse(&progressionv1.GetLockedKindsResponse{Kinds: kinds}), nil
}

package kick_player_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

type UseCase interface {
	Execute(ctx context.Context, by clash.AccountID, id clash.ID, account clash.AccountID) error
}

func New(useCase UseCase) KickPlayerHandler {
	return KickPlayerHandler{useCase: useCase}
}

type KickPlayerHandler struct {
	useCase UseCase
}

func (h KickPlayerHandler) KickPlayer(
	ctx context.Context,
	req *connect.Request[clashesv1.KickPlayerRequest],
) (*connect.Response[clashesv1.KickPlayerResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := caller.ClashOf(req.Msg.GetClashId())
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	kicked, err := clash.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, player, id, kicked); err != nil {
		return nil, clashmessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&clashesv1.KickPlayerResponse{}), nil
}

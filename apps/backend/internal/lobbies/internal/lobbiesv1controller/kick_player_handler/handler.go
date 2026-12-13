package kick_player_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbymessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type UseCase interface {
	Execute(ctx context.Context, by lobby.AccountID, id lobby.ID, account lobby.AccountID) error
}

func New(useCase UseCase) KickPlayerHandler {
	return KickPlayerHandler{useCase: useCase}
}

type KickPlayerHandler struct {
	useCase UseCase
}

func (h KickPlayerHandler) KickPlayer(
	ctx context.Context,
	req *connect.Request[lobbiesv1.KickPlayerRequest],
) (*connect.Response[lobbiesv1.KickPlayerResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := caller.LobbyOf(req.Msg.GetLobbyId())
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	kicked, err := lobby.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, player, id, kicked); err != nil {
		return nil, lobbymessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&lobbiesv1.KickPlayerResponse{}), nil
}

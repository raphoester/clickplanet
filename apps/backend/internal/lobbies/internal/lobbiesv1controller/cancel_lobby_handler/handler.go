package cancel_lobby_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbymessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type UseCase interface {
	Execute(ctx context.Context, id lobby.ID) (lobby.Phase, error)
}

func New(useCase UseCase) CancelLobbyHandler {
	return CancelLobbyHandler{useCase: useCase}
}

type CancelLobbyHandler struct {
	useCase UseCase
}

func (h CancelLobbyHandler) CancelLobby(
	ctx context.Context,
	req *connect.Request[lobbiesv1.CancelLobbyRequest],
) (*connect.Response[lobbiesv1.CancelLobbyResponse], error) {
	id, err := caller.LobbyOf(req.Msg.GetLobbyId())
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	phase, err := h.useCase.Execute(ctx, id)
	if err != nil {
		return nil, lobbymessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&lobbiesv1.CancelLobbyResponse{Phase: lobbymessage.Phase(phase)}), nil
}

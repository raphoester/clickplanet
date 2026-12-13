package lock_lobby_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbymessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type UseCase interface {
	Execute(ctx context.Context, by lobby.AccountID, id lobby.ID) error
}

func New(useCase UseCase) LockLobbyHandler {
	return LockLobbyHandler{useCase: useCase}
}

type LockLobbyHandler struct {
	useCase UseCase
}

func (h LockLobbyHandler) LockLobby(
	ctx context.Context,
	req *connect.Request[lobbiesv1.LockLobbyRequest],
) (*connect.Response[lobbiesv1.LockLobbyResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := caller.LobbyOf(req.Msg.GetLobbyId())
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	if err := h.useCase.Execute(ctx, player, id); err != nil {
		return nil, lobbymessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&lobbiesv1.LockLobbyResponse{}), nil
}

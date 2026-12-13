package get_my_lobby_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type Query interface {
	Mine(ctx context.Context, account lobby.AccountID) (*lobbiesv1.Lobby, error)
}

func New(query Query) GetMyLobbyHandler {
	return GetMyLobbyHandler{query: query}
}

type GetMyLobbyHandler struct {
	query Query
}

func (h GetMyLobbyHandler) GetMyLobby(
	ctx context.Context,
	_ *connect.Request[lobbiesv1.GetMyLobbyRequest],
) (*connect.Response[lobbiesv1.GetMyLobbyResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	mine, err := h.query.Mine(ctx, player)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	res := connect.NewResponse(&lobbiesv1.GetMyLobbyResponse{Lobby: mine})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}

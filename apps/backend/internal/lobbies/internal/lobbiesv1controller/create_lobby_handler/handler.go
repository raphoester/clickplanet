package create_lobby_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbymessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/create_lobby_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in create_lobby_usecase.Request) (lobby.ID, error)
}

func New(useCase UseCase) CreateLobbyHandler {
	return CreateLobbyHandler{useCase: useCase}
}

type CreateLobbyHandler struct {
	useCase UseCase
}

func (h CreateLobbyHandler) CreateLobby(
	ctx context.Context,
	req *connect.Request[lobbiesv1.CreateLobbyRequest],
) (*connect.Response[lobbiesv1.CreateLobbyResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := h.useCase.Execute(ctx, create_lobby_usecase.Request{
		Organiser: player, Province: req.Msg.GetProvinceId(), TeamSize: req.Msg.GetTeamSize(), Count: req.Msg.GetCount(),
	})
	if err != nil {
		return nil, lobbymessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&lobbiesv1.CreateLobbyResponse{LobbyId: id.String()}), nil
}

package set_bet_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbymessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type UseCase interface {
	Execute(ctx context.Context, account lobby.AccountID, id lobby.ID, bet lobby.Bet) error
}

func New(useCase UseCase) SetBetHandler {
	return SetBetHandler{useCase: useCase}
}

type SetBetHandler struct {
	useCase UseCase
}

func (h SetBetHandler) SetBet(
	ctx context.Context,
	req *connect.Request[lobbiesv1.SetBetRequest],
) (*connect.Response[lobbiesv1.SetBetResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := caller.LobbyOf(req.Msg.GetLobbyId())
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	bet := lobby.Bet{Epicentre: lobby.TileID(req.Msg.GetBet().GetEpicentreTileId()), Count: req.Msg.GetBet().GetCount()}
	if err := h.useCase.Execute(ctx, player, id, bet); err != nil {
		return nil, lobbymessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&lobbiesv1.SetBetResponse{}), nil
}

package set_bet_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

type UseCase interface {
	Execute(ctx context.Context, account clash.AccountID, id clash.ID, bet clash.Bet) error
}

func New(useCase UseCase) SetBetHandler {
	return SetBetHandler{useCase: useCase}
}

type SetBetHandler struct {
	useCase UseCase
}

func (h SetBetHandler) SetBet(
	ctx context.Context,
	req *connect.Request[clashesv1.SetBetRequest],
) (*connect.Response[clashesv1.SetBetResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := caller.ClashOf(req.Msg.GetClashId())
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	bet := clash.Bet{Epicentre: clash.TileID(req.Msg.GetBet().GetEpicentreTileId()), Count: req.Msg.GetBet().GetCount()}
	if err := h.useCase.Execute(ctx, player, id, bet); err != nil {
		return nil, clashmessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&clashesv1.SetBetResponse{}), nil
}

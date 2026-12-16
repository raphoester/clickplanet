package change_clash_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

type UseCase interface {
	Execute(ctx context.Context, by clash.AccountID, id clash.ID, game clash.Game, teamSize uint32) error
}

func New(useCase UseCase) ChangeClashHandler {
	return ChangeClashHandler{useCase: useCase}
}

type ChangeClashHandler struct {
	useCase UseCase
}

func (h ChangeClashHandler) ChangeClash(
	ctx context.Context,
	req *connect.Request[clashesv1.ChangeClashRequest],
) (*connect.Response[clashesv1.ChangeClashResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := caller.ClashOf(req.Msg.GetClashId())
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	if err := h.useCase.Execute(ctx, player, id, clashmessage.GameOf(req.Msg.GetGame()), req.Msg.GetTeamSize()); err != nil {
		return nil, clashmessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&clashesv1.ChangeClashResponse{}), nil
}

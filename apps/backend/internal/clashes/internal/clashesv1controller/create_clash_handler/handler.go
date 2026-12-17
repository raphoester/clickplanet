package create_clash_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/create_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

type UseCase interface {
	Execute(ctx context.Context, in create_clash_usecase.Request) (clash.ID, error)
}

func New(useCase UseCase) CreateClashHandler {
	return CreateClashHandler{useCase: useCase}
}

type CreateClashHandler struct {
	useCase UseCase
}

func (h CreateClashHandler) CreateClash(
	ctx context.Context,
	req *connect.Request[clashesv1.CreateClashRequest],
) (*connect.Response[clashesv1.CreateClashResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := h.useCase.Execute(ctx, create_clash_usecase.Request{
		Organiser: player, Province: req.Msg.GetProvinceId(), Game: clashmessage.GameOf(req.Msg.GetGame()),
		TeamSize: req.Msg.GetTeamSize(), Count: req.Msg.GetCount(), FixedBuyIn: req.Msg.GetFixedBuyIn(),
	})
	if err != nil {
		return nil, clashmessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&clashesv1.CreateClashResponse{ClashId: id.String()}), nil
}

package cancel_clash_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

type UseCase interface {
	Execute(ctx context.Context, id clash.ID) (clash.Phase, error)
}

func New(useCase UseCase) CancelClashHandler {
	return CancelClashHandler{useCase: useCase}
}

type CancelClashHandler struct {
	useCase UseCase
}

func (h CancelClashHandler) CancelClash(
	ctx context.Context,
	req *connect.Request[clashesv1.CancelClashRequest],
) (*connect.Response[clashesv1.CancelClashResponse], error) {
	id, err := caller.ClashOf(req.Msg.GetClashId())
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	phase, err := h.useCase.Execute(ctx, id)
	if err != nil {
		return nil, clashmessage.ToConnect(err) //nolint:wrapcheck // a refusal's code, or the error net.
	}
	return connect.NewResponse(&clashesv1.CancelClashResponse{Phase: clashmessage.Phase(phase)}), nil
}

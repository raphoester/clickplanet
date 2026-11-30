package set_emails_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/set_emails_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type UseCase interface {
	Execute(ctx context.Context, in set_emails_usecase.In) error
}

func New(useCase UseCase) SetEmailsHandler {
	return SetEmailsHandler{useCase: useCase}
}

type SetEmailsHandler struct {
	useCase UseCase
}

func (h SetEmailsHandler) SetEmails(
	ctx context.Context,
	req *connect.Request[promov1.SetEmailsRequest],
) (*connect.Response[promov1.SetEmailsResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}

	on := req.Msg.GetOn()
	err = h.useCase.Execute(ctx, set_emails_usecase.In{Account: account, Linked: cpctx.GetLinked(ctx), On: on})
	switch {
	case errors.Is(err, optouts.ErrGuest):
		return nil, connect.NewError(connect.CodePermissionDenied, optouts.ErrGuest)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&promov1.SetEmailsResponse{On: on}), nil
}

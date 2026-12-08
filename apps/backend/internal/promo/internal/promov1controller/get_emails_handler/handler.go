package get_emails_handler

import (
	"context"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type Query interface {
	EmailsOn(ctx context.Context, account accounts.AccountID) (bool, error)
}

func New(query Query) GetEmailsHandler {
	return GetEmailsHandler{query: query}
}

type GetEmailsHandler struct {
	query Query
}

func (h GetEmailsHandler) GetEmails(
	ctx context.Context,
	_ *connect.Request[promov1.GetEmailsRequest],
) (*connect.Response[promov1.GetEmailsResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	if !cpctx.GetLinked(ctx) {
		return nil, connect.NewError(connect.CodePermissionDenied, optouts.ErrGuest)
	}

	on, err := h.query.EmailsOn(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&promov1.GetEmailsResponse{On: on}), nil
}

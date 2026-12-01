package resume_emails_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
)

type UseCase interface {
	Execute(ctx context.Context, key keys.Key, on bool) error
}

func New(useCase UseCase) ResumeEmailsHandler {
	return ResumeEmailsHandler{useCase: useCase}
}

type ResumeEmailsHandler struct {
	useCase UseCase
}

// The same page's Turn them back on.
func (h ResumeEmailsHandler) ResumeEmails(
	ctx context.Context,
	req *connect.Request[promov1.ResumeEmailsRequest],
) (*connect.Response[promov1.ResumeEmailsResponse], error) {
	key, err := keys.KeyOf(req.Msg.GetKey())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, keys.ErrInvalidKey)
	}

	err = h.useCase.Execute(ctx, key, true)
	switch {
	case errors.Is(err, keys.ErrUnknownKey):
		return nil, connect.NewError(connect.CodeNotFound, keys.ErrUnknownKey)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&promov1.ResumeEmailsResponse{}), nil
}

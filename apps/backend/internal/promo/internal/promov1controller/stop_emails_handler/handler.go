package stop_emails_handler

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

func New(useCase UseCase) StopEmailsHandler {
	return StopEmailsHandler{useCase: useCase}
}

type StopEmailsHandler struct {
	useCase UseCase
}

// The page a mail's Unsubscribe link opens: its button, pressed, and never the load, which a mail scanner makes too.
func (h StopEmailsHandler) StopEmails(
	ctx context.Context,
	req *connect.Request[promov1.StopEmailsRequest],
) (*connect.Response[promov1.StopEmailsResponse], error) {
	key, err := keys.KeyOf(req.Msg.GetKey())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, keys.ErrInvalidKey)
	}

	err = h.useCase.Execute(ctx, key, false)
	switch {
	case errors.Is(err, keys.ErrUnknownKey):
		return nil, connect.NewError(connect.CodeNotFound, keys.ErrUnknownKey)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&promov1.StopEmailsResponse{}), nil
}

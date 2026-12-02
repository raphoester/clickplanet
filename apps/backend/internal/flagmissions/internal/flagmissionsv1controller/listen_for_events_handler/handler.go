package listen_for_events_handler

import (
	"context"

	"connectrpc.com/connect"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/caller"
)

type UseCase interface {
	Execute(ctx context.Context, account flagmissions.AccountID, sink listen_for_events_usecase.Sink) error
}

func New(useCase UseCase) ListenForEventsHandler {
	return ListenForEventsHandler{useCase: useCase}
}

type ListenForEventsHandler struct {
	useCase UseCase
}

func (h ListenForEventsHandler) ListenForEvents(
	ctx context.Context,
	_ *connect.Request[flagmissionsv1.ListenForEventsRequest],
	stream *connect.ServerStream[flagmissionsv1.FlagMissionEvent],
) error {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return err //nolint:wrapcheck // already the connect error the caller reads.
	}

	return h.useCase.Execute(ctx, account, NewSink(stream)) //nolint:wrapcheck // the error net answers it.
}

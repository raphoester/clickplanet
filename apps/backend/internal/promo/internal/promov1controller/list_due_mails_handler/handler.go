package list_due_mails_handler

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds"
)

// The widest window read.
const maxWithin = 30 * 24 * time.Hour

type UseCase interface {
	Execute(ctx context.Context, within time.Duration) ([]rounds.Due, error)
}

func New(useCase UseCase) ListDueMailsHandler {
	return ListDueMailsHandler{useCase: useCase}
}

type ListDueMailsHandler struct {
	useCase UseCase
}

func (h ListDueMailsHandler) ListDueMails(
	ctx context.Context, req *connect.Request[promov1.ListDueMailsRequest],
) (*connect.Response[promov1.ListDueMailsResponse], error) {
	within := req.Msg.GetWithin().AsDuration()
	if within <= 0 || within > maxWithin {
		return nil, connect.NewError(connect.CodeInvalidArgument,
			fmt.Errorf("a window of %s: more than nothing and %s at most", within, maxWithin))
	}
	due, err := h.useCase.Execute(ctx, within)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	answer := &promov1.ListDueMailsResponse{Due: make([]*promov1.DueMail, 0, len(due))}
	for _, step := range due {
		answer.Due = append(answer.Due, &promov1.DueMail{
			AccountId: step.Account.String(), Scenario: string(step.Scenario), Step: uint32(step.Step + 1), //nolint:gosec // 10 steps at most.
			DueAt: timestamppb.New(step.At), LastCall: step.LastCall,
		})
	}
	return connect.NewResponse(answer), nil
}

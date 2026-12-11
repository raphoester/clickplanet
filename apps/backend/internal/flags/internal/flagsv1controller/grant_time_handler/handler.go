package grant_time_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/creditmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

type UseCase interface {
	Execute(ctx context.Context, paid grants.Paid) error
}

func New(useCase UseCase) GrantTimeHandler {
	return GrantTimeHandler{useCase: useCase}
}

// A payment's time, under its payment's id: asked again, it answers what it answered first.
type GrantTimeHandler struct {
	useCase UseCase
}

func (h GrantTimeHandler) GrantTime(
	ctx context.Context,
	req *connect.Request[flagsv1.GrantTimeRequest],
) (*connect.Response[flagsv1.GrantTimeResponse], error) {
	paid, err := paidOf(req.Msg)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = h.useCase.Execute(ctx, paid)
	switch {
	case errors.Is(err, grants.ErrRefused):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&flagsv1.GrantTimeResponse{}), nil
}

func paidOf(msg *flagsv1.GrantTimeRequest) (grants.Paid, error) {
	period, err := creditmessage.PeriodOf(msg.GetPeriod())
	if err != nil {
		return grants.Paid{}, err //nolint:wrapcheck // the parse names it.
	}
	if err := errors.Join(msg.GetOrderedAt().CheckValid(), msg.GetPaidAt().CheckValid()); err != nil {
		return grants.Paid{}, fmt.Errorf("a payment's order and payment times: %w", err)
	}
	paid, err := grants.ParsePaid(msg.GetGrantId(), msg.GetTarget().GetSubmissionId(), msg.GetTarget().GetFlag(),
		period, msg.GetAccountId(), msg.GetOrderedAt().AsTime(), msg.GetPaidAt().AsTime())
	if err != nil {
		return grants.Paid{}, err //nolint:wrapcheck // the parse names it.
	}
	return paid, nil
}

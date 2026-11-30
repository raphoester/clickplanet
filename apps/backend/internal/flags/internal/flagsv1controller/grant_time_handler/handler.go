package grant_time_handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

type UseCase interface {
	Execute(ctx context.Context, paid grants.Paid) error
}

func New(useCase UseCase, logger *slog.Logger) GrantTimeHandler {
	return GrantTimeHandler{useCase: useCase, logger: logger}
}

// GrantTimeHandler is the call's edge: a payment's time, granted once, and the same answer each time it is asked.
type GrantTimeHandler struct {
	useCase UseCase
	logger  *slog.Logger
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
	attributes := []any{
		slog.String("grant", paid.Grant.String()), slog.String("submission", req.Msg.GetTarget().GetSubmissionId()),
		slog.String("flag", req.Msg.GetTarget().GetFlag()), slog.String("period", string(paid.Period)),
		slog.String("account", paid.By.String()),
	}
	switch {
	case errors.Is(err, grants.ErrRefused):
		h.logger.WarnContext(ctx, "a payment granted no time", append(attributes, slog.Any("error", err))...)
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	h.logger.InfoContext(ctx, "time paid for granted", attributes...)
	return connect.NewResponse(&flagsv1.GrantTimeResponse{}), nil
}

func paidOf(req *flagsv1.GrantTimeRequest) (grants.Paid, error) {
	period, err := periodOf(req.GetPeriod())
	if err != nil {
		return grants.Paid{}, err
	}
	paid, err := grants.ParsePaid(req.GetGrantId(), req.GetTarget().GetSubmissionId(), req.GetTarget().GetFlag(),
		period, req.GetAccountId(), req.GetOrderedAt().AsTime(), req.GetPaidAt().AsTime())
	if err != nil {
		return grants.Paid{}, err //nolint:wrapcheck // the parse names it.
	}
	if until := req.GetOpenAtLeastUntil(); until != nil {
		paid.OpenAtLeastUntil = until.AsTime()
	}
	return paid, nil
}

func periodOf(period flagsv1.TimePeriod) (grants.Period, error) {
	switch period {
	case flagsv1.TimePeriod_TIME_PERIOD_WEEK:
		return grants.Week, nil
	case flagsv1.TimePeriod_TIME_PERIOD_MONTH:
		return grants.Month, nil
	case flagsv1.TimePeriod_TIME_PERIOD_YEAR:
		return grants.Year, nil
	case flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED:
	}
	return "", fmt.Errorf("%w: %v", grants.ErrInvalidPeriod, period)
}

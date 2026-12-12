package get_commerce_report_handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce"
)

var ErrTooLarge = errors.New("this month exceeds the report limit of 50,000 charges")

type Query interface {
	Report(ctx context.Context, start time.Time) (*shopv1.GetCommerceReportResponse, error)
}

type GetCommerceReportHandler struct {
	query Query
	clock cptime.Clock
}

func New(query Query, clock cptime.Clock) GetCommerceReportHandler {
	return GetCommerceReportHandler{query: query, clock: clock}
}

func (h GetCommerceReportHandler) GetCommerceReport(
	ctx context.Context, req *connect.Request[shopv1.GetCommerceReportRequest],
) (*connect.Response[shopv1.GetCommerceReportResponse], error) {
	start, err := commerce.MonthStart(req.Msg.GetMonth(), h.clock.Now())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	answer, err := h.query.Report(ctx, start)
	if errors.Is(err, ErrTooLarge) {
		return nil, connect.NewError(connect.CodeResourceExhausted, ErrTooLarge)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the commerce report: %w", err)
	}
	response := connect.NewResponse(answer)
	response.Header().Set("Cache-Control", "no-store")
	return response, nil
}

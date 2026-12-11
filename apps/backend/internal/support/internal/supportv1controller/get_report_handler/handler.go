package get_report_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/get_report_handler/report_query"
)

type Query interface {
	Report(ctx context.Context, id uuid.UUID) (*supportv1.GetReportResponse, error)
}

func New(query Query) GetReportHandler {
	return GetReportHandler{query: query}
}

type GetReportHandler struct {
	query Query
}

func (h GetReportHandler) GetReport(
	ctx context.Context,
	req *connect.Request[supportv1.GetReportRequest],
) (*connect.Response[supportv1.GetReportResponse], error) {
	id, err := uuid.Parse(req.Msg.GetReportId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	report, err := h.query.Report(ctx, id)
	switch {
	case errors.Is(err, report_query.ErrUnknownReport):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(report), nil
}

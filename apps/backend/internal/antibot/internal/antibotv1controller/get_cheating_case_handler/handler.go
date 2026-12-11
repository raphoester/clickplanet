package get_cheating_case_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_cheating_case_handler/cheating_case_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
)

type Query interface {
	CheatingCase(ctx context.Context, report cheating_cases.ReportID) (*antibotv1.GetCheatingCaseResponse, error)
}

func New(query Query) GetCheatingCaseHandler {
	return GetCheatingCaseHandler{query: query}
}

type GetCheatingCaseHandler struct {
	query Query
}

func (h GetCheatingCaseHandler) GetCheatingCase(
	ctx context.Context,
	req *connect.Request[antibotv1.GetCheatingCaseRequest],
) (*connect.Response[antibotv1.GetCheatingCaseResponse], error) {
	report, err := cheating_cases.ReportIDOf(req.Msg.GetReportId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	frozen, err := h.query.CheatingCase(ctx, report)
	switch {
	case err == nil:
		return connect.NewResponse(frozen), nil
	case errors.Is(err, cheating_case_query.ErrNoCase):
		return nil, connect.NewError(connect.CodeNotFound, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}

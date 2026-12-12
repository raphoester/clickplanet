package get_journey_funnel_handler

import (
	"context"
	"errors"
	"slices"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys"
)

type Query interface {
	Funnel(ctx context.Context, filters *shopv1.GetJourneyFunnelRequest) (*shopv1.GetJourneyFunnelResponse, error)
}

type GetJourneyFunnelHandler struct {
	query Query
}

func New(query Query) GetJourneyFunnelHandler {
	return GetJourneyFunnelHandler{query: query}
}

func (h GetJourneyFunnelHandler) GetJourneyFunnel(ctx context.Context, req *connect.Request[shopv1.GetJourneyFunnelRequest]) (*connect.Response[shopv1.GetJourneyFunnelResponse], error) {
	if operator := cpctx.GetOperator(ctx); operator.Account() == cpsession.NoAccount || operator.Client() != "" {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("an operator is required"))
	}
	f := req.Msg
	if f.GetDays() < 1 || f.GetDays() > journeys.RetentionDays || !journeys.Valid(f) ||
		!slices.Contains([]string{"", "guest", "registered"}, f.GetAccountType()) ||
		!slices.Contains([]string{"", "unknown", "day_one", "week_one", "returning"}, f.GetTenure()) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid shop filters or window"))
	}
	answer, err := h.query.Funnel(ctx, f)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	response := connect.NewResponse(answer)
	response.Header().Set("Cache-Control", "no-store")
	return response, nil
}

package get_guides_handler

import (
	"context"

	"connectrpc.com/connect"

	guidesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
)

type Query interface {
	Marks(ctx context.Context, account marks.AccountID) (*guidesv1.GetGuidesResponse, error)
}

func New(query Query) GetGuidesHandler {
	return GetGuidesHandler{query: query}
}

type GetGuidesHandler struct {
	query Query
}

func (h GetGuidesHandler) GetGuides(
	ctx context.Context,
	_ *connect.Request[guidesv1.GetGuidesRequest],
) (*connect.Response[guidesv1.GetGuidesResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	answer, err := h.query.Marks(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(answer), nil
}

package list_my_submissions_handler

import (
	"context"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type Query interface {
	Mine(ctx context.Context, account catalog.AccountID) (*flagsv1.ListMySubmissionsResponse, error)
}

type Credits interface {
	Held(ctx context.Context, account catalog.AccountID) ([]*flagsv1.Credit, error)
}

func New(query Query, credits Credits) ListMySubmissionsHandler {
	return ListMySubmissionsHandler{query: query, credits: credits}
}

type ListMySubmissionsHandler struct {
	query   Query
	credits Credits
}

func (h ListMySubmissionsHandler) ListMySubmissions(
	ctx context.Context,
	_ *connect.Request[flagsv1.ListMySubmissionsRequest],
) (*connect.Response[flagsv1.ListMySubmissionsResponse], error) {
	account, err := submissions.FounderOf(cpctx.GetAccount(ctx), cpctx.GetLinked(ctx))
	if err != nil {
		return connect.NewResponse(&flagsv1.ListMySubmissionsResponse{}), nil //nolint:nilerr // a guest founded none.
	}
	mine, err := h.query.Mine(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	if mine.Credits, err = h.credits.Held(ctx, account); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(mine), nil
}

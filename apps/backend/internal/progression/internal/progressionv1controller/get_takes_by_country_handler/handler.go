package get_takes_by_country_handler

import (
	"context"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/caller"
)

type Query interface {
	TakesByCountry(ctx context.Context, account accounts.AccountID) (*progressionv1.GetTakesByCountryResponse, error)
}

func New(query Query) GetTakesByCountryHandler {
	return GetTakesByCountryHandler{query: query}
}

type GetTakesByCountryHandler struct {
	query Query
}

func (h GetTakesByCountryHandler) GetTakesByCountry(
	ctx context.Context,
	_ *connect.Request[progressionv1.GetTakesByCountryRequest],
) (*connect.Response[progressionv1.GetTakesByCountryResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	taken, err := h.query.TakesByCountry(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(taken), nil
}

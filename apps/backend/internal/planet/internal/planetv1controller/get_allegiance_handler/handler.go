package get_allegiance_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/allegiancemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
)

type Query interface {
	Allegiance(ctx context.Context, account allegiances.Account) (*planetv1.GetAllegianceResponse, error)
}

func New(query Query) GetAllegianceHandler {
	return GetAllegianceHandler{query: query}
}

type GetAllegianceHandler struct {
	query   Query
	Support clicks.SupportReader
}

func (h GetAllegianceHandler) GetAllegiance(
	ctx context.Context,
	req *connect.Request[planetv1.GetAllegianceRequest],
) (*connect.Response[planetv1.GetAllegianceResponse], error) {
	account := allegiances.AccountOf(clicks.PayerOf(ctx))
	// An empty answer would tell the page to drop the player's flag and its chat room.
	if account == allegiances.NoAccount && req.Header().Get(cpconnect.SessionHeader) != "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, allegiances.ErrNoAccount)
	}

	allegiance, err := h.Allegiance(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(allegiance), nil
}

func (h GetAllegianceHandler) Allegiance(ctx context.Context, account allegiances.Account) (*planetv1.GetAllegianceResponse, error) {
	allegiance, err := h.query.Allegiance(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	if h.Support != nil && account != allegiances.NoAccount {
		allegiance.Allegiance = allegiancemessage.Active(allegiance.GetAllegiance(), h.Support.SupportOf(string(account)))
	}
	return allegiance, nil
}

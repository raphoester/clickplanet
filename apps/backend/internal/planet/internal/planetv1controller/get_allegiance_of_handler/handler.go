package get_allegiance_of_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/allegiancemessage"
)

type Query interface {
	Allegiance(ctx context.Context, account allegiances.Account) (*planetv1.GetAllegianceResponse, error)
}

func New(query Query) GetAllegianceOfHandler {
	return GetAllegianceOfHandler{query: query}
}

type GetAllegianceOfHandler struct {
	query   Query
	Support clicks.SupportReader
}

func (h GetAllegianceOfHandler) GetAllegianceOf(
	ctx context.Context,
	req *connect.Request[planetv1.GetAllegianceOfRequest],
) (*connect.Response[planetv1.GetAllegianceOfResponse], error) {
	account, err := allegiances.AccountFrom(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if h.Support != nil {
		if side := h.Support.SupportOf(string(account)); side.Supporting {
			return connect.NewResponse(&planetv1.GetAllegianceOfResponse{Allegiance: allegiancemessage.Active(nil, side)}), nil
		}
	}
	if req.Msg.GetTemporaryOnly() {
		return connect.NewResponse(&planetv1.GetAllegianceOfResponse{}), nil
	}
	held, err := h.query.Allegiance(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	// A pledge may have changed while the database was answering, after
	// an already-open room's revocation was broadcast.
	flag := held.GetAllegiance()
	if h.Support != nil {
		flag = allegiancemessage.Active(flag, h.Support.SupportOf(string(account)))
	}
	return connect.NewResponse(&planetv1.GetAllegianceOfResponse{Allegiance: flag}), nil
}

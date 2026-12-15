package get_territories_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
)

type Query interface {
	Territories() *planetv1.GetTerritoriesResponse
}

type Transfers interface {
	NetTransfers(since time.Time) map[string]int64
}

func New(query Query, transfers Transfers) GetTerritoriesHandler {
	return GetTerritoriesHandler{query: query, transfers: transfers}
}

type GetTerritoriesHandler struct {
	query     Query
	transfers Transfers
}

func (h GetTerritoriesHandler) GetTerritories(
	_ context.Context,
	req *connect.Request[planetv1.GetTerritoriesRequest],
) (*connect.Response[planetv1.GetTerritoriesResponse], error) {
	answer := h.query.Territories()
	if since := req.Msg.GetTransfersSince(); since != nil {
		answer.NetTransfers = h.transfers.NetTransfers(since.AsTime())
	}
	return connect.NewResponse(answer), nil
}

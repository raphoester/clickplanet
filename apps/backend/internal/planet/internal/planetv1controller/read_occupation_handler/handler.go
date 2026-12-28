package read_occupation_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/planetmessage"
)

type Reader interface {
	ReadOccupation(epoch uint32, batch string, cursor uint64, terrain bool) clicks.OccupationView
}

type ReadOccupationHandler struct{ reader Reader }

func New(r Reader) ReadOccupationHandler { return ReadOccupationHandler{reader: r} }

func (h ReadOccupationHandler) ReadOccupation(_ context.Context, req *connect.Request[planetv1.ReadOccupationRequest]) (*connect.Response[planetv1.ReadOccupationResponse], error) {
	m := req.Msg
	v := h.reader.ReadOccupation(m.GetEpoch(), m.GetKnownBatch(), m.GetCursor(), m.GetTerrain())
	return connect.NewResponse(&planetv1.ReadOccupationResponse{
		Board: string(v.Board), Version: planetmessage.Version(v.Version), World: v.World, Frozen: v.Frozen, Batch: v.Batch, Revision: v.Revision,
		Opening: planetmessage.Version(v.Opening), Checkpoint: v.Checkpoint, Impacts: v.Impacts, Paid: v.Paid, Cursor: v.Cursor,
		PaidTiles: v.PaidTiles, PaidStrikes: v.PaidStrikes,
		Full: v.Full, Changed: v.Changed, Terrain: v.Terrain, TrapCost: uint32(v.TrapCost), Recovering: v.Recovering, Active: v.Active,
	}), nil
}

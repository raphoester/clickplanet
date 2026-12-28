package apply_occupation_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/planetmessage"
)

type Writer interface {
	ApplyOccupation(context.Context, clicks.OccupationBatch) (clicks.OccupationResult, error)
}

type ApplyOccupationHandler struct{ writer Writer }

func New(w Writer) ApplyOccupationHandler { return ApplyOccupationHandler{writer: w} }

func (h ApplyOccupationHandler) ApplyOccupation(ctx context.Context, req *connect.Request[planetv1.ApplyOccupationRequest]) (*connect.Response[planetv1.ApplyOccupationResponse], error) {
	m := req.Msg
	d := m.GetPatch()
	if d == nil || len(m.GetRules()) != len(d.GetCells()) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("each occupied tile needs a rule"))
	}
	p := clicks.OccupationBatch{
		ConsumePaidStrikes: m.GetConsumePaidStrikes(),
		Epoch:              m.GetEpoch(), Base: m.GetBase(), Batch: m.GetBatch(), Impacts: int(m.GetImpacts()), ConsumePaid: m.GetConsumePaid(),
		Checkpoint: m.GetCheckpoint(), OrderRevision: m.GetOrderRevision(), AllowFrozen: m.GetAllowFrozen(), Recovery: m.GetRecovery(), Persist: m.GetPersist(),
		Patch: clicks.OccupationChange{
			Kind: d.GetKind(), Appearance: string(d.GetAppearance()), Area: int(d.GetArea()), Anchors: int(d.GetAnchors()),
			AdvanceCost: int(d.GetAdvanceCost()), AdvancesLeft: int(d.GetAdvancesLeft()), AdvanceGeneration: int(m.GetAdvanceGeneration()),
			Paused: d.GetPaused(), Protected: m.GetProtected(), Freed: d.GetFreed(), RoutesChanged: d.GetRoutesChanged(),
			Cells: make([]clicks.OccupiedTile, len(d.GetCells())),
		},
	}
	for i, c := range d.GetCells() {
		rule := m.GetRules()[i]
		if rule.GetTileId() != c.GetTileId() {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("occupation rule for wrong tile"))
		}
		p.Patch.Cells[i] = clicks.OccupiedTile{
			ID: c.GetTileId(), Born: int(c.GetBorn()), HP: int(c.GetHp()), Appearance: string(c.GetAppearance()),
			MaxNeighbours: int(rule.GetMaxNeighbours()), Anchor: rule.GetAnchor(), Enclosable: rule.GetEnclosable(),
		}
	}
	for _, l := range d.GetLinks() {
		p.Patch.Links = append(p.Patch.Links, clicks.OccupationLink{From: l.GetFromTile(), To: l.GetToTile(), Remaining: int(l.GetRemaining())})
	}
	for _, a := range m.GetApproaches() {
		p.Approaches = append(p.Approaches, clicks.Approach{
			Tile: a.GetTileId(), Expected: a.GetExpected(), Reserve: int(a.GetReserve()), Cost: int(a.GetCost()),
			Intercepted: a.GetIntercepted(), Overlay: a.GetOverlay(),
		})
	}
	v, err := h.writer.ApplyOccupation(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("apply occupation: %w", err)
	}
	return connect.NewResponse(&planetv1.ApplyOccupationResponse{Accepted: v.Accepted, Revision: v.Revision, Opening: planetmessage.Version(v.Opening)}), nil
}

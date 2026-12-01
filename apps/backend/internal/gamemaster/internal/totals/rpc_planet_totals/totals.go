package rpc_planet_totals

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
)

type Planet interface {
	GetLedgerTotals(
		ctx context.Context,
		req *connect.Request[planetv1.GetLedgerTotalsRequest],
	) (*connect.Response[planetv1.GetLedgerTotalsResponse], error)
}

func New(planet Planet) Totals {
	return Totals{planet: planet}
}

// Totals asks planet what its ledger holds over a season's window.
type Totals struct {
	planet Planet
}

func (t Totals) Totals(ctx context.Context, window season.Window) (*planetv1.LedgerTotals, error) {
	res, err := t.planet.GetLedgerTotals(ctx, connect.NewRequest(&planetv1.GetLedgerTotalsRequest{
		Since: timestamppb.New(window.StartsAt), Until: timestamppb.New(window.EndsAt),
	}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask planet for season %d's totals: %w", window.Number, err)
	}
	return res.Msg.GetTotals(), nil
}

package rpc_planet_histories

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
)

type Planet interface {
	GetMapHistory(
		ctx context.Context,
		req *connect.Request[planetv1.GetMapHistoryRequest],
	) (*connect.Response[planetv1.GetMapHistoryResponse], error)
}

func New(planet Planet) Histories {
	return Histories{planet: planet}
}

type Histories struct {
	planet Planet
}

func (h Histories) History(ctx context.Context, frames replays.Frames) (*planetv1.MapHistory, error) {
	res, err := h.planet.GetMapHistory(ctx, connect.NewRequest(&planetv1.GetMapHistoryRequest{
		Since: timestamppb.New(frames.Since), Until: timestamppb.New(frames.Until), Step: durationpb.New(frames.Step),
	}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask planet for the map from %s to %s: %w", frames.Since, frames.Until, err)
	}
	return res.Msg.GetHistory(), nil
}

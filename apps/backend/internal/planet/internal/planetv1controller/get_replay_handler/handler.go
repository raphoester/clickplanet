package get_replay_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/replay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/planetmessage"
)

type UseCase interface {
	Execute(ctx context.Context, in replay_usecase.In, emit func(ledger.Scene) error) (replay_usecase.Out, error)
}

func New(useCase UseCase) GetReplayHandler {
	return GetReplayHandler{useCase: useCase}
}

type GetReplayHandler struct {
	useCase UseCase
}

func (h GetReplayHandler) GetReplay(
	ctx context.Context,
	req *connect.Request[planetv1.GetReplayRequest],
) (*connect.Response[planetv1.GetReplayResponse], error) {
	var events []*planetv1.ReplayedEvent
	answer, err := h.replay(ctx, req, func(event *planetv1.ReplayedEvent) error {
		events = append(events, event)
		return nil
	})
	if err != nil {
		return nil, err
	}
	answer.Events = events
	return connect.NewResponse(answer), nil
}

const batchSize = 4096

func (h GetReplayHandler) StreamReplay(
	ctx context.Context,
	req *connect.Request[planetv1.GetReplayRequest],
	stream *connect.ServerStream[planetv1.GetReplayResponse],
) error {
	events := make([]*planetv1.ReplayedEvent, 0, batchSize)
	answer, err := h.replay(ctx, req, func(event *planetv1.ReplayedEvent) error {
		events = append(events, event)
		if len(events) < batchSize {
			return nil
		}
		if err := stream.Send(&planetv1.GetReplayResponse{Events: events}); err != nil {
			return err
		}
		events = events[:0]
		return nil
	})
	if err != nil {
		return err
	}
	answer.Events = events
	return stream.Send(answer)
}

func (h GetReplayHandler) replay(
	ctx context.Context,
	req *connect.Request[planetv1.GetReplayRequest],
	emit func(*planetv1.ReplayedEvent) error) (*planetv1.GetReplayResponse, error,
) {
	var in replay_usecase.In
	if since := req.Msg.GetSince(); since != nil {
		in.Since = since.AsTime()
	}
	if until := req.Msg.GetUntil(); until != nil {
		in.Until = until.AsTime()
	}

	out, err := h.useCase.Execute(ctx, in, func(scene ledger.Scene) error {
		return emit(&planetv1.ReplayedEvent{At: timestamppb.New(scene.At), Event: eventOf(scene)})
	})
	if errors.Is(err, replay_usecase.ErrInvalidWindow) {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if errors.Is(err, replay_usecase.ErrBeforeReset) || errors.Is(err, replay_usecase.ErrBeforeSwitch) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	if err != nil {
		return nil, err
	}

	asides := make([]*planetv1.ReplayAside, len(out.Asides))
	for i, aside := range out.Asides {
		asides[i] = &planetv1.ReplayAside{OpenedAt: timestamppb.New(aside.OpenedAt)}
		if aside.Closed {
			asides[i].ClosedAt = timestamppb.New(aside.ClosedAt)
		}
	}

	opening := planetmessage.Map(out.Opening, false)
	opening.Board = string(out.Board.Name)
	return &planetv1.GetReplayResponse{
		Opening: opening,
		Since:   timestamppb.New(out.Since),
		Until:   timestamppb.New(out.Until),
		Asides:  asides,
		Eras:    planetmessage.Eras(out.Eras),
	}, nil
}

func eventOf(scene ledger.Scene) *planetv1.PlanetEvent {
	switch {
	case scene.Blast != nil:
		return planetmessage.BombDropped(scene.Blast, clicks.MapVersion{})
	case scene.Spread != nil:
		return planetmessage.TilesSpread(scene.Spread.Country, scene.Spread.Tile, scene.Spread.Tiles)
	case scene.Enclosure != nil:
		return planetmessage.TilesEnclosed(enclosureOf(scene.Enclosure), clicks.MapVersion{}, false)
	default:
		return planetmessage.TileUpdate(scene.Change.TileUpdate, clicks.MapVersion{})
	}
}

func enclosureOf(scene *ledger.Enclosure) *clicks.Enclosure {
	enclosure := &clicks.Enclosure{Country: scene.Country, ClosingTile: scene.Tile}
	for _, impact := range scene.Impacts {
		switch impact.Outcome {
		case clicks.Taken:
			enclosure.Filled = append(enclosure.Filled, impact.Tile)
		case clicks.Shielded:
			enclosure.Filled = append(enclosure.Filled, impact.Tile)
			enclosure.Struck = append(enclosure.Struck, clicks.TileShields{Tile: impact.Tile, Shields: impact.Shields})
		case clicks.Unchanged:
		}
	}

	return enclosure
}

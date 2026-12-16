package make_cast_handler

import (
	"context"
	"errors"
	"slices"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	clipsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clips/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/casts"
)

type UseCase interface {
	Execute(ctx context.Context, since, until time.Time, send func([]casts.NumberedTake) error) (casts.Cast, []casts.Number, error)
}

func New(useCase UseCase) MakeCastHandler {
	return MakeCastHandler{useCase: useCase}
}

type MakeCastHandler struct {
	useCase UseCase
}

func (h MakeCastHandler) MakeCast(
	ctx context.Context,
	req *connect.Request[clipsv1.MakeCastRequest],
) (*connect.Response[clipsv1.MakeCastResponse], error) {
	var takes []*clipsv1.CastTake
	ranked, err := h.makeCast(ctx, req, func(batch []*clipsv1.CastTake) error {
		takes = append(takes, batch...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, take := range takes {
		take.Fighter = ranked.FighterNumbers[take.GetFighter()-1]
	}
	ranked.Cast.Takes = takes
	return connect.NewResponse(&clipsv1.MakeCastResponse{Cast: ranked.Cast}), nil
}

func (h MakeCastHandler) StreamCast(
	ctx context.Context,
	req *connect.Request[clipsv1.MakeCastRequest],
	stream *connect.ServerStream[clipsv1.StreamCastResponse],
) error {
	ranked, err := h.makeCast(ctx, req, func(batch []*clipsv1.CastTake) error {
		return stream.Send(&clipsv1.StreamCastResponse{Takes: batch})
	})
	if err != nil {
		return err
	}
	return stream.Send(ranked)
}

func (h MakeCastHandler) makeCast(
	ctx context.Context,
	req *connect.Request[clipsv1.MakeCastRequest],
	send func([]*clipsv1.CastTake) error) (*clipsv1.StreamCastResponse, error,
) {
	var since, until time.Time
	if at := req.Msg.GetSince(); at != nil {
		since = at.AsTime()
	}
	if at := req.Msg.GetUntil(); at != nil {
		until = at.AsTime()
	}

	cast, numbers, err := h.useCase.Execute(ctx, since, until, func(takes []casts.NumberedTake) error {
		for batch := range slices.Chunk(takes, 4096) {
			if err := send(takesOf(batch)); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, casts.ErrInvalidWindow) {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	ranked := &clipsv1.StreamCastResponse{Cast: castOf(cast), FighterNumbers: make([]uint32, len(numbers))}
	for i, number := range numbers {
		ranked.FighterNumbers[i] = uint32(number)
	}
	return ranked, nil
}

// The names and the numbers, never an account.
func castOf(cast casts.Cast) *clipsv1.Cast {
	kept := cast.TakeSnapshot()
	wire := &clipsv1.Cast{
		Id: kept.ID.String(), Since: timestamppb.New(kept.Window.Since), Until: timestamppb.New(kept.Window.Until),
		Fighters: make([]*clipsv1.Fighter, 0, len(kept.Fighters)),
	}
	for _, fighter := range kept.Fighters {
		wire.Fighters = append(wire.Fighters, &clipsv1.Fighter{Number: uint32(fighter.Number), Name: fighter.Name})
	}
	return wire
}

func takesOf(takes []casts.NumberedTake) []*clipsv1.CastTake {
	wire := make([]*clipsv1.CastTake, 0, len(takes))
	for _, take := range takes {
		wire = append(wire, &clipsv1.CastTake{
			At: timestamppb.New(take.At), TileId: take.Tile, CountryId: take.Country, PreviousCountryId: take.Previous,
			Fighter: uint32(take.Fighter),
		})
	}
	return wire
}

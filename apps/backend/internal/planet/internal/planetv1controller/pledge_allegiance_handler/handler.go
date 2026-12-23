package pledge_allegiance_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/allegiancemessage"
)

type Book interface {
	Pledge(ctx context.Context, payer clicks.Payer, flag string) error
	PledgeSupport(ctx context.Context, payer clicks.Payer, opening clicks.MapVersion, join bool) error
}

func New(book Book) PledgeAllegianceHandler {
	return PledgeAllegianceHandler{book: book}
}

type PledgeAllegianceHandler struct {
	book Book
}

func (h PledgeAllegianceHandler) PledgeAllegiance(
	ctx context.Context,
	req *connect.Request[planetv1.PledgeAllegianceRequest],
) (*connect.Response[planetv1.PledgeAllegianceResponse], error) {
	var err error
	if side := req.Msg.GetOccupation(); side != nil {
		v := side.GetOpening()
		if req.Msg.GetCountryId() != "" || v.GetEpoch() == 0 || side.GetChangeableAtUnixMs() != 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, clicks.ErrOccupationTarget)
		}
		err = h.book.PledgeSupport(ctx, clicks.PayerOf(ctx), clicks.MapVersion{Epoch: v.GetEpoch(), Seq: v.GetSeq()}, side.GetSupporting())
	} else {
		err = h.book.Pledge(ctx, clicks.PayerOf(ctx), req.Msg.GetCountryId())
	}
	if refused, ok := allegiancemessage.Refusal(err); ok {
		return nil, refused
	}

	switch {
	case err == nil:
		return connect.NewResponse(&planetv1.PledgeAllegianceResponse{}), nil
	case errors.Is(err, allegiances.ErrNoAccount):
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	case errors.Is(err, clicks.ErrUnknownCountry):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, allegiances.ErrDown):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, clicks.ErrOccupationTarget):
		return nil, connect.NewError(connect.CodeAborted, clicks.ErrOccupationTarget)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}

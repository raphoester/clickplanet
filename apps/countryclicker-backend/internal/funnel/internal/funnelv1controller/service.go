package funnelv1controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	funnelv1 "github.com/raphoester/countryclicker-backend/generated/proto/funnel/v1"
	"github.com/raphoester/countryclicker-backend/generated/proto/funnel/v1/funnelv1connect"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/visit"
)

// ErrUnknownCaller is the callers' answer to a call whose token names no guest.
var ErrUnknownCaller = errors.New("the call's token names no guest")

type Callers interface {
	GuestOf(ctx context.Context, header http.Header) (uuid.UUID, error)
}

type Service struct {
	Callers Callers
	Store   visit.Store
	Now     func() time.Time
}

var _ funnelv1connect.FunnelServiceHandler = Service{}

func (s Service) Arrive(
	ctx context.Context,
	req *connect.Request[funnelv1.ArriveRequest],
) (*connect.Response[funnelv1.ArriveResponse], error) {
	guest, err := s.guest(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	from := req.Msg.GetArrival()
	arrival, err := visit.NewArrival(guest, s.Now(), from.GetHost(), from.GetSource(), from.GetReferrer())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := s.Store.Arrive(ctx, arrival); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers Internal.
	}
	return connect.NewResponse(&funnelv1.ArriveResponse{}), nil
}

func (s Service) Beat(
	ctx context.Context,
	req *connect.Request[funnelv1.BeatRequest],
) (*connect.Response[funnelv1.BeatResponse], error) {
	guest, err := s.guest(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	if err := s.Store.Beat(ctx, guest, s.Now()); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers Internal.
	}
	return connect.NewResponse(&funnelv1.BeatResponse{}), nil
}

func (s Service) guest(ctx context.Context, header http.Header) (uuid.UUID, error) {
	guest, err := s.Callers.GuestOf(ctx, header)
	if errors.Is(err, ErrUnknownCaller) {
		return uuid.UUID{}, connect.NewError(connect.CodeUnauthenticated, err)
	}
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("failed to read the caller: %w", err)
	}
	return guest, nil
}

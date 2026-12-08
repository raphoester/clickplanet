package guestsv1controller

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"

	guestsv1 "github.com/raphoester/countryclicker-backend/generated/proto/guests/v1"
	"github.com/raphoester/countryclicker-backend/generated/proto/guests/v1/guestsv1connect"
	"github.com/raphoester/countryclicker-backend/internal/guests/internal/guest"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
)

type Service struct {
	Store     guest.Store
	Directory *guest.Directory
	Now       func() time.Time
}

var _ guestsv1connect.GuestServiceHandler = Service{}

func (s Service) CreateGuest(
	ctx context.Context,
	_ *connect.Request[guestsv1.CreateGuestRequest],
) (*connect.Response[guestsv1.CreateGuestResponse], error) {
	arrival, err := guest.NewArrival(s.Now())
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers Internal.
	}
	if err := s.Store.Save(ctx, arrival.Guest, arrival.Token); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers Internal.
	}
	s.Directory.Remember(arrival.Token, arrival.Guest)
	return connect.NewResponse(&guestsv1.CreateGuestResponse{
		Token: string(arrival.Token),
		Guest: toProto(arrival.Guest),
	}), nil
}

func (s Service) GetGuest(
	ctx context.Context,
	req *connect.Request[guestsv1.GetGuestRequest],
) (*connect.Response[guestsv1.GetGuestResponse], error) {
	g, err := s.Directory.ByToken(ctx, guest.Token(req.Header().Get(cpconnect.SessionHeader)))
	if errors.Is(err, guest.ErrUnknown) {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the caller: %w", err)
	}
	return connect.NewResponse(&guestsv1.GetGuestResponse{Guest: toProto(g)}), nil
}

func toProto(g guest.Guest) *guestsv1.Guest {
	return &guestsv1.Guest{Id: g.ID.String(), Name: string(g.Name)}
}

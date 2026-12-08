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

// Renames hears each guest's new name: the rooms still counting down show it at once. It must not block.
type Renames interface {
	Renamed(id guest.ID, name guest.Name)
}

type Service struct {
	Store     guest.Store
	Directory *guest.Directory
	Renames   Renames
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

func (s Service) SetName(
	ctx context.Context,
	req *connect.Request[guestsv1.SetNameRequest],
) (*connect.Response[guestsv1.SetNameResponse], error) {
	token := guest.Token(req.Header().Get(cpconnect.SessionHeader))
	g, err := s.Directory.ByToken(ctx, token)
	if errors.Is(err, guest.ErrUnknown) {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the caller: %w", err)
	}
	name, err := guest.NameOf(req.Msg.GetName())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := s.Store.Rename(ctx, g.ID, name); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers Internal.
	}
	renamed := g.Renamed(name)
	s.Directory.Remember(token, renamed)
	s.Renames.Renamed(g.ID, name)
	return connect.NewResponse(&guestsv1.SetNameResponse{Guest: toProto(renamed)}), nil
}

func toProto(g guest.Guest) *guestsv1.Guest {
	return &guestsv1.Guest{Id: g.ID.String(), Name: string(g.Name)}
}

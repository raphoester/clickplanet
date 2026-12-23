package rpc_planet_flags

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type Planet interface {
	GetAllegianceOf(
		ctx context.Context,
		req *connect.Request[planetv1.GetAllegianceOfRequest],
	) (*connect.Response[planetv1.GetAllegianceOfResponse], error)
}

const askTimeout = time.Second

func New(planet Planet) Flags {
	return Flags{planet: planet}
}

type Flags struct {
	planet Planet
}

var _ messages.Flags = Flags{}

func (f Flags) Flag(ctx context.Context, account messages.AccountID) (messages.Pledge, error) {
	return f.read(ctx, account, false)
}

func (f Flags) TemporaryFlag(ctx context.Context, account messages.AccountID) (string, error) {
	pledge, err := f.read(ctx, account, true)
	return pledge.Flag, err
}

func (f Flags) read(ctx context.Context, account messages.AccountID, temporaryOnly bool) (messages.Pledge, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	res, err := f.planet.GetAllegianceOf(ctx, connect.NewRequest(&planetv1.GetAllegianceOfRequest{
		AccountId: account.String(), TemporaryOnly: temporaryOnly,
	}))
	if err != nil {
		return messages.Pledge{}, fmt.Errorf("failed to ask planet the flag %s plays for: %w", account, err)
	}
	allegiance := res.Msg.GetAllegiance()
	return messages.Pledge{Flag: allegiance.GetCountryId(), Closed: allegiance.GetClosed()}, nil
}

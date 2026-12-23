package rpc_planet_allegiance

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

type Planet interface {
	GetAllegianceOf(
		ctx context.Context, req *connect.Request[planetv1.GetAllegianceOfRequest],
	) (*connect.Response[planetv1.GetAllegianceOfResponse], error)
}

func New(planet Planet) Allegiances {
	return Allegiances{planet: planet}
}

type Allegiances struct {
	planet Planet
}

func (a Allegiances) CountryOf(ctx context.Context, account clash.AccountID) (clash.Country, error) {
	res, err := a.planet.GetAllegianceOf(ctx, connect.NewRequest(&planetv1.GetAllegianceOfRequest{
		AccountId: account.String(),
	}))
	if err != nil {
		return "", fmt.Errorf("failed to ask planet for account %s's flag: %w", account, err)
	}
	allegiance := res.Msg.GetAllegiance()
	if allegiance.GetClosed() || allegiance.GetPolicy().GetNoStakes() {
		return "", nil
	}
	return clash.Country(allegiance.GetCountryId()), nil
}

package rpc_planet_allegiance

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type Planet interface {
	GetAllegianceOf(
		ctx context.Context, req *connect.Request[planetv1.GetAllegianceOfRequest],
	) (*connect.Response[planetv1.GetAllegianceOfResponse], error)
}

func New(planet Planet) Allegiances {
	return Allegiances{planet: planet}
}

// Allegiances reads the flag a player plays for: none for a player who never pledged, or whose flag closed.
type Allegiances struct {
	planet Planet
}

func (a Allegiances) CountryOf(ctx context.Context, account lobby.AccountID) (lobby.Country, error) {
	res, err := a.planet.GetAllegianceOf(ctx, connect.NewRequest(&planetv1.GetAllegianceOfRequest{
		AccountId: account.String(),
	}))
	if err != nil {
		return "", fmt.Errorf("failed to ask planet for account %s's flag: %w", account, err)
	}
	allegiance := res.Msg.GetAllegiance()
	if allegiance.GetClosed() {
		return "", nil
	}
	return lobby.Country(allegiance.GetCountryId()), nil
}

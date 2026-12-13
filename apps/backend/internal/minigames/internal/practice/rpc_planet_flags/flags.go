package rpc_planet_flags

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/practice"
)

type Planet interface {
	GetFlagPlayable(
		ctx context.Context,
		req *connect.Request[planetv1.GetFlagPlayableRequest],
	) (*connect.Response[planetv1.GetFlagPlayableResponse], error)
}

const askTimeout = time.Second

func New(planet Planet) Flags {
	return Flags{planet: planet}
}

type Flags struct {
	planet Planet
}

var _ practice.Flags = Flags{}

func (f Flags) Playable(ctx context.Context, country minigame.Country) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	res, err := f.planet.GetFlagPlayable(ctx, connect.NewRequest(&planetv1.GetFlagPlayableRequest{CountryId: string(country)}))
	if err != nil {
		return false, fmt.Errorf("failed to ask planet whether %s is playable: %w", country, err)
	}
	return res.Msg.GetPlayable(), nil
}

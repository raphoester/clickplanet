package rpc_planet_world_test

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/rpc_planet_world"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
)

type stubPlanet struct {
	board       string
	territories []*planetv1.Territory
	sizes       []*planetv1.CountrySize
	err         error
}

func (p stubPlanet) GetTerritories(
	context.Context, *connect.Request[planetv1.GetTerritoriesRequest],
) (*connect.Response[planetv1.GetTerritoriesResponse], error) {
	if p.err != nil {
		return nil, p.err
	}
	return connect.NewResponse(&planetv1.GetTerritoriesResponse{Territories: p.territories, Board: p.board}), nil
}

func (p stubPlanet) GetCountrySizes(
	context.Context, *connect.Request[planetv1.GetCountrySizesRequest],
) (*connect.Response[planetv1.GetCountrySizesResponse], error) {
	return connect.NewResponse(&planetv1.GetCountrySizesResponse{CountrySizes: p.sizes}), nil
}

func TestTheWorldIsWhatEachFlagHoldsAndWhereAndHowBigEachCountryIs(t *testing.T) {
	world, err := rpc_planet_world.New(stubPlanet{
		territories: []*planetv1.Territory{{CountryId: "dz", Tiles: 9, Grounds: []*planetv1.Ground{{CountryId: "ma", Tiles: 9}}, Shields: 4}},
		sizes:       []*planetv1.CountrySize{{CountryId: "br", Tiles: 900}},
	}).World(t.Context())

	require.NoError(t, err)
	assert.Equal(t, flagmissions.World{
		Territories:  []flagmissions.Territory{{Flag: "dz", Tiles: 9, Grounds: []flagmissions.Holding{{Country: "ma", Tiles: 9}}, Shields: 4}},
		CountrySizes: []flagmissions.Holding{{Country: "br", Tiles: 900}},
	}, world)
}

func TestTheWorldIsScaledToTheBoardPlanetCountsOn(t *testing.T) {
	world, err := rpc_planet_world.New(stubPlanet{board: cpboards.Fixture}).World(t.Context())

	require.NoError(t, err)
	assert.InDelta(t, 9.697, world.Scale.Length(), 0.001)

	world, err = rpc_planet_world.New(stubPlanet{board: "earth-1"}).World(t.Context())
	require.NoError(t, err)
	assert.InDelta(t, 1.0, world.Scale.Length(), 0, "earth-1's floors, exactly")
}

func TestAPlanetThatFailsIsAnError(t *testing.T) {
	_, err := rpc_planet_world.New(stubPlanet{err: errors.New("down")}).World(t.Context())

	assert.Error(t, err)
}

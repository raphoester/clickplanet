package rpc_planet_territories_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books/rpc_planet_territories"
)

type stubPlanet struct {
	planetv1connect.UnimplementedInternalServiceHandler

	answer *planetv1.GetTerritoriesResponse
	check  func(*planetv1.GetTerritoriesRequest)
}

func (s stubPlanet) GetTerritories(
	_ context.Context,
	req *connect.Request[planetv1.GetTerritoriesRequest],
) (*connect.Response[planetv1.GetTerritoriesResponse], error) {
	if s.check != nil {
		s.check(req.Msg)
	}
	return connect.NewResponse(s.answer), nil
}

func territories(t *testing.T, planet stubPlanet) *rpc_planet_territories.Territories {
	t.Helper()

	mux := http.NewServeMux()
	mux.Handle(planetv1connect.NewInternalServiceHandler(planet))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return rpc_planet_territories.New(planetv1connect.NewInternalServiceClient(server.Client(), server.URL))
}

func TestTheSnapshotIsWhatThePlanetModuleSaysEachCountryHolds(t *testing.T) {
	planet := stubPlanet{answer: &planetv1.GetTerritoriesResponse{
		Tiles:       100,
		Territories: []*planetv1.Territory{{CountryId: "bg", Tiles: 7}, {CountryId: "fr", Tiles: 3}},
	}}

	planet.check = func(req *planetv1.GetTerritoriesRequest) { assert.Nil(t, req.GetTransfersSince()) }
	snapshot, err := territories(t, planet).Snapshot(t.Context(), time.Time{})

	require.NoError(t, err)
	assert.Equal(t, books.Snapshot{Tiles: 100, Held: map[books.Country]uint32{"bg": 7, "fr": 3}, Out: map[books.Country]time.Time{}}, snapshot)
}

func TestTheSnapshotAsksForAndKeepsSignedTransfersSinceTheRoundOpened(t *testing.T) {
	start := time.Date(2026, 12, 14, 21, 0, 0, 0, time.UTC)
	planet := stubPlanet{answer: &planetv1.GetTerritoriesResponse{
		Tiles: 100_000, Territories: []*planetv1.Territory{{CountryId: "se", Tiles: 50_000}},
		NetTransfers: map[string]int64{"pl": -50_000, "se": 50_000},
	}}
	planet.check = func(req *planetv1.GetTerritoriesRequest) { assert.Equal(t, start, req.GetTransfersSince().AsTime()) }

	snapshot, err := territories(t, planet).Snapshot(t.Context(), start)

	require.NoError(t, err)
	assert.Equal(t, map[books.Country]int64{"pl": -50_000, "se": 50_000}, snapshot.NetTransfers)
	assert.Equal(t, map[books.Country]uint32{"se": 50_000}, snapshot.Held)
}

func TestATransferOfNoCountryIsAnError(t *testing.T) {
	planet := stubPlanet{answer: &planetv1.GetTerritoriesResponse{NetTransfers: map[string]int64{"": -1}}}

	_, err := territories(t, planet).Snapshot(t.Context(), time.Now())

	assert.ErrorIs(t, err, rpc_planet_territories.ErrNoCountry)
}

func TestTheSnapshotSaysWhenEachFlagWasKnockedOut(t *testing.T) {
	at := time.Date(2026, 11, 21, 21, 40, 0, 0, time.UTC)
	planet := stubPlanet{answer: &planetv1.GetTerritoriesResponse{
		Tiles:       100,
		Territories: []*planetv1.Territory{{CountryId: "kp", Tiles: 14}},
		KnockedOut: []*planetv1.KnockedOutFlag{
			{CountryId: "ie", KnockedOutAt: timestamppb.New(at)},
			{CountryId: "pl", KnockedOutAt: timestamppb.New(at.Add(-time.Minute))},
		},
	}}

	snapshot, err := territories(t, planet).Snapshot(t.Context(), time.Time{})

	require.NoError(t, err)
	assert.Equal(t, map[books.Country]time.Time{"ie": at, "pl": at.Add(-time.Minute)}, snapshot.Out)
}

func TestAKnockOutOfNoCountryIsAnError(t *testing.T) {
	planet := stubPlanet{answer: &planetv1.GetTerritoriesResponse{
		Tiles: 100, KnockedOut: []*planetv1.KnockedOutFlag{{KnockedOutAt: timestamppb.Now()}},
	}}

	_, err := territories(t, planet).Snapshot(t.Context(), time.Time{})

	assert.ErrorIs(t, err, rpc_planet_territories.ErrNoCountry)
}

func TestTilesHeldByNoCountryAreAnError(t *testing.T) {
	planet := stubPlanet{answer: &planetv1.GetTerritoriesResponse{
		Tiles: 100, Territories: []*planetv1.Territory{{Tiles: 7}},
	}}

	_, err := territories(t, planet).Snapshot(t.Context(), time.Time{})

	assert.ErrorIs(t, err, rpc_planet_territories.ErrNoCountry)
}

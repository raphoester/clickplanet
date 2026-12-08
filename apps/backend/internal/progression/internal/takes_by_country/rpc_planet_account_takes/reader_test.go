package rpc_planet_account_takes_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/rpc_planet_account_takes"
)

const (
	ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	bob = "5a0c2f1e-7d3b-4c8a-9e6f-1b2d3c4e5f60"
)

type fakePlanet struct {
	answer *planetv1.GetAccountTakesResponse
	asked  []*planetv1.GetAccountTakesRequest
}

func (f *fakePlanet) GetAccountTakes(
	_ context.Context,
	req *connect.Request[planetv1.GetAccountTakesRequest],
) (*connect.Response[planetv1.GetAccountTakesResponse], error) {
	f.asked = append(f.asked, req.Msg)
	return connect.NewResponse(f.answer), nil
}

func account(t *testing.T, id string) accounts.AccountID {
	t.Helper()

	parsed, err := accounts.AccountIDOf(id)
	require.NoError(t, err)
	return parsed
}

func TestEachAccountIsAskedBeforeItsBoundAndItsTakesAreTheOnesPlanetAnswers(t *testing.T) {
	planet := &fakePlanet{answer: &planetv1.GetAccountTakesResponse{End: 90, Accounts: []*planetv1.AccountTakes{{
		AccountId: ada,
		Taken: []*planetv1.FlagTakes{{Country: "fr", From: []*planetv1.PreviousTiles{
			{Previous: "de", Tiles: 4}, {Previous: "", Tiles: 1},
		}}},
		Forgotten: []*planetv1.TakesForgotten{{AccountId: ada, Position: 12, Taken: &planetv1.FlagTakes{
			Country: "fr", From: []*planetv1.PreviousTiles{{Previous: "de", Tiles: 2}},
		}}},
	}}}}

	ledger, err := rpc_planet_account_takes.New(planet).Ledger(t.Context(), map[accounts.AccountID]takes_by_country.Bound{
		account(t, ada): {Before: 40}, account(t, bob): {End: true},
	})

	require.NoError(t, err)
	assert.True(t, proto.Equal(&planetv1.GetAccountTakesRequest{Accounts: []*planetv1.AccountBound{
		{AccountId: ada, Before: proto.Uint64(40)}, {AccountId: bob},
	}}, planet.asked[0]), "%v", planet.asked[0])
	assert.Equal(t, takes_by_country.Ledger{End: 90, Accounts: map[accounts.AccountID]takes_by_country.LedgerTakes{account(t, ada): {
		Takes:     []takes_by_country.Takes{{Flag: "fr", From: map[takes_by_country.Country]uint32{"de": 4, takes_by_country.Nobody: 1}}},
		Forgotten: []takes_by_country.Forgotten{{Position: 12, Takes: takes_by_country.Takes{Flag: "fr", From: map[takes_by_country.Country]uint32{"de": 2}}}},
	}}}, ledger)
}

func TestAnAnswerThatIsNotAnAccountOrNamesNoFlagIsAnError(t *testing.T) {
	for _, answered := range []*planetv1.AccountTakes{
		{AccountId: "nope"},
		{AccountId: ada, Taken: []*planetv1.FlagTakes{{From: []*planetv1.PreviousTiles{{Previous: "de", Tiles: 1}}}}},
		{AccountId: ada, Forgotten: []*planetv1.TakesForgotten{{AccountId: ada, Position: 1, Taken: &planetv1.FlagTakes{}}}},
	} {
		planet := &fakePlanet{answer: &planetv1.GetAccountTakesResponse{Accounts: []*planetv1.AccountTakes{answered}}}

		_, err := rpc_planet_account_takes.New(planet).Ledger(t.Context(), map[accounts.AccountID]takes_by_country.Bound{account(t, ada): {End: true}})

		require.Error(t, err, "%v", answered)
	}
}

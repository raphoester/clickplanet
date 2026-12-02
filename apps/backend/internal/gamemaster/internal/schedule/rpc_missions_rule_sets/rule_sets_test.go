package rpc_missions_rule_sets_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1/missionsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_missions_rule_sets"
)

type stubMissions struct {
	missionsv1connect.UnimplementedInternalServiceHandler

	names []string
	err   error
}

func (s stubMissions) GetRuleSetNames(
	context.Context, *connect.Request[missionsv1.GetRuleSetNamesRequest],
) (*connect.Response[missionsv1.GetRuleSetNamesResponse], error) {
	if s.err != nil {
		return nil, s.err
	}
	return connect.NewResponse(&missionsv1.GetRuleSetNamesResponse{Names: s.names}), nil
}

func ruleSets(t *testing.T, missions stubMissions) *rpc_missions_rule_sets.RuleSets {
	t.Helper()

	mux := http.NewServeMux()
	mux.Handle(missionsv1connect.NewInternalServiceHandler(missions))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return rpc_missions_rule_sets.New(missionsv1connect.NewInternalServiceClient(server.Client(), server.URL))
}

func TestASetTheOffersKeepIsKept(t *testing.T) {
	require.NoError(t, ruleSets(t, stubMissions{names: []string{"default", "rush"}}).Keeps(t.Context(), "rush"))
}

func TestASetTheOffersDoNotKeepIsUnknownToThem(t *testing.T) {
	err := ruleSets(t, stubMissions{names: []string{"default"}}).Keeps(t.Context(), "rush")

	require.ErrorIs(t, err, schedule.ErrUnknownSet)
	assert.Equal(t, `the missions module keeps no rule set of this name: "rush"`, err.Error())
}

func TestOffersThatFailToAnswerAreAnError(t *testing.T) {
	err := ruleSets(t, stubMissions{err: connect.NewError(connect.CodeInternal, errors.New("boom"))}).
		Keeps(t.Context(), "rush")

	require.ErrorContains(t, err, "failed to ask the missions module")
}

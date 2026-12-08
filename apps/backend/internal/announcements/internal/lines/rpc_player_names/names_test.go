package rpc_player_names_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1/playerv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/rpc_player_names"
)

type stubPlayer struct {
	playerv1connect.UnimplementedInternalServiceHandler

	names map[string]string
	err   error
}

func (s stubPlayer) IntroducePlayer(
	_ context.Context,
	req *connect.Request[playerv1.IntroducePlayerRequest],
) (*connect.Response[playerv1.IntroducePlayerResponse], error) {
	if s.err != nil {
		return nil, s.err
	}
	return connect.NewResponse(&playerv1.IntroducePlayerResponse{Player: &playerv1.Player{
		AccountId: req.Msg.GetAccountId(), Name: s.names[req.Msg.GetAccountId()],
	}}), nil
}

var ada = lines.AccountID{15: 1}

func names(t *testing.T, player stubPlayer) *rpc_player_names.Names {
	t.Helper()

	mux := http.NewServeMux()
	mux.Handle(playerv1connect.NewInternalServiceHandler(player))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return rpc_player_names.New(playerv1connect.NewInternalServiceClient(server.Client(), server.URL))
}

func TestItAnswersTheNameTheAccountShows(t *testing.T) {
	name, err := names(t, stubPlayer{names: map[string]string{ada.String(): "guest_a1b2c3"}}).Name(t.Context(), ada)

	require.NoError(t, err)
	assert.Equal(t, "guest_a1b2c3", name)
}

func TestAPlayerModuleThatFailsIsAnError(t *testing.T) {
	_, err := names(t, stubPlayer{err: connect.NewError(connect.CodeUnavailable, errors.New("down"))}).Name(t.Context(), ada)

	require.Error(t, err)
}

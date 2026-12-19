package clashesv1controller_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller"
)

type pauseGateService struct {
	clashesv1connect.UnimplementedClashServiceHandler
}

func (pauseGateService) CreateClash(context.Context, *connect.Request[clashesv1.CreateClashRequest]) (*connect.Response[clashesv1.CreateClashResponse], error) {
	return connect.NewResponse(&clashesv1.CreateClashResponse{}), nil
}

func (pauseGateService) GetClashRules(context.Context, *connect.Request[clashesv1.GetClashRulesRequest]) (*connect.Response[clashesv1.GetClashRulesResponse], error) {
	return connect.NewResponse(&clashesv1.GetClashRulesResponse{}), nil
}

func TestPauseGateBlocksPlayAndLeavesRulesReadable(t *testing.T) {
	for _, state := range []struct {
		name   string
		paused bool
		err    error
		code   connect.Code
	}{
		{name: "play is open"},
		{name: "during a Battle or map freeze", paused: true, code: connect.CodeFailedPrecondition},
		{name: "when the pause cannot be checked", err: errors.New("planet unavailable"), code: connect.CodeUnavailable},
	} {
		t.Run(state.name, func(t *testing.T) {
			gate := clashesv1controller.NewPauseGate(func(context.Context) (bool, error) {
				return state.paused, state.err
			})
			_, handler := clashesv1connect.NewClashServiceHandler(pauseGateService{}, connect.WithInterceptors(gate))
			server := httptest.NewServer(handler)
			t.Cleanup(server.Close)
			client := clashesv1connect.NewClashServiceClient(server.Client(), server.URL)

			_, err := client.CreateClash(t.Context(), connect.NewRequest(&clashesv1.CreateClashRequest{}))
			if state.code == 0 {
				require.NoError(t, err)
			} else {
				require.Equal(t, state.code, connect.CodeOf(err))
			}
			_, err = client.GetClashRules(t.Context(), connect.NewRequest(&clashesv1.GetClashRulesRequest{}))
			require.NoError(t, err)
		})
	}
}

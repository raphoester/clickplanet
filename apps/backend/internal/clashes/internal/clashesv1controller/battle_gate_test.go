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

type battleGateService struct {
	clashesv1connect.UnimplementedClashServiceHandler
}

func (battleGateService) CreateClash(context.Context, *connect.Request[clashesv1.CreateClashRequest]) (*connect.Response[clashesv1.CreateClashResponse], error) {
	return connect.NewResponse(&clashesv1.CreateClashResponse{}), nil
}

func (battleGateService) GetClashRules(context.Context, *connect.Request[clashesv1.GetClashRulesRequest]) (*connect.Response[clashesv1.GetClashRulesResponse], error) {
	return connect.NewResponse(&clashesv1.GetClashRulesResponse{}), nil
}

func TestBattleGatePausesPlayAndLeavesRulesReadable(t *testing.T) {
	for _, state := range []struct {
		name   string
		active bool
		err    error
		code   connect.Code
	}{
		{name: "before or after the Battle"},
		{name: "during the Battle", active: true, code: connect.CodeFailedPrecondition},
		{name: "when the schedule cannot be read", err: errors.New("schedule unavailable"), code: connect.CodeUnavailable},
	} {
		t.Run(state.name, func(t *testing.T) {
			gate := clashesv1controller.NewBattleGate(func(context.Context) (bool, error) {
				return state.active, state.err
			})
			_, handler := clashesv1connect.NewClashServiceHandler(battleGateService{}, connect.WithInterceptors(gate))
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

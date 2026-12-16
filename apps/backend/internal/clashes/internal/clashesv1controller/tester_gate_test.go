package clashesv1controller_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var (
	tester = clash.AccountID{15: 1}
	player = clash.AccountID{15: 2}
)

type testers struct{}

func (testers) Rules(context.Context) (clash.Rules, error) {
	return clash.RulesOf(clash.RulesSnapshot{ //nolint:wrapcheck // a test's rules.
		RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 4, MostCountries: 4,
		StartDelay: 5 * time.Second, Games: []clash.Game{clash.GamePlane}, Testers: []clash.AccountID{tester},
	})
}

type service struct {
	clashesv1connect.UnimplementedClashServiceHandler
}

func (service) GetClashRules(
	context.Context, *connect.Request[clashesv1.GetClashRulesRequest],
) (*connect.Response[clashesv1.GetClashRulesResponse], error) {
	return connect.NewResponse(&clashesv1.GetClashRulesResponse{Rules: &clashesv1.Rules{MostBet: 1000}}), nil
}

func (service) ListenForEvents(
	_ context.Context, _ *connect.Request[clashesv1.ListenForEventsRequest], stream *connect.ServerStream[clashesv1.ClashEvent],
) error {
	return stream.Send(&clashesv1.ClashEvent{}) //nolint:wrapcheck // a test's stream.
}

type caller struct{}

func (caller) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		return next(cpctx.AddAccountToContext(ctx, req.Header().Get("Account")), req)
	}
}

func (caller) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (caller) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		return next(cpctx.AddAccountToContext(ctx, conn.RequestHeader().Get("Account")), conn)
	}
}

func clientOf(t *testing.T, mux *http.ServeMux) clashesv1connect.ClashServiceClient {
	t.Helper()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return clashesv1connect.NewClashServiceClient(server.Client(), server.URL)
}

func atTest(t *testing.T) clashesv1connect.ClashServiceClient {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(clashesv1connect.NewClashServiceHandler(service{},
		connect.WithInterceptors(caller{}, clashesv1controller.NewTesterGate(testers{}))))
	return clientOf(t, mux)
}

func rulesAs(ctx context.Context, client clashesv1connect.ClashServiceClient, account string) error {
	req := connect.NewRequest(&clashesv1.GetClashRulesRequest{})
	req.Header().Set("Account", account)
	_, err := client.GetClashRules(ctx, req)
	return err //nolint:wrapcheck // a test reads the code.
}

func listenAs(ctx context.Context, client clashesv1connect.ClashServiceClient, account string) error {
	req := connect.NewRequest(&clashesv1.ListenForEventsRequest{})
	req.Header().Set("Account", account)
	stream, err := client.ListenForEvents(ctx, req)
	if err != nil {
		return err //nolint:wrapcheck // a test reads the code.
	}
	defer func() { _ = stream.Close() }()
	stream.Receive()
	return stream.Err() //nolint:wrapcheck // a test reads the code.
}

func TestAtTestANonTesterHearsWhatTheSwitchOffAnswers(t *testing.T) {
	off := clientOf(t, http.NewServeMux())
	offErr := rulesAs(t.Context(), off, player.String())
	require.Error(t, offErr)

	client := atTest(t)
	for _, account := range []string{player.String(), ""} {
		err := rulesAs(t.Context(), client, account)
		assert.Equal(t, connect.CodeOf(offErr), connect.CodeOf(err), "the rules, as %q", account)
		err = listenAs(t.Context(), client, account)
		assert.Equal(t, connect.CodeOf(offErr), connect.CodeOf(err), "the stream, as %q", account)
	}
}

func TestAtTestATesterPlays(t *testing.T) {
	client := atTest(t)

	require.NoError(t, rulesAs(t.Context(), client, tester.String()))
	require.NoError(t, listenAs(t.Context(), client, tester.String()))
}

package planetv1controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cphttpserver"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type fakeVerifier struct {
	valid map[string]cpsession.AccountID
	named map[string]cpsession.AccountID
	asked []string
}

func (v *fakeVerifier) Verify(_ context.Context, token string, _ string, _ time.Time) (*cpsession.Claims, error) {
	v.asked = append(v.asked, token)

	if account, ok := v.named[token]; ok {
		return &cpsession.Claims{Account: account}, nil
	}
	account, ok := v.valid[token]
	if !ok {
		return nil, errors.New("no")
	}
	return &cpsession.Claims{Account: account, Attested: true}, nil
}

type sessionResult struct {
	ran      bool
	account  string
	registry prometheus.Gatherer
	err      error
}

func checkSession(
	t *testing.T,
	verifier ClickSessionVerifier,
	procedure string,
	token string,
) sessionResult {
	t.Helper()

	registry := prometheus.NewRegistry()
	interceptor := NewSessionInterceptor(verifier, nil, registry)

	result := sessionResult{registry: registry}
	next := connect.UnaryFunc(func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		result.ran = true
		result.account = cpctx.GetAccount(ctx)
		return connect.NewResponse(&planetv1.ClickResponse{}), nil
	})

	header := http.Header{}
	if token != "" {
		header.Set(cpconnect.SessionHeader, token)
	}

	req := fakeRequest{spec: connect.Spec{Procedure: procedure}, header: header}

	_, result.err = interceptor.WrapUnary(next)(t.Context(), req)

	return result
}

func validVerifier() *fakeVerifier {
	return &fakeVerifier{
		valid: map[string]cpsession.AccountID{"good-token": {15: 1}},
		named: map[string]cpsession.AccountID{"identity-token": {15: 2}},
	}
}

func TestSessionInterceptor(t *testing.T) {
	t.Run("lets a click with a valid session through and puts its account on the context", func(t *testing.T) {
		result := checkSession(t, validVerifier(), planetv1connect.ClickServiceClickProcedure, "good-token")

		require.NoError(t, result.err)
		require.True(t, result.ran)
		require.Equal(t, cpsession.AccountID{15: 1}.String(), result.account)
		require.InDelta(t, 1.0, sessionChecks(t, result.registry, "valid"), 1e-9)
	})

	t.Run("refuses a click carrying no session at all", func(t *testing.T) {
		result := checkSession(t, validVerifier(), planetv1connect.ClickServiceClickProcedure, "")

		require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(result.err))
		require.ErrorIs(t, result.err, ErrNoSession)
		require.False(t, result.ran, "a refused click must not reach the use case")
		require.InDelta(t, 1.0, sessionChecks(t, result.registry, "missing"), 1e-9)
	})

	t.Run("refuses a click carrying a session it did not mint", func(t *testing.T) {
		result := checkSession(t, validVerifier(), planetv1connect.ClickServiceClickProcedure, "forged")

		require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(result.err))
		require.False(t, result.ran)
		require.InDelta(t, 1.0, sessionChecks(t, result.registry, "invalid"), 1e-9)
	})

	t.Run("refuses a click whose token only names its holder, so the client passes Turnstile", func(t *testing.T) {
		result := checkSession(t, validVerifier(), planetv1connect.ClickServiceClickProcedure, "identity-token")

		require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(result.err))
		require.False(t, result.ran)
		require.InDelta(t, 1.0, sessionChecks(t, result.registry, "unattested"), 1e-9)
	})

	t.Run("the invited practice requires a click session to join and to strike", func(t *testing.T) {
		for _, procedure := range []string{planetv1connect.ClickServiceGetVoidFrontProcedure, planetv1connect.ClickServiceStrikeVoidProcedure} {
			for _, token := range []string{"", "identity-token", "forged"} {
				result := checkSession(t, validVerifier(), procedure, token)
				require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(result.err))
				require.False(t, result.ran)
			}
			require.True(t, checkSession(t, validVerifier(), procedure, "good-token").ran)
		}
	})

	t.Run("refuses every procedure that spends a charge", func(t *testing.T) {
		for _, procedure := range []string{
			planetv1connect.ClickServiceDropBombProcedure,
			planetv1connect.ClickServiceUseRefillProcedure,
		} {
			result := checkSession(t, validVerifier(), procedure, "")

			require.ErrorIs(t, result.err, ErrNoSession, procedure)
			require.False(t, result.ran, procedure)
		}
	})

	t.Run("leaves the read procedures alone", func(t *testing.T) {
		verifier := validVerifier()

		for _, procedure := range []string{
			planetv1connect.ClickServiceGetMapProcedure,
			planetv1connect.ClickServiceMapDensityProcedure,
		} {
			result := checkSession(t, verifier, procedure, "")

			require.NoError(t, result.err, "a session is never needed to load or watch the planet")
			require.True(t, result.ran)
		}

		require.Empty(t, verifier.asked, "reads are never even offered to the verifier")
	})
}

func sessionChecks(t *testing.T, gatherer prometheus.Gatherer, verdict string) float64 {
	t.Helper()

	families, err := gatherer.Gather()
	require.NoError(t, err)

	found := prometheus.NewCounter(prometheus.CounterOpts{Name: "found"})
	for _, family := range families {
		if family.GetName() != "click_session_checks" {
			continue
		}
		for _, metric := range family.GetMetric() {
			for _, label := range metric.GetLabel() {
				if label.GetName() == "verdict" && label.GetValue() == verdict {
					found.Add(metric.GetCounter().GetValue())
				}
			}
		}
	}

	return testutil.ToFloat64(found)
}

type accountRecorder struct {
	accounts chan string
}

func (r accountRecorder) Execute(ctx context.Context, _ listen_for_events_usecase.Sink) error {
	r.accounts <- cpctx.GetAccount(ctx)
	return nil
}

func TestAStreamOpenedWithATokenKnowsItsAccount(t *testing.T) {
	recorder := accountRecorder{accounts: make(chan string, 1)}

	mux := http.NewServeMux()
	mux.Handle(planetv1connect.NewClickServiceHandler(
		ClickService{ListenForEventsHandler: listen_for_events_handler.New(recorder)},
		connect.WithInterceptors(errorNet(), NewSessionReaderInterceptor(accountVerifier{}, nil)),
	))
	server := httptest.NewServer(cphttpserver.IPReaderMiddleware(mux))
	t.Cleanup(server.Close)

	listen := func(token string) string {
		req := connect.NewRequest(&planetv1.ListenForEventsRequest{})
		req.Header().Set("X-Real-IP", "1.2.3.4")
		if token != "" {
			req.Header().Set(cpconnect.SessionHeader, token)
		}

		stream, err := planetv1connect.NewClickServiceClient(server.Client(), server.URL).ListenForEvents(t.Context(), req)
		require.NoError(t, err)
		for stream.Receive() {
		}
		require.NoError(t, stream.Err(), "a stream opened with no token or a bad one is refused nothing")
		require.NoError(t, stream.Close())

		return <-recorder.accounts
	}

	account := accountNumber(1)
	require.Equal(t, account.String(), listen(account.String()))
	require.Equal(t, account.String(), listen(namedPrefix+account.String()), "watching the planet needs no Turnstile check")
	require.Empty(t, listen(""))
	require.Empty(t, listen("forged"))
}

func TestTheMoveOfferKnowsItsSignedInCaller(t *testing.T) {
	verifier := &fakeVerifier{named: map[string]cpsession.AccountID{"identity-token": {15: 2}}}
	interceptor := NewSessionReaderInterceptor(linkedVerifier{verifier}, nil)

	for _, procedure := range []string{
		planetv1connect.ClickServiceKeepTilesProcedure,
		planetv1connect.ClickServiceGetHeldTilesProcedure,
	} {
		var account string
		var linked bool
		next := connect.UnaryFunc(func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
			account, linked = cpctx.GetAccount(ctx), cpctx.GetLinked(ctx)
			return connect.NewResponse(&planetv1.MoveTilesResponse{}), nil
		})
		header := http.Header{}
		header.Set(cpconnect.SessionHeader, "identity-token")

		_, err := interceptor.WrapUnary(next)(t.Context(), fakeRequest{spec: connect.Spec{Procedure: procedure}, header: header})

		require.NoError(t, err, procedure)
		require.Equal(t, cpsession.AccountID{15: 2}.String(), account, procedure)
		require.True(t, linked, procedure)
	}
}

type linkedVerifier struct {
	inner *fakeVerifier
}

func (v linkedVerifier) Verify(ctx context.Context, token string, ip string, at time.Time) (*cpsession.Claims, error) {
	claims, err := v.inner.Verify(ctx, token, ip, at)
	if err != nil {
		return nil, err
	}
	claims.Linked = true
	return claims, nil
}

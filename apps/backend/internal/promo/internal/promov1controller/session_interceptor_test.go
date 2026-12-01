package promov1controller

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1/promov1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ada = cpsession.AccountID{15: 1}

type tokenVerifier map[string]cpsession.Claims

func (v tokenVerifier) Verify(_ context.Context, token string, _ string, _ time.Time) (*cpsession.Claims, error) {
	claims, ok := v[token]
	if !ok {
		return nil, errors.New("not minted here")
	}
	return &claims, nil
}

var verifier = tokenVerifier{
	"a-click-token":     {Account: ada, Attested: true, Linked: true},
	"an-identity-token": {Account: ada, Linked: true},
}

type fakeRequest struct {
	connect.AnyRequest
	spec connect.Spec
}

func (r fakeRequest) Spec() connect.Spec {
	return r.spec
}

func run(t *testing.T, procedure string, token string) (string, bool, bool, error) {
	t.Helper()

	var (
		account string
		linked  bool
		ran     bool
	)
	next := connect.UnaryFunc(func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		account, linked, ran = cpctx.GetAccount(ctx), cpctx.GetLinked(ctx), true
		return connect.NewResponse(&promov1.GetEmailsResponse{}), nil
	})

	inner := connect.NewRequest(&promov1.GetEmailsRequest{})
	if token != "" {
		inner.Header().Set(cpconnect.SessionHeader, token)
	}
	interceptor := NewSessionInterceptor(verifier, cptime.SystemClock{}, prometheus.NewRegistry())
	_, err := interceptor.WrapUnary(next)(t.Context(), fakeRequest{AnyRequest: inner, spec: connect.Spec{Procedure: procedure}})

	return account, linked, ran, err
}

func TestTheCallersOwnYesOrNoTakesTheIdentityTokenOfAResumedSession(t *testing.T) {
	for _, procedure := range []string{
		promov1connect.EmailServiceGetEmailsProcedure,
		promov1connect.EmailServiceSetEmailsProcedure,
	} {
		for _, token := range []string{"a-click-token", "an-identity-token"} {
			account, linked, ran, err := run(t, procedure, token)
			require.NoError(t, err, procedure)
			require.True(t, ran, procedure)
			require.Equal(t, ada.String(), account, procedure)
			require.True(t, linked, "the handler reads the linked claim")
		}

		for _, token := range []string{"", "forged"} {
			_, _, ran, err := run(t, procedure, token)
			require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err), procedure)
			require.ErrorIs(t, err, ErrNoSession, procedure)
			require.False(t, ran, procedure)
		}
	}
}

func TestTheKeysCallsNeedNoToken(t *testing.T) {
	for _, procedure := range []string{
		promov1connect.EmailServiceStopEmailsProcedure,
		promov1connect.EmailServiceResumeEmailsProcedure,
	} {
		for _, token := range []string{"", "forged"} {
			account, _, ran, err := run(t, procedure, token)
			require.NoError(t, err, procedure)
			require.True(t, ran, procedure)
			require.Empty(t, account, "the key names the account, never the token")
		}
	}
}

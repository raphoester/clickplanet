package voidv1controller_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1/voidv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller"
)

type verifier struct{}

func (verifier) Verify(_ context.Context, token, _ string, _ time.Time) (*cpsession.Claims, error) {
	if token != "identity" && token != "click" {
		return nil, errors.New("invalid session")
	}
	return &cpsession.Claims{Account: cpsession.AccountID{1}, Attested: token == "click"}, nil
}

// An authenticated request reaches the stub. An identity-only session,
// an empty token and a forged token are all refused before either method.
func TestRehearsalRequiresAttestation(t *testing.T) {
	_, handler := voidv1connect.NewRehearsalServiceHandler(voidv1connect.UnimplementedRehearsalServiceHandler{},
		connect.WithInterceptors(voidv1controller.SessionInterceptor(verifier{})))
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := voidv1connect.NewRehearsalServiceClient(server.Client(), server.URL)
	for _, token := range []string{"", "identity", "forged", "click"} {
		want := connect.CodeUnauthenticated
		if token == "click" {
			want = connect.CodeUnimplemented
		}
		join := connect.NewRequest(&voidv1.GetVoidFrontRequest{})
		join.Header().Set(cpconnect.SessionHeader, token)
		_, err := client.GetVoidFront(t.Context(), join)
		require.Equal(t, want, connect.CodeOf(err))
		hit := connect.NewRequest(&voidv1.StrikeVoidRequest{})
		hit.Header().Set(cpconnect.SessionHeader, token)
		_, err = client.StrikeVoid(t.Context(), hit)
		require.Equal(t, want, connect.CodeOf(err))
	}
}

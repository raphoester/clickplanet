package log_calls_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/wrapperspb"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/admingate/admission"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/admingate/guard"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/admingate/guard/log_calls"
)

const procedure = "/test.v1.AdminService/Do"

type admitAll struct{}

func (admitAll) Execute(_ context.Context, visit admission.Visit) (admission.Caller, error) {
	if visit.Token != "" {
		return admission.ConnectionOf("0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10", "Claude"), nil
	}
	return admission.SessionOf("0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"), nil
}

func TestEveryCallIsLoggedWithItsOperatorItsAppWhatItAskedAndItsOutcome(t *testing.T) {
	var logs bytes.Buffer
	handler := connect.NewUnaryHandler(procedure,
		func(_ context.Context, req *connect.Request[wrapperspb.StringValue]) (*connect.Response[wrapperspb.StringValue], error) {
			if req.Msg.GetValue() == "missing" {
				return nil, connect.NewError(connect.CodeNotFound, errors.New("no such ban"))
			}
			return connect.NewResponse(&wrapperspb.StringValue{}), nil
		},
		connect.WithInterceptors(guard.New(admitAll{}), log_calls.New(slog.New(slog.NewTextHandler(&logs, nil)))),
	)
	router := http.NewServeMux()
	router.Handle(procedure, handler)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	client := connect.NewClient[wrapperspb.StringValue, wrapperspb.StringValue](http.DefaultClient, server.URL+procedure)

	_, err := client.CallUnary(t.Context(), connect.NewRequest(wrapperspb.String("1.2.3.4")))
	require.NoError(t, err)
	_, err = client.CallUnary(t.Context(), connect.NewRequest(wrapperspb.String("missing")))
	require.Error(t, err)

	assert.Contains(t, logs.String(),
		`level=INFO msg="admin call" operator=0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10 client="" procedure=/test.v1.AdminService/Do request="\"1.2.3.4\"" code=ok`)
	assert.Contains(t, logs.String(), `request="\"missing\"" code=not_found`)

	request := connect.NewRequest(wrapperspb.String("by token"))
	request.Header().Set("Authorization", "Bearer cpat_the-secret")
	_, err = client.CallUnary(t.Context(), request)
	require.NoError(t, err)

	assert.Contains(t, logs.String(),
		`operator=0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10 client=Claude procedure=`)
	assert.NotContains(t, logs.String(), "the-secret")
}

func TestTheAdminLogOmitsFreeTextNotes(t *testing.T) {
	var logs bytes.Buffer
	request := connect.NewRequest(&v1.MarkDecisionWrongRequest{DecisionId: "decision", Note: "sensitive detail", Learn: true})
	logged := log_calls.New(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{})))
	call := logged.WrapUnary(func(_ context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&v1.MarkDecisionWrongResponse{}), nil
	})
	_, err := call(t.Context(), request)
	require.NoError(t, err)
	require.Contains(t, logs.String(), "decision")
	require.NotContains(t, logs.String(), "sensitive detail")
	require.Equal(t, "sensitive detail", request.Msg.GetNote())
}

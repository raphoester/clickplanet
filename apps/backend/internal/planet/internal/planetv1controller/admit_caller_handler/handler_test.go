package admit_caller_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/admit_caller_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/refuse_caller_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/refusals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const account = "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f"

var at = time.Date(2026, 10, 26, 20, 0, 0, 0, time.UTC)

func TestAnAdmissionThatArrivesBeforeTheRefusalItEndsStillEndsIt(t *testing.T) {
	clock := cptime.NewFixedClock(at)
	book := refusals.NewBook(refusals.NewMemoryStore(), clock)
	admitted := connect.NewRequest(&planetv1.AdmitCallerRequest{
		Caller:    &planetv1.AdmitCallerRequest_AccountId{AccountId: account},
		DecidedAt: timestamppb.New(at.Add(time.Minute)),
	})

	_, err := admit_caller_handler.New(book).AdmitCaller(t.Context(), admitted)
	require.NoError(t, err)
	_, err = refuse_caller_handler.New(book).RefuseCaller(t.Context(), connect.NewRequest(&planetv1.RefuseCallerRequest{
		Caller:    &planetv1.RefuseCallerRequest_AccountId{AccountId: account},
		Until:     timestamppb.New(at.Add(24 * time.Hour)),
		DecidedAt: timestamppb.New(at),
	}))
	require.NoError(t, err)
	_, err = admit_caller_handler.New(book).AdmitCaller(t.Context(), admitted)
	require.NoError(t, err)

	clock.Advance(2 * time.Minute)
	_, refused, err := book.Refusal(t.Context(), clicks.Payer{Scope: "203.0.113.7", Account: account})
	require.NoError(t, err)
	assert.False(t, refused, "the later decision wins, not the later call")
}

func TestAnAdmissionOfAMalformedAccountOrWithNoTimeIsAnInvalidArgument(t *testing.T) {
	handler := admit_caller_handler.New(refusals.NewBook(refusals.NewMemoryStore(), cptime.NewFixedClock(at)))

	for name, req := range map[string]*planetv1.AdmitCallerRequest{
		"a malformed account": {Caller: &planetv1.AdmitCallerRequest_AccountId{AccountId: "nope"}, DecidedAt: timestamppb.New(at)},
		"no decision":         {Caller: &planetv1.AdmitCallerRequest_AccountId{AccountId: account}},
	} {
		_, err := handler.AdmitCaller(t.Context(), connect.NewRequest(req))
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
	}
}

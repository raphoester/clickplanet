package refuse_caller_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/refuse_caller_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/refusals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var at = time.Date(2026, 10, 26, 20, 0, 0, 0, time.UTC)

func refuse(scope string, until, decided time.Time) *connect.Request[planetv1.RefuseCallerRequest] {
	return connect.NewRequest(&planetv1.RefuseCallerRequest{
		Caller:    &planetv1.RefuseCallerRequest_Scope{Scope: scope},
		Until:     timestamppb.New(until),
		DecidedAt: timestamppb.New(decided),
	})
}

func TestARefusalIsKeptForTheScopeOfTheAddressItNames(t *testing.T) {
	book := refusals.NewBook(refusals.NewMemoryStore(), cptime.NewFixedClock(at))

	_, err := refuse_caller_handler.New(book).RefuseCaller(t.Context(), refuse("2001:db8:1:2:aa::1", at.Add(time.Hour), at))
	require.NoError(t, err)

	refusal, refused, err := book.Refusal(t.Context(), clicks.Payer{Scope: "2001:db8:1:2::/64"})
	require.NoError(t, err)
	require.True(t, refused)
	assert.Equal(t, at.Add(time.Hour), refusal.Until())
}

func TestARefusalCalledAgainOrOutOfOrderChangesNothing(t *testing.T) {
	store := refusals.NewMemoryStore()
	handler := refuse_caller_handler.New(refusals.NewBook(store, cptime.NewFixedClock(at)))
	extended := refuse("203.0.113.7", at.Add(24*time.Hour), at.Add(time.Minute))

	for _, req := range []*connect.Request[planetv1.RefuseCallerRequest]{
		extended, refuse("203.0.113.7", at.Add(time.Hour), at), extended,
	} {
		_, err := handler.RefuseCaller(t.Context(), req)
		require.NoError(t, err, "every call answers the same")
	}

	assert.Equal(t, refusals.Snapshot{Until: at.Add(24 * time.Hour), DecidedAt: at.Add(time.Minute)},
		store.Kept(refusals.Caller{Scope: "203.0.113.7"}))
}

func TestACallThatNamesNoCallerOrNoTimeIsAnInvalidArgument(t *testing.T) {
	store := refusals.NewMemoryStore()
	handler := refuse_caller_handler.New(refusals.NewBook(store, cptime.NewFixedClock(at)))
	scope := &planetv1.RefuseCallerRequest_Scope{Scope: "203.0.113.7"}

	for name, req := range map[string]*planetv1.RefuseCallerRequest{
		"no caller":      {Until: timestamppb.New(at), DecidedAt: timestamppb.New(at)},
		"not an address": {Caller: &planetv1.RefuseCallerRequest_Scope{Scope: "nope"}, Until: timestamppb.New(at), DecidedAt: timestamppb.New(at)},
		"no end":         {Caller: scope, DecidedAt: timestamppb.New(at)},
		"no decision":    {Caller: scope, Until: timestamppb.New(at)},
	} {
		_, err := handler.RefuseCaller(t.Context(), connect.NewRequest(req))
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
	}
	assert.Equal(t, refusals.Snapshot{}, store.Kept(refusals.Caller{Scope: "203.0.113.7"}))
}

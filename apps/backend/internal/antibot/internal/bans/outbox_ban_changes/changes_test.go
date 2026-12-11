package outbox_ban_changes_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans/outbox_ban_changes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

var at = time.Date(2026, 10, 26, 20, 0, 0, 0, time.UTC)

func recorded(t *testing.T, caller bans.Caller, until time.Time) []proto.Message {
	t.Helper()
	outbox := &cpatomic.FakeOutbox{}

	require.NoError(t, cpatomic.FakeTransactioner{}.InTx(t.Context(), func(ctx context.Context) error {
		return outbox_ban_changes.New(outbox).Enforce(ctx, caller, until, at)
	}))
	return outbox.Recorded()
}

func TestAScopesBanIsToldWithItsEnd(t *testing.T) {
	got := recorded(t, bans.Caller{Scope: "2001:db8::/64"}, at.Add(time.Hour))

	require.Len(t, got, 1)
	assert.True(t, proto.Equal(&antibotv1.BanChanged{
		Caller:    &antibotv1.BanChanged_Scope{Scope: "2001:db8::/64"},
		Until:     timestamppb.New(at.Add(time.Hour)),
		DecidedAt: timestamppb.New(at),
	}, got[0]), "got %v", got[0])
}

func TestAnAccountsBanThatEndsNowIsToldEndingAtItsDecision(t *testing.T) {
	got := recorded(t, bans.Caller{Account: "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f"}, at)

	require.Len(t, got, 1)
	assert.True(t, proto.Equal(&antibotv1.BanChanged{
		Caller:    &antibotv1.BanChanged_AccountId{AccountId: "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f"},
		Until:     timestamppb.New(at),
		DecidedAt: timestamppb.New(at),
	}, got[0]), "got %v", got[0])
}

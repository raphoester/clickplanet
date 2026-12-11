package ban_changed_subscriber_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/subscribers/ban_changed_subscriber"
)

const account = "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f"

var at = time.Date(2026, 10, 26, 20, 0, 0, 0, time.UTC)

func TestEachFactIsAskedOfTheGameAsItComesTwiceOrOutOfOrder(t *testing.T) {
	game := &bans.MemoryEnforcer{}
	subscriber := ban_changed_subscriber.New(game)
	banned := &antibotv1.BanChanged{
		Caller: &antibotv1.BanChanged_AccountId{AccountId: account},
		Until:  timestamppb.New(at.Add(time.Hour)), DecidedAt: timestamppb.New(at),
	}
	lifted := &antibotv1.BanChanged{
		Caller: &antibotv1.BanChanged_AccountId{AccountId: account},
		Until:  timestamppb.New(at.Add(time.Minute)), DecidedAt: timestamppb.New(at.Add(time.Minute)),
	}

	for _, fact := range []*antibotv1.BanChanged{lifted, banned, banned} {
		require.NoError(t, subscriber.Handle(t.Context(), fact))
	}

	assert.Equal(t, []bans.Told{
		{Caller: bans.Caller{Account: account}, Until: at.Add(time.Minute), At: at.Add(time.Minute)},
		{Caller: bans.Caller{Account: account}, Until: at.Add(time.Hour), At: at},
		{Caller: bans.Caller{Account: account}, Until: at.Add(time.Hour), At: at},
	}, game.Told(), "planet keeps the latest decision by its time, so nothing is held back")
}

type answering struct {
	err error
}

func (a answering) Enforce(context.Context, bans.Caller, time.Time, time.Time) error {
	return a.err
}

func TestOnlyARefusalForGoodIsAcked(t *testing.T) {
	fact := &antibotv1.BanChanged{
		Caller: &antibotv1.BanChanged_Scope{Scope: "1.2.3.4"}, Until: timestamppb.New(at), DecidedAt: timestamppb.New(at),
	}

	require.NoError(t, ban_changed_subscriber.New(answering{err: fmt.Errorf("%w: no caller", bans.ErrRefused)}).
		Handle(t.Context(), fact))
	require.Error(t, ban_changed_subscriber.New(answering{err: errors.New("planet is down")}).Handle(t.Context(), fact),
		"no answer: the fact stays pending and is tried again")
}

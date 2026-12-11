package kinds_unlocked_subscriber_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/planetwords"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/kinds_unlocked_subscriber"
)

type keep struct {
	account accounts.AccountID
	kinds   []levels.Kind
	at      time.Time
}

type bonuses struct {
	asked []keep
	err   error
}

func (b *bonuses) KeepUnlocks(_ context.Context, account accounts.AccountID, kinds []levels.Kind, at time.Time) error {
	b.asked = append(b.asked, keep{account: account, kinds: kinds, at: at})
	return b.err
}

var (
	ada     = accounts.AccountID{15: 1}
	monday  = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	tuesday = monday.Add(24 * time.Hour)
	spread  = planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS
	shields = planetv1.BonusKind_BONUS_KIND_SHIELDS
)

func unlocked(at time.Time, kinds ...planetv1.BonusKind) *progressionv1.KindsUnlocked {
	return &progressionv1.KindsUnlocked{AccountId: ada.String(), Kinds: kinds, DecidedAt: timestamppb.New(at)}
}

func TestUnlocksToldTwiceAreAskedTwiceAsDecided(t *testing.T) {
	asked := &bonuses{}
	subscriber := kinds_unlocked_subscriber.New(asked)

	require.NoError(t, subscriber.Handle(t.Context(), unlocked(monday, spread)))
	require.NoError(t, subscriber.Handle(t.Context(), unlocked(monday, spread)))

	once := keep{account: ada, kinds: []levels.Kind{"spread_clicks"}, at: monday}
	assert.Equal(t, []keep{once, once}, asked.asked, "the bonuses keep one decision per time")
}

func TestUnlocksToldInTheOtherOrderAreEachAskedWithTheirOwnTime(t *testing.T) {
	asked := &bonuses{}
	subscriber := kinds_unlocked_subscriber.New(asked)

	require.NoError(t, subscriber.Handle(t.Context(), unlocked(tuesday, spread, shields)))
	require.NoError(t, subscriber.Handle(t.Context(), unlocked(monday, spread)))

	assert.Equal(t, []keep{
		{account: ada, kinds: []levels.Kind{"spread_clicks", "shields"}, at: tuesday},
		{account: ada, kinds: []levels.Kind{"spread_clicks"}, at: monday},
	}, asked.asked, "the bonuses keep the latest decided_at")
}

func TestARemovedGuestIsAskedToKeepNothing(t *testing.T) {
	asked := &bonuses{}

	require.NoError(t, kinds_unlocked_subscriber.New(asked).Handle(t.Context(), unlocked(monday)))

	assert.Equal(t, []keep{{account: ada, kinds: []levels.Kind{}, at: monday}}, asked.asked)
}

func TestARefusalForGoodIsAcked(t *testing.T) {
	refused := &bonuses{err: fmt.Errorf("%w: a bad kind", levels.ErrRefused)}

	require.NoError(t, kinds_unlocked_subscriber.New(refused).Handle(t.Context(), unlocked(monday, spread)))
}

func TestNoAnswerIsTriedAgain(t *testing.T) {
	down := errors.New("the bonuses module is down")

	require.ErrorIs(t, kinds_unlocked_subscriber.New(&bonuses{err: down}).Handle(t.Context(), unlocked(monday, spread)), down)
}

func TestUnlocksThatCannotBeReadAskForNothing(t *testing.T) {
	noAccount, unknownKind, noTime := unlocked(monday, spread), unlocked(monday, planetv1.BonusKind_BONUS_KIND_UNSPECIFIED), unlocked(monday, spread)
	noAccount.AccountId = ""
	noTime.DecidedAt = nil
	asked := &bonuses{}
	subscriber := kinds_unlocked_subscriber.New(asked)

	require.ErrorIs(t, subscriber.Handle(t.Context(), noAccount), accounts.ErrInvalidAccount)
	require.ErrorIs(t, subscriber.Handle(t.Context(), unknownKind), planetwords.ErrUnknownKind)
	require.ErrorIs(t, subscriber.Handle(t.Context(), noTime), kinds_unlocked_subscriber.ErrNoTime)
	assert.Empty(t, asked.asked)
}

package level_raised_subscriber_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/level_raised_subscriber"
)

type levelUp struct {
	account  accounts.AccountID
	level    levels.Level
	unlocked []levels.Kind
}

type bonuses struct {
	asked []levelUp
	err   error
}

func (b *bonuses) PayLevelUp(_ context.Context, account accounts.AccountID, level levels.Level, unlocked []levels.Kind) error {
	b.asked = append(b.asked, levelUp{account: account, level: level, unlocked: unlocked})
	return b.err
}

var (
	ada    = accounts.AccountID{15: 1}
	monday = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	spread = planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS
	bomb   = planetv1.BonusKind_BONUS_KIND_BOMB
)

func raised(level uint32, unlocked ...planetv1.BonusKind) *progressionv1.LevelRaised {
	return &progressionv1.LevelRaised{AccountId: ada.String(), Level: level, Unlocked: unlocked, RaisedAt: timestamppb.New(monday)}
}

func TestARaiseToldTwiceAsksForTheSameLevelUpTwice(t *testing.T) {
	asked := &bonuses{}
	subscriber := level_raised_subscriber.New(asked)

	require.NoError(t, subscriber.Handle(t.Context(), raised(2, spread)))
	require.NoError(t, subscriber.Handle(t.Context(), raised(2, spread)))

	once := levelUp{account: ada, level: 2, unlocked: []levels.Kind{"spread_clicks"}}
	assert.Equal(t, []levelUp{once, once}, asked.asked, "the bonuses pay one grant per account and level")
}

func TestRaisesToldInTheOtherOrderAskForTheSameLevelUps(t *testing.T) {
	inOrder, reversed := &bonuses{}, &bonuses{}

	require.NoError(t, level_raised_subscriber.New(inOrder).Handle(t.Context(), raised(2, spread)))
	require.NoError(t, level_raised_subscriber.New(inOrder).Handle(t.Context(), raised(7, spread, bomb)))
	require.NoError(t, level_raised_subscriber.New(reversed).Handle(t.Context(), raised(7, spread, bomb)))
	require.NoError(t, level_raised_subscriber.New(reversed).Handle(t.Context(), raised(2, spread)))

	assert.ElementsMatch(t, inOrder.asked, reversed.asked)
}

func TestARefusalForGoodIsAcked(t *testing.T) {
	refused := &bonuses{err: fmt.Errorf("%w: a bad kind", levels.ErrRefused)}

	require.NoError(t, level_raised_subscriber.New(refused).Handle(t.Context(), raised(2, spread)))
}

func TestNoAnswerIsTriedAgain(t *testing.T) {
	down := errors.New("the bonuses module is down")

	require.ErrorIs(t, level_raised_subscriber.New(&bonuses{err: down}).Handle(t.Context(), raised(2, spread)), down)
}

func TestARaiseThatCannotBeReadAsksForNothing(t *testing.T) {
	noAccount, unknownKind := raised(2, spread), raised(2, planetv1.BonusKind_BONUS_KIND_UNSPECIFIED)
	noAccount.AccountId = ""
	asked := &bonuses{}
	subscriber := level_raised_subscriber.New(asked)

	require.ErrorIs(t, subscriber.Handle(t.Context(), noAccount), accounts.ErrInvalidAccount)
	require.ErrorIs(t, subscriber.Handle(t.Context(), unknownKind), planetwords.ErrUnknownKind)
	assert.Empty(t, asked.asked)
}

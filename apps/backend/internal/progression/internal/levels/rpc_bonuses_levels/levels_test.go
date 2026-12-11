package rpc_bonuses_levels_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/rpc_bonuses_levels"
)

type bonuses struct {
	err      error
	unlocks  []*bonusesv1.KeepUnlocksRequest
	levelUps []*bonusesv1.PayLevelUpRequest
}

func (b *bonuses) KeepUnlocks(
	_ context.Context, req *connect.Request[bonusesv1.KeepUnlocksRequest],
) (*connect.Response[bonusesv1.KeepUnlocksResponse], error) {
	b.unlocks = append(b.unlocks, req.Msg)
	if b.err != nil {
		return nil, b.err
	}
	return connect.NewResponse(&bonusesv1.KeepUnlocksResponse{}), nil
}

func (b *bonuses) PayLevelUp(
	_ context.Context, req *connect.Request[bonusesv1.PayLevelUpRequest],
) (*connect.Response[bonusesv1.PayLevelUpResponse], error) {
	b.levelUps = append(b.levelUps, req.Msg)
	if b.err != nil {
		return nil, b.err
	}
	return connect.NewResponse(&bonusesv1.PayLevelUpResponse{}), nil
}

var (
	ada    = accounts.AccountID{15: 1}
	monday = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
)

func TestTheUnlocksAreAskedInTheBonusesWords(t *testing.T) {
	told := &bonuses{}

	require.NoError(t, rpc_bonuses_levels.New(told).KeepUnlocks(t.Context(), ada, []levels.Kind{"enclose_clicks", "bomb"}, monday))

	require.Len(t, told.unlocks, 1)
	assert.True(t, proto.Equal(&bonusesv1.KeepUnlocksRequest{
		AccountId: ada.String(),
		Kinds:     []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS, planetv1.BonusKind_BONUS_KIND_BOMB},
		DecidedAt: timestamppb.New(monday),
	}, told.unlocks[0]))
}

func TestALevelUpIsNamedByTheAccountAndTheLevel(t *testing.T) {
	told := &bonuses{}
	pay := func(account accounts.AccountID, level levels.Level) {
		require.NoError(t, rpc_bonuses_levels.New(told).PayLevelUp(t.Context(), account, level, []levels.Kind{"enclose_clicks"}))
	}

	pay(ada, 4)
	pay(ada, 4)
	pay(ada, 5)
	pay(accounts.AccountID{15: 2}, 4)

	require.Len(t, told.levelUps, 4)
	assert.True(t, proto.Equal(&bonusesv1.PayLevelUpRequest{
		GrantId:   "ac55fedb-eff6-5cfc-b9b7-bdaeb07a5bee",
		AccountId: ada.String(),
		Level:     4,
		Unlocked:  []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS},
	}, told.levelUps[0]), "the grant a level-up was paid under before it was a call")
	assert.Equal(t, told.levelUps[0].GetGrantId(), told.levelUps[1].GetGrantId())
	assert.Equal(t, "d4cde12f-d2f1-51db-a949-5ddf42bc23b5", told.levelUps[2].GetGrantId())
	assert.Equal(t, "b4168359-67c2-57fe-8a6c-a9c99e815731", told.levelUps[3].GetGrantId())
}

func TestARefusalForGoodIsARefusal(t *testing.T) {
	for _, code := range []connect.Code{connect.CodeInvalidArgument, connect.CodeFailedPrecondition} {
		adapter := rpc_bonuses_levels.New(&bonuses{err: connect.NewError(code, errors.New("no"))})

		require.ErrorIs(t, adapter.KeepUnlocks(t.Context(), ada, []levels.Kind{"bomb"}, monday), levels.ErrRefused, "%s", code)
		require.ErrorIs(t, adapter.PayLevelUp(t.Context(), ada, 7, []levels.Kind{"bomb"}), levels.ErrRefused, "%s", code)
	}
}

func TestAnyOtherFailureIsNoRefusal(t *testing.T) {
	adapter := rpc_bonuses_levels.New(&bonuses{err: connect.NewError(connect.CodeUnavailable, errors.New("down"))})

	err := adapter.KeepUnlocks(t.Context(), ada, []levels.Kind{"bomb"}, monday)
	require.Error(t, err)
	assert.NotErrorIs(t, err, levels.ErrRefused)
	err = adapter.PayLevelUp(t.Context(), ada, 7, []levels.Kind{"bomb"})
	require.Error(t, err)
	assert.NotErrorIs(t, err, levels.ErrRefused)
}

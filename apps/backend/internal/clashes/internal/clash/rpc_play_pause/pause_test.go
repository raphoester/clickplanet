package rpc_play_pause_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/rpc_play_pause"
)

type status struct {
	frozen, battle       bool
	freezeErr, battleErr error
}

func (s *status) GetFreeze(
	context.Context, *connect.Request[planetv1.GetFreezeRequest],
) (*connect.Response[planetv1.GetFreezeResponse], error) {
	if s.freezeErr != nil {
		return nil, s.freezeErr
	}
	return connect.NewResponse(&planetv1.GetFreezeResponse{Frozen: s.frozen}), nil
}

func (s *status) GetBattleStatus(
	context.Context, *connect.Request[gamemasterv1.GetBattleStatusRequest],
) (*connect.Response[gamemasterv1.GetBattleStatusResponse], error) {
	if s.battleErr != nil {
		return nil, s.battleErr
	}
	return connect.NewResponse(&gamemasterv1.GetBattleStatusResponse{Active: s.battle}), nil
}

func TestPlayResumesOnlyAfterBothTheFreezeAndTheBattleEnd(t *testing.T) {
	s := &status{}
	play := rpc_play_pause.New(s, s, time.Second)
	check := func(want bool) {
		t.Helper()
		paused, err := play.Paused(t.Context())
		require.NoError(t, err)
		require.Equal(t, want, paused)
	}
	check(false)
	s.frozen = true
	check(true)
	s.frozen = false
	check(false)
	s.frozen, s.battle = true, true
	check(true)
	s.frozen = false
	check(true)
	s.battle = false
	check(false)
}

func TestAnUnavailableServiceOnlyBlocksTheCheckWhenNoPauseIsConfirmed(t *testing.T) {
	unavailable := errors.New("unavailable")
	for _, s := range []status{{freezeErr: unavailable}, {battleErr: unavailable}} {
		play := rpc_play_pause.New(&s, &s, time.Second)
		_, err := play.Paused(t.Context())
		require.ErrorIs(t, err, unavailable)

		s.frozen, s.battle = s.freezeErr == nil, s.battleErr == nil
		paused, err := play.Paused(t.Context())
		require.NoError(t, err)
		require.True(t, paused)
	}
}

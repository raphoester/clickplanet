package lobby_battle_ended_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/lobby_battle_ended_subscriber"
)

var at = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

const lobby = "0193b0f2-0000-7000-8000-000000000001"

func TestABattleIsToldOnceWithItsWinnerAndTheTilesTheBetsMoved(t *testing.T) {
	poster := &lines.RecordedPoster{}
	event := &lobbiesv1.BattleEnded{
		LobbyId: lobby, Board: "earth-2", ProvinceId: 173, Ranking: []string{"fr", "de"},
		Gifts: []*lobbiesv1.Gift{{Tiles: 120}, {Tiles: 30}}, EndedAt: timestamppb.New(at),
	}

	require.NoError(t, lobby_battle_ended_subscriber.New(poster).Handle(t.Context(), event))
	require.NoError(t, lobby_battle_ended_subscriber.New(poster).Handle(t.Context(), event))

	kept := poster.Shown()
	require.Len(t, kept, 1, "a fact told twice is announced once")
	assert.Equal(t, lines.KindLobbyBattle, kept[0].Kind())
	assert.Equal(t, at, kept[0].At())
	assert.JSONEq(t, `{"winner":"fr","board":"earth-2","province":173,"tiles":150}`, string(kept[0].Payload()))
}

func TestABattleWithNoRankingOrTimeIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}
	subscriber := lobby_battle_ended_subscriber.New(poster)

	require.Error(t, subscriber.Handle(t.Context(), &lobbiesv1.BattleEnded{LobbyId: lobby, EndedAt: timestamppb.New(at)}))
	require.Error(t, subscriber.Handle(t.Context(), &lobbiesv1.BattleEnded{LobbyId: lobby, Ranking: []string{"fr"}}))
	assert.Empty(t, poster.Posted())
}

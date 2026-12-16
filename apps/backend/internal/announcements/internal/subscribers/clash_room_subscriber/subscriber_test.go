package clash_room_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_fact_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_ended_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_room_subscriber"
)

var at = time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)

const (
	clash = "0193b0f2-0000-7000-8000-000000000001"
	bob   = "00000000-0000-0000-0000-000000000002"
)

type names struct{}

func (names) Name(context.Context, lines.AccountID) (string, error) { return "Bob", nil }

func TestEachFactOfAClashIsToldInItsRoomAloneOnce(t *testing.T) {
	poster := &lines.RecordedPoster{}
	useCase := announce_clash_fact_usecase.New(names{}, poster)
	when := timestamppb.New(at)
	ctx := t.Context()

	for range 2 {
		require.NoError(t, clash_room_subscriber.NewJoined(useCase).Handle(ctx,
			&clashesv1.ClashPlayerJoined{ClashId: clash, Version: 2, AccountId: bob, CountryId: "de", At: when}))
		require.NoError(t, clash_room_subscriber.NewBetChanged(useCase).Handle(ctx,
			&clashesv1.ClashBetChanged{ClashId: clash, Version: 3, AccountId: bob, PreviousCount: 0, Count: 40, At: when}))
		require.NoError(t, clash_room_subscriber.NewKicked(useCase).Handle(ctx,
			&clashesv1.ClashPlayerKicked{ClashId: clash, Version: 4, AccountId: bob, At: when}))
		require.NoError(t, clash_room_subscriber.NewLeft(useCase).Handle(ctx, &clashesv1.ClashPlayerLeft{
			ClashId: clash, Version: 5, AccountId: bob, Reason: clashesv1.LeaveReason_LEAVE_REASON_ALLEGIANCE_CHANGED, At: when,
		}))
		require.NoError(t, clash_room_subscriber.NewRulesChanged(useCase).Handle(ctx, &clashesv1.ClashRulesChanged{
			ClashId: clash, Version: 6, Game: minigamesv1.Game_GAME_LOOP, TeamSize: 2,
			WasGame: minigamesv1.Game_GAME_PLANE, WasTeamSize: 3, At: when,
		}))
		require.NoError(t, clash_room_subscriber.NewLocked(useCase).Handle(ctx,
			&clashesv1.ClashBetsLocked{ClashId: clash, Version: 7, At: when}))
		require.NoError(t, clash_room_subscriber.NewEnded(useCase).Handle(ctx,
			&clashesv1.ClashEnded{ClashId: clash, Ranking: []string{"de", "fr"}, EndedAt: when}))
	}

	shown := poster.Shown()
	require.Len(t, shown, 7, "a fact the bus delivers again is one line")
	payloads := make([]string, 0, len(shown))
	for _, line := range shown {
		assert.Equal(t, lines.KindClashFact, line.Kind())
		assert.Equal(t, clash, line.ClashRoom())
		assert.Empty(t, line.FlagRoom())
		assert.Equal(t, at, line.At())
		payloads = append(payloads, string(line.Payload()))
	}
	assert.JSONEq(t, `{"fact":"joined","name":"Bob","country":"de"}`, payloads[0])
	assert.JSONEq(t, `{"fact":"bet","name":"Bob","bet":{"from":0,"to":40}}`, payloads[1])
	assert.JSONEq(t, `{"fact":"kicked","name":"Bob"}`, payloads[2])
	assert.JSONEq(t, `{"fact":"left","name":"Bob","reason":"allegiance_changed"}`, payloads[3])
	assert.JSONEq(t, `{"fact":"rules","rules":{"fromGame":"plane","toGame":"loop","fromTeam":3,"toTeam":2}}`, payloads[4])
	assert.JSONEq(t, `{"fact":"locked"}`, payloads[5])
	assert.JSONEq(t, `{"fact":"won","country":"de"}`, payloads[6])
}

func TestACancelledClashIsToldInItsRoomAndNotInTheWorld(t *testing.T) {
	poster := &lines.RecordedPoster{}
	event := &clashesv1.ClashEnded{
		ClashId: clash, CancelReason: clashesv1.CancelReason_CANCEL_REASON_ORGANISER_LEFT, EndedAt: timestamppb.New(at),
	}

	require.NoError(t, clash_ended_subscriber.New(poster).Handle(t.Context(), event))
	assert.Empty(t, poster.Posted(), "the world's clash_ended line is a winner's")

	require.NoError(t, clash_room_subscriber.NewEnded(announce_clash_fact_usecase.New(names{}, poster)).Handle(t.Context(), event))
	require.Len(t, poster.Posted(), 1)
	assert.Equal(t, clash, poster.Posted()[0].ClashRoom())
	assert.JSONEq(t, `{"fact":"cancelled","reason":"organiser_left"}`, string(poster.Posted()[0].Payload()))
}

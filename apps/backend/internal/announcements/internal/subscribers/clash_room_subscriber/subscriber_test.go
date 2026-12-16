package clash_room_subscriber_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_fact_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_ended_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_opened_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_room_subscriber"
)

var at = time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)

const (
	clash = "0193b0f2-0000-7000-8000-000000000001"
	ada   = "00000000-0000-0000-0000-000000000001"
	bob   = "00000000-0000-0000-0000-000000000002"
)

type names struct{}

func (names) Name(context.Context, lines.AccountID) (string, error) { return "Bob", nil }

type rooms struct{ told []string }

func (r *rooms) Open(_ context.Context, clash string) error {
	r.told = append(r.told, "open "+clash)
	return nil
}

func (r *rooms) Allow(_ context.Context, _ string, account lines.AccountID, version uint64) error {
	r.told = append(r.told, fmt.Sprintf("allow %s %d", account, version))
	return nil
}

func (r *rooms) Stop(_ context.Context, _ string, account lines.AccountID, version uint64, final bool) error {
	r.told = append(r.told, fmt.Sprintf("stop %s %d %t", account, version, final))
	return nil
}

func (r *rooms) Close(_ context.Context, clash string) error {
	r.told = append(r.told, "close "+clash)
	return nil
}

func TestEachFactOfAClashIsToldInItsRoomAloneOnce(t *testing.T) {
	poster := &lines.RecordedPoster{}
	writers := &rooms{}
	useCase := announce_clash_fact_usecase.New(names{}, poster, writers)
	when := timestamppb.New(at)
	ctx := t.Context()

	for range 2 {
		require.NoError(t, clash_room_subscriber.NewOpened(useCase).Handle(ctx,
			&clashesv1.ClashOpened{ClashId: clash, OrganiserAccountId: ada, CountryId: "fr", CreatedAt: when}))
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
	assert.Equal(t, []string{
		"open " + clash, "allow " + ada + " 1", "allow " + bob + " 2", "stop " + bob + " 4 true", "stop " + bob + " 5 false",
		"close " + clash,
	}, writers.told[:6], "the chat applies each fact once: it is told again on a redelivery")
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

	require.NoError(t, clash_room_subscriber.NewEnded(announce_clash_fact_usecase.New(names{}, poster, &rooms{})).Handle(t.Context(), event))
	require.Len(t, poster.Posted(), 1)
	assert.Equal(t, clash, poster.Posted()[0].ClashRoom())
	assert.JSONEq(t, `{"fact":"cancelled","reason":"organiser_left"}`, string(poster.Posted()[0].Payload()))
}

func TestATestClashIsToldInItsRoomAndNeverInTheWorld(t *testing.T) {
	poster := &lines.RecordedPoster{}
	writers := &rooms{}
	when := timestamppb.New(at)
	opened := &clashesv1.ClashOpened{ClashId: clash, OrganiserAccountId: ada, CountryId: "fr", Count: 5, CreatedAt: when, Test: true}
	ended := &clashesv1.ClashEnded{
		ClashId: clash, Ranking: []string{"fr", "de"}, Gifts: []*clashesv1.Gift{{FromAccountId: bob, ToAccountId: ada, Tiles: 5}},
		EndedAt: when, Test: true,
	}

	require.NoError(t, clash_opened_subscriber.New(announce_clash_usecase.New(names{}, poster)).Handle(t.Context(), opened))
	require.NoError(t, clash_ended_subscriber.New(poster).Handle(t.Context(), ended))
	assert.Empty(t, poster.Posted(), "no world line and no flag room line")

	useCase := announce_clash_fact_usecase.New(names{}, poster, writers)
	require.NoError(t, clash_room_subscriber.NewOpened(useCase).Handle(t.Context(), opened))
	require.NoError(t, clash_room_subscriber.NewEnded(useCase).Handle(t.Context(), ended))
	assert.Equal(t, []string{"open " + clash, "allow " + ada + " 1", "close " + clash}, writers.told)
	require.Len(t, poster.Posted(), 1)
	assert.Equal(t, clash, poster.Posted()[0].ClashRoom())
	assert.JSONEq(t, `{"fact":"won","country":"fr"}`, string(poster.Posted()[0].Payload()), "no tiles named")
}

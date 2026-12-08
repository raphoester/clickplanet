package battle_ended_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_round_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/battle_ended_subscriber"
)

var endedAt = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)

const (
	finaleRound = "0b4f5c0e-6a52-4f39-9d3e-3c1e8f0a7d21"
	firstRound  = "5d3a1c2e-1b7f-4e0c-8a9d-2f6b4c8e0a13"
)

var scored = lines.FakeResults{Rounds: map[lines.RoundID][]lines.Place{
	finaleRound: {lines.PlaceOf("fr", 1, 75), lines.PlaceOf("de", 2, 54)},
	firstRound:  {lines.PlaceOf("de", 1, 50)},
}}

func subscriber(poster *lines.RecordedPoster) battle_ended_subscriber.Subscriber {
	return battle_ended_subscriber.New(announce_round_usecase.New(scored,
		poster))
}

func TestTheFinaleIsAnnouncedAsARoundOfItsOwnAtItsTimes(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster).Handle(t.Context(), &gamemasterv1.BattleEnded{
		Season: 0, Number: 2, Times: 3, EndsSeason: true, RoundId: finaleRound, EndedAt: timestamppb.New(endedAt),
	})

	require.NoError(t, err)
	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.Equal(t, lines.KindRound, kept[0].Kind())
	assert.Equal(t, endedAt, kept[0].At())
	assert.JSONEq(t, `{"number":2,"finale":true,"own":true,"times":3,"podium":[
		{"country":"fr","rank":1,"points":75},
		{"country":"de","rank":2,"points":54}
	]}`, string(kept[0].Payload()))
}

func TestABattleIsAnnouncedApartFromTheDayOfItsNumber(t *testing.T) {
	poster := &lines.RecordedPoster{}
	battle := &gamemasterv1.BattleEnded{Number: 1, Times: 2, RoundId: firstRound, EndedAt: timestamppb.New(endedAt)}

	require.NoError(t, subscriber(poster).Handle(t.Context(), battle))
	require.NoError(t, subscriber(poster).Handle(t.Context(), battle))
	day, err := lines.DayOf(0, 1).Line(endedAt)
	require.NoError(t, err)

	kept := poster.Shown()
	require.Len(t, kept, 1, "a battle told twice is announced once")
	assert.NotEqual(t, day.ID(), kept[0].ID())
}

func TestABattleWithNoEndIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.Error(t, subscriber(poster).Handle(t.Context(), &gamemasterv1.BattleEnded{Number: 1, RoundId: firstRound}))

	assert.Empty(t, poster.Posted())
}

func TestABattleWithNoRoundIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster).Handle(t.Context(), &gamemasterv1.BattleEnded{Number: 1, EndedAt: timestamppb.New(endedAt)})

	require.ErrorIs(t, err, lines.ErrNoRound)
	assert.Empty(t, poster.Posted())
}

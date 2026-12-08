package day_ended_subscriber_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_round_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/day_ended_subscriber"
)

var endedAt = time.Date(2026, 10, 16, 21, 0, 0, 0, time.UTC)

var scored = lines.FakeResults{Rounds: map[lines.RoundID][]lines.Place{
	"season-0/day-5": {
		lines.PlaceOf("fr", 1, 25),
		lines.PlaceOf("de", 2, 18),
		lines.PlaceOf("es", 3, 15),
		lines.PlaceOf("it", 4, 12),
	},
	"season-1/day-5": {lines.PlaceOf("fr", 1, 25)},
}}

func subscriber(poster *lines.RecordedPoster, results lines.FakeResults) day_ended_subscriber.Subscriber {
	return day_ended_subscriber.New(announce_round_usecase.New(results,
		poster))
}

func dayEnded(season, day uint32) *gamemasterv1.DayEnded {
	return &gamemasterv1.DayEnded{
		Season: season, Day: day, RoundId: fmt.Sprintf("season-%d/day-%d", season, day), EndedAt: timestamppb.New(endedAt),
	}
}

func TestADayIsAnnouncedWithItsPodiumAtTheTimeItEnded(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster, scored).Handle(t.Context(), dayEnded(0, 5)))

	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.Equal(t, lines.KindRound, kept[0].Kind())
	assert.Equal(t, endedAt, kept[0].At())
	assert.JSONEq(t, `{"number":5,"podium":[
		{"country":"fr","rank":1,"points":25},
		{"country":"de","rank":2,"points":18},
		{"country":"es","rank":3,"points":15}
	]}`, string(kept[0].Payload()))
}

func TestADayToldTwiceIsAnnouncedOnce(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster, scored).Handle(t.Context(), dayEnded(0, 5)))
	require.NoError(t, subscriber(poster, scored).Handle(t.Context(), dayEnded(0, 5)))
	require.NoError(t, subscriber(poster, scored).Handle(t.Context(), dayEnded(1, 5)))

	assert.Len(t, poster.Shown(), 2, "day 5 of seasons 0 and 1")
}

func TestADayScoringCannotAnswerForIsNotAnnounced(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster, lines.FakeResults{Err: errors.New("scoring is down")}).Handle(t.Context(), dayEnded(0, 5))

	require.Error(t, err)
	assert.Empty(t, poster.Posted())
}

func TestADayWithNoEndIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.Error(t, subscriber(poster, scored).Handle(t.Context(), &gamemasterv1.DayEnded{Day: 5, RoundId: "season-0/day-5"}))

	assert.Empty(t, poster.Posted())
}

func TestADayWithNoRoundIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster, scored).Handle(t.Context(), &gamemasterv1.DayEnded{Day: 5, EndedAt: timestamppb.New(endedAt)})

	require.ErrorIs(t, err, lines.ErrNoRound)
	assert.Empty(t, poster.Posted())
}

package season_ended_subscriber_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_champion_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/season_ended_subscriber"
)

var endedAt = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)

var scored = lines.FakeResults{Tables: map[lines.BookID][]lines.Place{
	"season-0": {lines.PlaceOf("de", 1, 118), lines.PlaceOf("fr", 2, 97)},
	"season-1": nil,
}}

func subscriber(poster *lines.RecordedPoster, results lines.FakeResults) season_ended_subscriber.Subscriber {
	return season_ended_subscriber.New(announce_champion_usecase.New(results,
		poster))
}

var seasonZero = &gamemasterv1.SeasonEnded{Season: 0, BookId: "season-0", EndedAt: timestamppb.New(endedAt)}

func TestTheSeasonsChampionIsAnnouncedAtTheTimeItEnded(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster, scored).Handle(t.Context(), seasonZero))

	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.Equal(t, lines.KindChampion, kept[0].Kind())
	assert.Equal(t, endedAt, kept[0].At())
	assert.JSONEq(t, `{"season":0,"countries":["de"]}`, string(kept[0].Payload()))
}

func TestASeasonToldAgainIsNotAnnouncedAgain(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster, scored).Handle(t.Context(), seasonZero))
	require.NoError(t, subscriber(poster, scored).Handle(t.Context(), seasonZero))

	assert.Len(t, poster.Shown(), 1)
}

func TestASeasonNobodyScoredInIsNotAnnounced(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster, scored).Handle(t.Context(),
		&gamemasterv1.SeasonEnded{Season: 1, BookId: "season-1", EndedAt: timestamppb.New(endedAt)})

	require.NoError(t, err)
	assert.Empty(t, poster.Posted())
}

func TestASeasonScoringCannotAnswerForIsNotAnnounced(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster, lines.FakeResults{Err: errors.New("scoring is down")}).Handle(t.Context(), seasonZero)

	require.Error(t, err)
	assert.Empty(t, poster.Posted())
}

func TestASeasonWithNoEndIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.Error(t, subscriber(poster, scored).Handle(t.Context(), &gamemasterv1.SeasonEnded{BookId: "season-0"}))

	assert.Empty(t, poster.Posted())
}

func TestASeasonWithNoBookIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster, scored).Handle(t.Context(), &gamemasterv1.SeasonEnded{EndedAt: timestamppb.New(endedAt)})

	require.ErrorIs(t, err, lines.ErrNoBook)
	assert.Empty(t, poster.Posted())
}

func TestASeasonEndedByAFinaleBattleAnnouncesTheChampionAloneAndNotTheBattleAgain(t *testing.T) {
	poster := &lines.RecordedPoster{}
	ended := &gamemasterv1.SeasonEnded{
		Season: 0, BookId: "season-0", EndedAt: timestamppb.New(endedAt), FinaleRoundId: "b",
		FinaleBattle: &gamemasterv1.BattleEnded{Season: 0, Number: 3, Times: 3, EndsSeason: true, RoundId: "b", EndedAt: timestamppb.New(endedAt)},
	}

	require.NoError(t, subscriber(poster, scored).Handle(t.Context(), ended))

	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.Equal(t, lines.KindChampion, kept[0].Kind())
}

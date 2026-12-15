package clash_ended_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_ended_subscriber"
)

var at = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

const clash = "0193b0f2-0000-7000-8000-000000000001"

func TestAClashIsToldOnceWithItsWinnerAndTheTilesTheBetsMoved(t *testing.T) {
	poster := &lines.RecordedPoster{}
	event := &clashesv1.ClashEnded{
		ClashId: clash, Board: "earth-2", ProvinceId: 173, Ranking: []string{"fr", "de"},
		Gifts: []*clashesv1.Gift{{Tiles: 120}, {Tiles: 30}}, EndedAt: timestamppb.New(at),
	}

	require.NoError(t, clash_ended_subscriber.New(poster).Handle(t.Context(), event))
	require.NoError(t, clash_ended_subscriber.New(poster).Handle(t.Context(), event))

	kept := poster.Shown()
	require.Len(t, kept, 1, "a fact told twice is announced once")
	assert.Equal(t, lines.KindClashEnded, kept[0].Kind())
	assert.Equal(t, at, kept[0].At())
	assert.JSONEq(t, `{"winner":"fr","board":"earth-2","province":173,"tiles":150}`, string(kept[0].Payload()))
}

func TestAClashWithNoRankingOrTimeIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}
	subscriber := clash_ended_subscriber.New(poster)

	require.Error(t, subscriber.Handle(t.Context(), &clashesv1.ClashEnded{ClashId: clash, EndedAt: timestamppb.New(at)}))
	require.Error(t, subscriber.Handle(t.Context(), &clashesv1.ClashEnded{ClashId: clash, Ranking: []string{"fr"}}))
	assert.Empty(t, poster.Posted())
}

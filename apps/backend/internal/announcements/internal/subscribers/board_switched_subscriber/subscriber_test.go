package board_switched_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/board_switched_subscriber"
)

var at = time.Date(2026, 11, 22, 4, 0, 0, 0, time.UTC)

func subscriber(poster *lines.RecordedPoster) board_switched_subscriber.Subscriber {
	return board_switched_subscriber.New(poster)
}

func switched() *planetv1.BoardSwitched {
	return &planetv1.BoardSwitched{
		Map: "world", From: "earth-1", To: "earth-2", FromTiles: 260503, ToTiles: 1004682, SwitchedAt: timestamppb.New(at),
		Position: 41,
	}
}

func TestTheWorldsSwitchIsAnnouncedInTheWorldChat(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster).Handle(t.Context(), switched()))

	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.Equal(t, lines.KindBoardSwitched, kept[0].Kind())
	assert.Equal(t, at, kept[0].At())
	assert.Empty(t, kept[0].FlagRoom())
	assert.JSONEq(t, `{"from":"earth-1","to":"earth-2","fromTiles":260503,"toTiles":1004682}`, string(kept[0].Payload()))
}

func TestASwitchToldTwiceIsAnnouncedOnce(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster).Handle(t.Context(), switched()))
	require.NoError(t, subscriber(poster).Handle(t.Context(), switched()))

	assert.Len(t, poster.Shown(), 1)
}

func TestASwitchWithNoTimeIsRefusedAndAnotherMapsIsNotAnnounced(t *testing.T) {
	poster := &lines.RecordedPoster{}
	event := switched()
	event.SwitchedAt = nil
	require.Error(t, subscriber(poster).Handle(t.Context(), event))

	event = switched()
	event.Map = "battle"
	require.NoError(t, subscriber(poster).Handle(t.Context(), event))

	assert.Empty(t, poster.Posted())
}

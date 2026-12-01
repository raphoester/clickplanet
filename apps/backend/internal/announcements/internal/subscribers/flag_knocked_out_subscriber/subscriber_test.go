package flag_knocked_out_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/flag_knocked_out_subscriber"
)

var at = time.Date(2026, 11, 11, 20, 4, 0, 0, time.UTC)

func subscriber(poster *lines.RecordedPoster) flag_knocked_out_subscriber.Subscriber {
	return flag_knocked_out_subscriber.New(poster)
}

func TestEveryKnockOutIsAnnouncedInTheWorld(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster).Handle(t.Context(), &planetv1.FlagKnockedOut{
		Country: "fr", By: "de", TileId: 4, Cleared: 0, KnockedOutAt: timestamppb.New(at), Position: 9,
	})

	require.NoError(t, err)
	kept := poster.Posted()
	require.Len(t, kept, 1, "an empty capital too")
	assert.Equal(t, lines.KindKnockOut, kept[0].Kind())
	assert.Equal(t, at, kept[0].At())
	assert.Empty(t, kept[0].FlagRoom())
	assert.JSONEq(t, `{"country":"fr","by":"de"}`, string(kept[0].Payload()))
}

func TestAKnockOutToldTwiceIsAnnouncedOnce(t *testing.T) {
	poster := &lines.RecordedPoster{}
	event := &planetv1.FlagKnockedOut{Country: "fr", By: "de", KnockedOutAt: timestamppb.New(at), Position: 9}

	require.NoError(t, subscriber(poster).Handle(t.Context(), event))
	require.NoError(t, subscriber(poster).Handle(t.Context(), event))

	assert.Len(t, poster.Shown(), 1)
}

func TestAKnockOutWithNoTimeIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.Error(t, subscriber(poster).Handle(t.Context(), &planetv1.FlagKnockedOut{Country: "fr", By: "de"}))
	assert.Empty(t, poster.Posted())
}

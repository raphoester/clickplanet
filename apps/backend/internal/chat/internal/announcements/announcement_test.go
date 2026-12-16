package announcements_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes"
)

var at = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)

func TestAMuteIsAnnouncedUnderItsMutesID(t *testing.T) {
	first, err := announcements.MutedOf(mutes.MuteID{15: 1}, "guest_a1b2c3", mutes.Chat, time.Hour).Announcement(at)
	require.NoError(t, err)
	again, err := announcements.MutedOf(mutes.MuteID{15: 1}, "guest_a1b2c3", mutes.Chat, time.Hour).Announcement(at.Add(time.Hour))
	require.NoError(t, err)
	next, err := announcements.MutedOf(mutes.MuteID{15: 2}, "guest_a1b2c3", mutes.Chat, time.Hour).Announcement(at)
	require.NoError(t, err)

	assert.Equal(t, first.ID(), again.ID())
	assert.NotEqual(t, first.ID(), next.ID())
	assert.Equal(t, announcements.KindMute, first.Kind())
	assert.JSONEq(t, `{"name":"guest_a1b2c3","kind":"chat","seconds":3600}`, string(first.Payload()))
}

func TestAnAnnouncementInAFlagsRoomIsShownThereAndInTheWorld(t *testing.T) {
	announcement := announcements.NewAnnouncement(announcements.AnnouncementID{15: 1}, announcements.KindFlagMission, at,
		json.RawMessage(`{}`)).WithRoom(messages.FlagRoom("fr"))

	assert.Equal(t, messages.FlagRoom("fr"), announcement.Room())
	assert.True(t, announcement.In(messages.FlagRoom("fr")))
	assert.True(t, announcement.In(messages.World))
	assert.False(t, announcement.In(messages.FlagRoom("de")))
}

func TestAnAnnouncementInAClashsRoomIsShownThereAlone(t *testing.T) {
	brawl := messages.ClashRoom(uuid.MustParse("0193b0f2-0000-7000-8000-000000000001"))
	announcement := announcements.NewAnnouncement(announcements.AnnouncementID{15: 1}, announcements.KindClashFact, at,
		json.RawMessage(`{"fact":"locked"}`)).WithRoom(brawl)

	assert.True(t, announcement.In(brawl))
	assert.False(t, announcement.In(messages.World))
	assert.False(t, announcement.In(messages.FlagRoom("fr")))
}

func TestEveryOtherAnnouncementIsTheWorldsAlone(t *testing.T) {
	announcement := announcements.NewAnnouncement(announcements.AnnouncementID{15: 1}, announcements.KindBomb, at,
		json.RawMessage(`{}`))

	assert.Equal(t, messages.World, announcement.Room())
	assert.False(t, announcement.In(messages.FlagRoom("fr")), "a bomb by France is not France's room's news")
}

func TestAnAnnouncementsIDIsAUUID(t *testing.T) {
	id, err := announcements.AnnouncementIDOf("6ba7b811-9dad-51d1-80b4-00c04fd430c8")
	require.NoError(t, err)
	assert.Equal(t, announcements.AnnouncementID(uuid.MustParse("6ba7b811-9dad-51d1-80b4-00c04fd430c8")), id)

	_, err = announcements.AnnouncementIDOf("ledger/7/bomb")
	require.ErrorIs(t, err, announcements.ErrInvalidID)
}

func TestAPayloadIsAJSONObject(t *testing.T) {
	payload, err := announcements.PayloadOf(`{"country":"fr","cleared":3}`)
	require.NoError(t, err)
	assert.JSONEq(t, `{"country":"fr","cleared":3}`, string(payload))

	for _, text := range []string{"", "null", `["fr"]`, `"fr"`, `{"country":`} {
		_, err := announcements.PayloadOf(text)
		require.ErrorIs(t, err, announcements.ErrInvalidPayload, text)
	}
}

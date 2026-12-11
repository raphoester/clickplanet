package prune_usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/inmemory_announcement_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages/inmemory_message_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages/usecases/prune_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/reactions"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/reactions/inmemory_reaction_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var now = time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC)

func TestAPruneKeepsTheMessagesAndDeletesReactionsAndAnnouncementsPastRetention(t *testing.T) {
	sent := inmemory_message_storage.New()
	given := inmemory_reaction_storage.New()
	announced := inmemory_announcement_storage.New()
	account := messages.AccountID{15: 1}
	for _, at := range []time.Time{now.Add(-48 * time.Hour), now.Add(-time.Hour)} {
		id := messages.MessageID(at.String())
		require.NoError(t, sent.Append(t.Context(), messages.NewRecord(
			messages.Restored(t, messages.Snapshot{ID: id, SentAt: at, Account: account}), "203.0.113.7", "agent")))
		require.NoError(t, given.Save(t.Context(), reactions.On(id, 1, "guest:a", at)))
		_, err := announced.AppendOnce(t.Context(), announcements.NewAnnouncement(announcements.AnnouncementID(uuid.New()), announcements.KindBomb, at, nil))
		require.NoError(t, err)
	}

	changed, err := prune_usecase.New(cptime.NewFixedClock(now), 24*time.Hour, sent, given, announced).Execute(t.Context())

	require.NoError(t, err)
	assert.Equal(t, int64(3), changed, "an address, a reaction and an announcement")
	assert.Len(t, sent.Kept(), 2, "every message stays")
	address, err := sent.LatestAddress(t.Context(), account)
	require.NoError(t, err)
	assert.Equal(t, "203.0.113.7", address, "the recent message keeps its own")
}

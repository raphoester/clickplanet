package post_announcement_handler_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/inmemory_announcement_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/usecases/announce_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/chatv1controller/post_announcement_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

const id = "6ba7b811-9dad-51d1-80b4-00c04fd430c8"

var at = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

type recordedFeed struct{ updates []feed.Update }

func (r *recordedFeed) Publish(update feed.Update) { r.updates = append(r.updates, update) }

func request() *chatv1.PostAnnouncementRequest {
	return &chatv1.PostAnnouncementRequest{
		AnnouncementId: id,
		Kind:           chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_FLAG_MISSION,
		Payload:        `{"country":"fr","points":6}`,
		AnnouncedAt:    timestamppb.New(at),
		FlagRoom:       "fr",
	}
}

func TestALineIsKeptInItsRoomAndShownOnce(t *testing.T) {
	store, updates := inmemory_announcement_storage.New(), &recordedFeed{}
	handler := post_announcement_handler.New(announce_usecase.New(store, updates))

	_, err := handler.PostAnnouncement(t.Context(), connect.NewRequest(request()))
	require.NoError(t, err)
	_, err = handler.PostAnnouncement(t.Context(), connect.NewRequest(request()))
	require.NoError(t, err, "a line posted again answers the same")

	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, announcements.AnnouncementID(uuid.MustParse(id)), kept[0].ID())
	assert.Equal(t, announcements.KindFlagMission, kept[0].Kind())
	assert.Equal(t, at, kept[0].At())
	assert.Equal(t, messages.FlagRoom("fr"), kept[0].Room())
	assert.JSONEq(t, `{"country":"fr","points":6}`, string(kept[0].Payload()))
	assert.Len(t, updates.updates, 1, "shown the first time alone")
}

func TestALineWithNoRoomIsTheWorlds(t *testing.T) {
	store := inmemory_announcement_storage.New()
	req := request()
	req.Kind, req.FlagRoom = chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_BOMB, ""

	_, err := post_announcement_handler.New(announce_usecase.New(store, &recordedFeed{})).
		PostAnnouncement(t.Context(), connect.NewRequest(req))

	require.NoError(t, err)
	require.Len(t, store.Kept(), 1)
	assert.Equal(t, announcements.KindBomb, store.Kept()[0].Kind())
	assert.Equal(t, messages.World, store.Kept()[0].Room())
}

func TestEveryKindOnTheWireIsOneTheChatKeeps(t *testing.T) {
	for value, name := range chatv1.AnnouncementKind_name {
		kind := chatv1.AnnouncementKind(value)
		if kind == chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_UNSPECIFIED {
			continue
		}
		store := inmemory_announcement_storage.New()
		req := request()
		req.Kind = kind

		_, err := post_announcement_handler.New(announce_usecase.New(store, &recordedFeed{})).
			PostAnnouncement(t.Context(), connect.NewRequest(req))

		require.NoError(t, err, name)
		assert.True(t, store.Kept()[0].Kind().Known(), name)
	}
}

func TestABrokenLineIsRefusedForGood(t *testing.T) {
	for name, breaks := range map[string]func(*chatv1.PostAnnouncementRequest){
		"no uuid": func(r *chatv1.PostAnnouncementRequest) { r.AnnouncementId = "ledger/7/bomb" },
		"no kind": func(r *chatv1.PostAnnouncementRequest) {
			r.Kind = chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_UNSPECIFIED
		},
		"a new kind": func(r *chatv1.PostAnnouncementRequest) { r.Kind = chatv1.AnnouncementKind(99) },
		"no payload": func(r *chatv1.PostAnnouncementRequest) { r.Payload = "" },
		"a list":     func(r *chatv1.PostAnnouncementRequest) { r.Payload = `["fr"]` },
		"no time":    func(r *chatv1.PostAnnouncementRequest) { r.AnnouncedAt = nil },
	} {
		t.Run(name, func(t *testing.T) {
			store := inmemory_announcement_storage.New()
			req := request()
			breaks(req)

			_, err := post_announcement_handler.New(announce_usecase.New(store, &recordedFeed{})).
				PostAnnouncement(t.Context(), connect.NewRequest(req))

			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			assert.Empty(t, store.Kept())
		})
	}
}

type failingAppender struct{}

func (failingAppender) AppendOnce(context.Context, announcements.Announcement) (bool, error) {
	return false, errors.New("postgres is down")
}

func TestAStoreThatFailsIsNoRefusal(t *testing.T) {
	_, err := post_announcement_handler.New(announce_usecase.New(failingAppender{}, &recordedFeed{})).
		PostAnnouncement(t.Context(), connect.NewRequest(request()))

	require.Error(t, err)
	assert.NotEqual(t, connect.CodeInvalidArgument, connect.CodeOf(err), "the caller tries it again")
}

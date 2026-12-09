package chatv1controller_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	chatv1 "github.com/raphoester/countryclicker-backend/generated/proto/chat/v1"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/chatv1controller"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/feed"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/postgres_message_store"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg/cppgtest"
)

var server = &cppgtest.Server{}

func TestMain(m *testing.M) {
	server.Run(m)
}

var at = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

// callers names each caller by its token: the token is the guest's id.
type callers map[string]string

func (c callers) CallerOf(_ context.Context, header http.Header) (chatv1controller.Caller, error) {
	token := header.Get("X-Session-Token")
	name, ok := c[token]
	if !ok {
		return chatv1controller.Caller{}, chatv1controller.ErrUnknownCaller
	}
	return chatv1controller.Caller{Guest: message.Guest(uuid.MustParse(token)), Name: name}, nil
}

// members seats the guests listed, in one room, playing one match.
type members struct {
	room   message.Room
	match  uuid.UUID
	seated []message.Guest
}

func (m members) MemberOf(room message.Room, guest message.Guest) (uuid.UUID, int, error) {
	if room != m.room {
		return uuid.UUID{}, 0, chatv1controller.ErrNoRoom
	}
	for _, seated := range m.seated {
		if seated == guest {
			return m.match, len(m.seated), nil
		}
	}
	return uuid.UUID{}, 0, chatv1controller.ErrNotMember
}

type sent struct {
	guest  message.Guest
	match  uuid.UUID
	humans int
}

type steps struct {
	mu   sync.Mutex
	seen []sent
}

func (s *steps) Sent(guest message.Guest, match uuid.UUID, humans int, _ time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = append(s.seen, sent{guest: guest, match: match, humans: humans})
}

type fixture struct {
	service      chatv1controller.Service
	room         message.Room
	match        uuid.UUID
	ada, bo, cyd string
	steps        *steps
}

func setup(t *testing.T) fixture {
	t.Helper()
	db := server.CreateDatabase(t).OpenSchema(t, "chat", migrations.FS)
	ada, bo, cyd := uuid.NewString(), uuid.NewString(), uuid.NewString()
	room, match := message.Room(uuid.New()), uuid.New()
	heard := &steps{}
	return fixture{
		service: chatv1controller.Service{
			Callers: callers{ada: "Ada", bo: "Bo", cyd: "Cyd"},
			Members: members{room: room, match: match, seated: []message.Guest{
				message.Guest(uuid.MustParse(ada)), message.Guest(uuid.MustParse(bo)),
			}},
			Steps:  heard,
			Store:  postgres_message_store.New(db),
			Feed:   feed.New(),
			Limits: message.NewLimits(0, message.Banned()),
			Window: message.NewWindow(200, 30*24*time.Hour),
			Now:    func() time.Time { return at },
		},
		room: room, match: match, ada: ada, bo: bo, cyd: cyd, steps: heard,
	}
}

func as[T any](token string, msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("X-Session-Token", token)
	return req
}

func (f fixture) send(t *testing.T, token, text string) (*chatv1.ChatMessage, error) {
	t.Helper()
	res, err := f.service.SendMessage(t.Context(), as(token, &chatv1.SendMessageRequest{
		MatchId: f.room.String(), Text: text,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetMessage(), nil
}

func (f fixture) history(t *testing.T, token string) []*chatv1.ChatMessage {
	t.Helper()
	res, err := f.service.GetHistory(t.Context(), as(token, &chatv1.GetHistoryRequest{MatchId: f.room.String()}))
	require.NoError(t, err)
	return res.Msg.GetMessages()
}

func TestAGuestInTheRoomPostsUnderItsNameAndTheRoomHearsIt(t *testing.T) {
	f := setup(t)
	listening, stop := f.service.Feed.Listen(f.room)
	defer stop()

	posted, err := f.send(t, f.ada, "  gg France  ")

	require.NoError(t, err)
	assert.Equal(t, "gg France", posted.GetText())
	assert.Equal(t, "Ada", posted.GetName())
	assert.True(t, posted.GetMine())
	require.Len(t, listening, 1)
	heard, isMessage := (<-listening).Message()
	require.True(t, isMessage)
	assert.Equal(t, "gg France", heard.Text)
	read := f.history(t, f.bo)
	require.Len(t, read, 1)
	assert.Equal(t, f.ada, read[0].GetGuest(), "what KickPlayer names")
	assert.False(t, read[0].GetMine())
	assert.Equal(t, []sent{{guest: message.Guest(uuid.MustParse(f.ada)), match: f.match, humans: 2}}, f.steps.seen)
}

func TestABannedPhraseIsRefusedAsAnyBadTextAndNeverKept(t *testing.T) {
	f := setup(t)

	_, err := f.send(t, f.ada, "s1eg h3il")

	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.NotContains(t, err.Error(), "sieg", "the sender is never told which phrase")
	assert.Empty(t, f.history(t, f.ada))
	assert.Empty(t, f.steps.seen)
}

func TestOnlyAGuestWithASeatInTheRoomPosts(t *testing.T) {
	f := setup(t)

	_, err := f.send(t, f.cyd, "hello")
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))

	_, err = f.service.SendMessage(t.Context(), as(f.ada, &chatv1.SendMessageRequest{
		MatchId: uuid.NewString(), Text: "hello",
	}))
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))

	_, err = f.send(t, uuid.NewString(), "hello")
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}

func TestAnyGuestReportsAMessageKept(t *testing.T) {
	f := setup(t)
	posted, err := f.send(t, f.ada, "you are bad")
	require.NoError(t, err)

	_, err = f.service.ReportMessage(t.Context(), as(f.cyd, &chatv1.ReportMessageRequest{MessageId: posted.GetId()}))
	require.NoError(t, err)

	_, err = f.service.ReportMessage(t.Context(), as(f.cyd, &chatv1.ReportMessageRequest{MessageId: uuid.NewString()}))
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
}

package postgres_room_store_test

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms/postgres_room_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms/usecases/change_writer_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms/usecases/close_room_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms/usecases/forget_writers_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms/usecases/open_room_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada = messages.AccountIDOf("00000000-0000-0000-0000-00000000000a")
	bob = messages.AccountIDOf("00000000-0000-0000-0000-00000000000b")
)

func TestAKickHeardBeforeItsJoinKeepsThePlayerOutOfTheRoom(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "chat", migrations.FS)
	store := postgres_room_store.New(db)
	writers := change_writer_usecase.New(db, store, &heard{})
	room := messages.ClashRoom(uuid.New())
	flagless := messages.NewRooms(messages.FakeFlags{}, store)
	change := func(account messages.AccountID, apply func(rooms.Writer) (rooms.Writer, bool)) {
		require.NoError(t, writers.Execute(t.Context(), change_writer_usecase.In{
			Room: room, Kind: rooms.KindClash, Account: account, Change: apply,
		}))
	}

	change(bob, change_writer_usecase.Stop(4, true))
	change(bob, change_writer_usecase.Allow(2))
	change(ada, change_writer_usecase.Allow(1))
	require.NoError(t, open_room_usecase.New(store).Execute(t.Context(), room, rooms.KindClash))

	require.ErrorIs(t, flagless.SpeakError(t.Context(), bob, room), messages.ErrNotWriter)
	require.NoError(t, flagless.SpeakError(t.Context(), ada, room), "a writer's fact before the room's opens it")

	require.NoError(t, close_room_usecase.New(store, &heard{}).Execute(t.Context(), room, rooms.KindClash))
	require.NoError(t, open_room_usecase.New(store).Execute(t.Context(), room, rooms.KindClash))
	change(ada, change_writer_usecase.Allow(9))
	require.ErrorIs(t, flagless.SpeakError(t.Context(), ada, room), messages.ErrRoomClosed, "a closed room never opens again")
	access, err := flagless.Access(t.Context(), ada, room)
	require.NoError(t, err)
	assert.Equal(t, messages.Access{Closed: true}, access)
}

func TestNobodyWritesInARoomNobodyOpened(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "chat", migrations.FS)
	flagless := messages.NewRooms(messages.FakeFlags{}, postgres_room_store.New(db))

	access, err := flagless.Access(t.Context(), ada, messages.ClashRoom(uuid.New()))
	require.NoError(t, err)
	assert.Equal(t, messages.Access{}, access)
}

func TestTwoFirstFactsAboutAWriterAtOnceKeepTheNewer(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "chat", migrations.FS)
	store := postgres_room_store.New(db)
	writers := change_writer_usecase.New(db, store, &heard{})
	flagless := messages.NewRooms(messages.FakeFlags{}, store)

	for range 40 {
		room := messages.ClashRoom(uuid.New())
		require.NoError(t, open_room_usecase.New(store).Execute(t.Context(), room, rooms.KindClash))
		var wg sync.WaitGroup
		for _, apply := range []func(rooms.Writer) (rooms.Writer, bool){
			change_writer_usecase.Stop(5, false), change_writer_usecase.Allow(3),
		} {
			wg.Go(func() {
				assert.NoError(t, writers.Execute(t.Context(), change_writer_usecase.In{
					Room: room, Kind: rooms.KindClash, Account: ada, Change: apply,
				}))
			})
		}
		wg.Wait()
		require.ErrorIs(t, flagless.SpeakError(t.Context(), ada, room), messages.ErrNotWriter)
	}
}

func TestAForgottenAccountLeavesNoWriterRow(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "chat", migrations.FS)
	store := postgres_room_store.New(db)
	writers := change_writer_usecase.New(db, store, &heard{})
	room := messages.ClashRoom(uuid.New())
	for _, account := range []messages.AccountID{ada, bob} {
		require.NoError(t, writers.Execute(t.Context(), change_writer_usecase.In{
			Room: room, Kind: rooms.KindClash, Account: account, Change: change_writer_usecase.Allow(1),
		}))
	}

	require.NoError(t, forget_writers_usecase.New(store).Execute(t.Context(), ada))

	held, err := store.Held(t.Context(), room, ada)
	require.NoError(t, err)
	assert.Equal(t, rooms.Writer{}, held)
	held, err = store.Held(t.Context(), room, bob)
	require.NoError(t, err)
	assert.True(t, held.Writes)
}

func TestTheRetentionDeletesTheRoomsClosedBeforeItsCutoffAndKeepsTheOpenOnes(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "chat", migrations.FS)
	store := postgres_room_store.New(db)
	writers := change_writer_usecase.New(db, store, &heard{})
	flagless := messages.NewRooms(messages.FakeFlags{}, store)
	open, closed := messages.ClashRoom(uuid.New()), messages.ClashRoom(uuid.New())
	for _, room := range []messages.Room{open, closed} {
		require.NoError(t, writers.Execute(t.Context(), change_writer_usecase.In{
			Room: room, Kind: rooms.KindClash, Account: ada, Change: change_writer_usecase.Allow(1),
		}))
	}
	require.NoError(t, close_room_usecase.New(store, &heard{}).Execute(t.Context(), closed, rooms.KindClash))

	deleted, err := store.DeleteBefore(t.Context(), time.Now().Add(-time.Hour))
	require.NoError(t, err)
	assert.Zero(t, deleted, "a room closed after the cutoff stays")

	deleted, err = store.DeleteBefore(t.Context(), time.Now().Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	held, err := store.Held(t.Context(), closed, ada)
	require.NoError(t, err)
	assert.Equal(t, rooms.Writer{}, held)
	access, err := flagless.Access(t.Context(), ada, closed)
	require.NoError(t, err)
	assert.Equal(t, messages.Access{}, access)
	require.NoError(t, flagless.SpeakError(t.Context(), ada, open))
}

type heard struct {
	mu      sync.Mutex
	updates []feed.Update
}

func (h *heard) Publish(update feed.Update) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.updates = append(h.updates, update)
}

func (h *heard) accessOf(account messages.AccountID, room messages.Room) []messages.Access {
	h.mu.Lock()
	defer h.mu.Unlock()
	var seen []messages.Access
	for _, update := range h.updates {
		if access, ok := update.AccessOf(account, room); ok {
			seen = append(seen, access)
		}
	}
	return seen
}

func TestAWriterHearsEachChangeOfItsAccessOnceAndNothingForAStaleOrRepeatedFact(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "chat", migrations.FS)
	store := postgres_room_store.New(db)
	live := &heard{}
	writers := change_writer_usecase.New(db, store, live)
	room := messages.ClashRoom(uuid.New())
	change := func(account messages.AccountID, apply func(rooms.Writer) (rooms.Writer, bool)) {
		require.NoError(t, writers.Execute(t.Context(), change_writer_usecase.In{
			Room: room, Kind: rooms.KindClash, Account: account, Change: apply,
		}))
	}

	change(ada, change_writer_usecase.Allow(2))
	change(ada, change_writer_usecase.Allow(2))
	change(ada, change_writer_usecase.Stop(3, false))
	change(ada, change_writer_usecase.Allow(1))
	require.NoError(t, close_room_usecase.New(store, live).Execute(t.Context(), room, rooms.KindClash))
	change(ada, change_writer_usecase.Allow(9))

	assert.Equal(t, []messages.Access{{MayWrite: true}, {}, {Closed: true}, {Closed: true}}, live.accessOf(ada, room),
		"a writer's fact after the close still says closed")
	assert.Equal(t, []messages.Access{{Closed: true}}, live.accessOf(bob, room), "a close reaches every reader")
	assert.Empty(t, live.accessOf(ada, messages.ClashRoom(uuid.New())))
}

package log_rooms_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/log_rooms"
)

type fakeRooms struct {
	rooms.Executor

	err error
}

func (f fakeRooms) Join(id match.ID, _ match.Player, _ ground.Flag) (match.ID, error) {
	return id, f.err
}

func (f fakeRooms) Kick(match.ID, string, string) error {
	return f.err
}

func (f fakeRooms) Current(string) (match.ID, bool) {
	return match.ID{}, true
}

func logged(inner rooms.Executor) (*log_rooms.Logged, *bytes.Buffer) {
	var logs bytes.Buffer
	return log_rooms.New(inner, slog.New(slog.NewTextHandler(&logs, nil))), &logs
}

func TestACallThatChangesARoomIsLoggedWithItsRoomAndItsGuest(t *testing.T) {
	room := match.ID(uuid.New())
	l, logs := logged(fakeRooms{})

	_, err := l.Join(room, match.Player{Guest: "guest-1"}, "fr")
	require.NoError(t, err)

	assert.Contains(t, logs.String(), "level=INFO")
	assert.Contains(t, logs.String(), `msg="a guest joined a room"`)
	assert.Contains(t, logs.String(), "room="+room.String())
	assert.Contains(t, logs.String(), "guest=guest-1")
}

func TestARefusedCallIsLoggedWithItsReasonAndAnsweredAsItWas(t *testing.T) {
	room := match.ID(uuid.New())
	l, logs := logged(fakeRooms{err: rooms.ErrNotOwner})

	err := l.Kick(room, "guest-1", "guest-2")

	require.ErrorIs(t, err, rooms.ErrNotOwner)
	assert.Contains(t, logs.String(), "level=WARN")
	assert.Contains(t, logs.String(), `msg="refused to kick a guest"`)
	assert.Contains(t, logs.String(), "owner=guest-1")
	assert.Contains(t, logs.String(), "guest=guest-2")
	assert.Contains(t, logs.String(), rooms.ErrNotOwner.Error())
}

func TestAReadIsNotLogged(t *testing.T) {
	l, logs := logged(fakeRooms{})

	_, found := l.Current("guest-1")

	assert.True(t, found)
	assert.Empty(t, logs.String())
}

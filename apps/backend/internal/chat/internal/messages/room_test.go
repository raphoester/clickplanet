package messages_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

var brawl = uuid.MustParse("0193b0f2-0000-7000-8000-000000000001")

func roomOf(t *testing.T, flag string, clash string) messages.Room {
	t.Helper()
	room, err := messages.RoomOf(flag, clash)
	require.NoError(t, err)
	return room
}

func TestNoFlagOnTheWireIsTheChatEveryoneReads(t *testing.T) {
	assert.Equal(t, messages.World, roomOf(t, "", ""))
	assert.Equal(t, messages.FlagRoom("fr"), roomOf(t, "fr", ""))
	assert.Equal(t, messages.ClashRoom(brawl), roomOf(t, "", brawl.String()))
}

func TestACallNamesOneRoomAndAClashByItsUUID(t *testing.T) {
	_, err := messages.RoomOf("fr", brawl.String())
	require.ErrorIs(t, err, messages.ErrTwoRooms)
	_, err = messages.RoomOf("", "brawl")
	require.ErrorIs(t, err, messages.ErrNoClashRoom)
}

func TestAClashRoomIsNeverAFlagsOnTheWire(t *testing.T) {
	flag, clash := messages.ClashRoom(brawl).Wire()
	assert.Empty(t, flag)
	assert.Equal(t, brawl.String(), clash)
	flag, clash = messages.FlagRoom("fr").Wire()
	assert.Equal(t, "fr", flag)
	assert.Empty(t, clash)
	assert.False(t, messages.ClashRoom(brawl).ToldInWorld())
	assert.True(t, messages.FlagRoom("fr").ToldInWorld())
}

func TestAnyoneSignedInReadsAClashRoomWithNoQuestionAsked(t *testing.T) {
	rooms := messages.NewRooms(messages.FailingFlags{}, messages.FakeWriters{})

	require.NoError(t, rooms.EntryError(t.Context(), bob, messages.ClashRoom(brawl)))
	require.ErrorIs(t, rooms.EntryError(t.Context(), messages.NoAccount, messages.ClashRoom(brawl)), messages.ErrNoAccount)
}

func TestOnlyTheWritersOfAClashRoomWriteInIt(t *testing.T) {
	rooms := messages.NewRooms(messages.FailingFlags{}, messages.FakeWriters{ada: {messages.ClashRoom(brawl)}})

	require.NoError(t, rooms.SpeakError(t.Context(), ada, messages.ClashRoom(brawl)))
	require.ErrorIs(t, rooms.SpeakError(t.Context(), bob, messages.ClashRoom(brawl)), messages.ErrNotWriter)

	mayWrite, err := rooms.Access(t.Context(), ada, messages.ClashRoom(brawl))
	require.NoError(t, err)
	assert.Equal(t, messages.Access{MayWrite: true}, mayWrite)
	mayWrite, err = rooms.Access(t.Context(), bob, messages.ClashRoom(brawl))
	require.NoError(t, err)
	assert.Equal(t, messages.Access{}, mayWrite, "a reader who is no writer")
}

func TestAClosedClashRoomIsReadOnly(t *testing.T) {
	rooms := messages.NewRooms(messages.FailingFlags{}, messages.FakeClosedRooms{ada: {messages.ClashRoom(brawl)}})

	require.ErrorIs(t, rooms.SpeakError(t.Context(), ada, messages.ClashRoom(brawl)), messages.ErrRoomClosed)
	require.NoError(t, rooms.EntryError(t.Context(), ada, messages.ClashRoom(brawl)))
	mayWrite, err := rooms.Access(t.Context(), ada, messages.ClashRoom(brawl))
	require.NoError(t, err)
	assert.Equal(t, messages.Access{Closed: true}, mayWrite)
}

func TestEveryoneEntersTheChatEveryoneReadsWithNoQuestionAsked(t *testing.T) {
	rooms := messages.NewRooms(messages.FailingFlags{}, messages.FakeWriters{})

	require.NoError(t, rooms.EntryError(t.Context(), messages.NoAccount, messages.World))
	require.NoError(t, rooms.EntryError(t.Context(), ada, messages.World))
}

func TestOnlyTheAccountsThatPlayForAFlagEnterItsRoom(t *testing.T) {
	rooms := messages.NewRooms(messages.FakeFlags{ada: "fr", bob: "de"}, messages.FakeWriters{})

	require.NoError(t, rooms.EntryError(t.Context(), ada, messages.FlagRoom("fr")))
	require.ErrorIs(t, rooms.EntryError(t.Context(), bob, messages.FlagRoom("fr")), messages.ErrNotInRoom)
	require.ErrorIs(t, rooms.EntryError(t.Context(), messages.AccountID{15: 9}, messages.FlagRoom("fr")),
		messages.ErrNotInRoom, "an account that never pledged a flag")
	require.ErrorIs(t, rooms.EntryError(t.Context(), messages.NoAccount, messages.FlagRoom("fr")), messages.ErrNoAccount)
}

func TestAFlagNobodyCouldReadKeepsTheRoomShut(t *testing.T) {
	err := messages.NewRooms(messages.FailingFlags{}, messages.FakeWriters{}).EntryError(t.Context(), ada, messages.FlagRoom("fr"))

	require.ErrorIs(t, err, messages.ErrFlagsDown)
	assert.NotErrorIs(t, err, messages.ErrNotInRoom)
}

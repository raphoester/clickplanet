package messages_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	draftedAt = time.Date(2026, 10, 7, 12, 0, 0, 0, time.UTC)
	ada       = messages.AccountID{15: 1}
)

type failingIDs struct{}

func (failingIDs) NewID() (messages.MessageID, error) { return "", errors.New("no entropy") }

func drafts(ids messages.IDProvider) messages.Drafts {
	return messages.NewDrafts(ids, cptime.NewFixedClock(draftedAt), limits, cpflags.Codes{},
		messages.NewRooms(messages.FakeFlags{ada: "fr"}, messages.FakeWriters{}))
}

func TestAnActiveFlagSignsEveryPostAndIsTheOnlyRoomAvailable(t *testing.T) {
	flags := messages.FakeFlags{ada: "fr"}
	rooms := messages.NewRooms(flags, messages.FakeWriters{})
	writer := messages.NewDrafts(&messages.SequentialIDs{}, cptime.NewFixedClock(draftedAt), limits, cpflags.Codes{}, rooms)
	post := func(room messages.Room, asked string) (string, error) {
		msg, err := writer.Draft(t.Context(), ada, room, asked, "hello", messages.Gif{})
		if err != nil {
			return "", fmt.Errorf("draft: %w", err)
		}
		return msg.TakeSnapshot().Country, nil
	}
	_, err := post(messages.World, "void")
	require.ErrorIs(t, err, messages.ErrInvalidMessage)
	flags[ada] = "void"
	require.ErrorIs(t, rooms.EntryError(t.Context(), ada, messages.FlagRoom("fr")), messages.ErrNotInRoom)
	_, err = post(messages.FlagRoom("fr"), "fr")
	require.ErrorIs(t, err, messages.ErrNotInRoom)
	for _, room := range []messages.Room{messages.World, messages.FlagRoom("void")} {
		for _, code := range []string{"fr", "void"} {
			got, err := post(room, code)
			require.NoError(t, err)
			require.Equal(t, "void", got)
		}
	}
	flags[ada] = "fr"
	require.ErrorIs(t, rooms.EntryError(t.Context(), ada, messages.FlagRoom("void")), messages.ErrNotInRoom)
	flag, err := post(messages.FlagRoom("fr"), "fr")
	require.NoError(t, err)
	require.Equal(t, "fr", flag)
}

func TestADraftIsCleanedAndStampedWithAnIDAndTheTime(t *testing.T) {
	message, err := drafts(&messages.SequentialIDs{}).Draft(t.Context(), ada, messages.World, "fr", "  hello\tplanet  ", messages.Gif{})

	require.NoError(t, err)
	assert.Equal(t,
		messages.Snapshot{
			ID: "00000000-0000-0000-0000-000000000001", SentAt: draftedAt, Account: ada, Room: messages.World, Country: "fr",
			Text: "hello planet",
		},
		message.TakeSnapshot())
}

func TestADraftWithNoIDFails(t *testing.T) {
	_, err := drafts(failingIDs{}).Draft(t.Context(), ada, messages.World, "fr", "hello", messages.Gif{})

	require.Error(t, err)
	assert.NotErrorIs(t, err, messages.ErrInvalidMessage)
}

var dancing = messages.Gif{URL: "https://static.klipy.com/ii/935d7ab9/14/af/SE72470w.webp", Width: 220, Height: 220}

func TestADraftWithAGifAndATextIsRefused(t *testing.T) {
	_, err := drafts(&messages.SequentialIDs{}).Draft(t.Context(), ada, messages.World, "fr", "look", dancing)

	require.ErrorIs(t, err, messages.ErrInvalidMessage)
}

func TestAGifFromAnywhereButKlipyIsRefused(t *testing.T) {
	for name, address := range map[string]string{
		"another host":       "https://evil.example/a.webp",
		"a host ending like": "https://static.klipy.com.evil.example/a.webp",
		"plain http":         "http://static.klipy.com/a.webp",
		"a user name":        "https://static.klipy.com@evil.example/a.webp",
		"a port":             "https://static.klipy.com:8443/a.webp",
		"no address":         "javascript:alert(1)",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := drafts(&messages.SequentialIDs{}).Draft(t.Context(), ada, messages.World, "fr", "",
				messages.Gif{URL: address, Width: 220, Height: 220})

			require.ErrorIs(t, err, messages.ErrInvalidMessage)
		})
	}
}

func TestAGifOfNoSizeOrAHugeOneIsRefused(t *testing.T) {
	for name, size := range map[string][2]uint32{"no width": {0, 220}, "no height": {220, 0}, "huge": {220, 5000}} {
		t.Run(name, func(t *testing.T) {
			gif := dancing
			gif.Width, gif.Height = size[0], size[1]

			_, err := drafts(&messages.SequentialIDs{}).Draft(t.Context(), ada, messages.World, "fr", "", gif)

			require.ErrorIs(t, err, messages.ErrInvalidMessage)
		})
	}
}

func TestTheRoomOfAFlagClosedIsReadAndNotWritten(t *testing.T) {
	const rennes = "r-k3p9x2ma0b"
	rooms := messages.NewRooms(messages.FakeClosedFlags{ada: rennes}, messages.FakeWriters{})
	drafts := messages.NewDrafts(&messages.SequentialIDs{}, cptime.NewFixedClock(draftedAt), limits, cpflags.Codes{}, rooms)

	_, err := drafts.Draft(t.Context(), ada, messages.FlagRoom(rennes), rennes, "kenavo", messages.Gif{})
	require.ErrorIs(t, err, messages.ErrRoomClosed)

	require.NoError(t, rooms.EntryError(t.Context(), ada, messages.FlagRoom(rennes)), "its history is still read")
	_, err = drafts.Draft(t.Context(), ada, messages.World, rennes, "kenavo", messages.Gif{})
	require.NoError(t, err, "the world is no flag's room")
}

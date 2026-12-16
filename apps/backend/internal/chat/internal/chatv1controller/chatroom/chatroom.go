package chatroom

import (
	"errors"
	"fmt"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
)

var errNoAccount = errors.New("a writer is named by an account's UUID")

// Of reads the room another module names: its kind says how its id keys it.
func Of(kind chatv1.RoomKind, id string) (messages.Room, rooms.Kind, error) {
	switch kind {
	case chatv1.RoomKind_ROOM_KIND_CLASH:
		room, err := messages.RoomOf("", id)
		if err != nil {
			return "", "", err //nolint:wrapcheck // the sentinel says what is wrong.
		}
		return room, rooms.KindClash, nil
	case chatv1.RoomKind_ROOM_KIND_UNSPECIFIED:
	}
	return "", "", fmt.Errorf("%w: %v", rooms.ErrUnknownKind, kind)
}

func AccountOf(id string) (messages.AccountID, error) {
	account := messages.AccountIDOf(id)
	if account == messages.NoAccount {
		return messages.NoAccount, fmt.Errorf("%w: %q", errNoAccount, id)
	}
	return account, nil
}

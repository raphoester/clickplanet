package close_room_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
)

type Store interface {
	Close(ctx context.Context, room messages.Room, kind rooms.Kind) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store Store
}

func (u *UseCase) Execute(ctx context.Context, room messages.Room, kind rooms.Kind) error {
	return u.store.Close(ctx, room, kind) //nolint:wrapcheck // the store names the room.
}

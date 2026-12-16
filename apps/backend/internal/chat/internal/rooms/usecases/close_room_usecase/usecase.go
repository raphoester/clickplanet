package close_room_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
)

type Store interface {
	Close(ctx context.Context, room messages.Room, kind rooms.Kind) error
}

type Publisher interface {
	Publish(update feed.Update)
}

func New(store Store, publisher Publisher) *UseCase {
	return &UseCase{store: store, publisher: publisher}
}

type UseCase struct {
	store     Store
	publisher Publisher
}

func (u *UseCase) Execute(ctx context.Context, room messages.Room, kind rooms.Kind) error {
	if err := u.store.Close(ctx, room, kind); err != nil {
		return err //nolint:wrapcheck // the store names the room.
	}
	u.publisher.Publish(feed.RoomClosed(room))
	return nil
}

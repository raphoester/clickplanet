package change_writer_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Store interface {
	Open(ctx context.Context, room messages.Room, kind rooms.Kind) error
	Held(ctx context.Context, room messages.Room, account messages.AccountID) (rooms.Writer, error)
	Keep(ctx context.Context, room messages.Room, account messages.AccountID, writer rooms.Writer) error
}

// In is one fact about a writer of a room: Change applies it, and says whether it changed anything.
type In struct {
	Room    messages.Room
	Kind    rooms.Kind
	Account messages.AccountID
	Change  func(rooms.Writer) (rooms.Writer, bool)
}

func Allow(version uint64) func(rooms.Writer) (rooms.Writer, bool) {
	return func(w rooms.Writer) (rooms.Writer, bool) { return w.Allow(version) }
}

func Stop(version uint64, final bool) func(rooms.Writer) (rooms.Writer, bool) {
	return func(w rooms.Writer) (rooms.Writer, bool) { return w.Stop(version, final) }
}

func New(db cppg.Conn, store Store) *UseCase {
	return &UseCase{db: db, store: store}
}

type UseCase struct {
	db    cppg.Conn
	store Store
}

// Execute opens a room nobody opened yet: a writer's fact may come before the room's.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	return u.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the store names what failed.
		if err := u.store.Open(ctx, in.Room, in.Kind); err != nil {
			return err //nolint:wrapcheck // the store names the room.
		}
		held, err := u.store.Held(ctx, in.Room, in.Account)
		if err != nil {
			return err //nolint:wrapcheck // the store names the room.
		}
		changed, ok := in.Change(held)
		if !ok {
			return nil
		}
		return u.store.Keep(ctx, in.Room, in.Account, changed) //nolint:wrapcheck // the store names the room.
	})
}

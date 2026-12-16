package change_writer_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Store interface {
	Open(ctx context.Context, room messages.Room, kind rooms.Kind) error
	Held(ctx context.Context, room messages.Room, account messages.AccountID) (rooms.Writer, error)
	Keep(ctx context.Context, room messages.Room, account messages.AccountID, writer rooms.Writer) error
	Writer(ctx context.Context, room messages.Room, account messages.AccountID) (messages.Writer, error)
}

type Publisher interface {
	Publish(update feed.Update)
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

func New(db cppg.Conn, store Store, publisher Publisher) *UseCase {
	return &UseCase{db: db, store: store, publisher: publisher}
}

type UseCase struct {
	db        cppg.Conn
	store     Store
	publisher Publisher
}

// Execute opens a room nobody opened yet: a writer's fact may come before the room's.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	var now messages.Writer
	changed := false
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		if err := u.store.Open(ctx, in.Room, in.Kind); err != nil {
			return err //nolint:wrapcheck // the store names the room.
		}
		held, err := u.store.Held(ctx, in.Room, in.Account)
		if err != nil {
			return err //nolint:wrapcheck // the store names the room.
		}
		next, ok := in.Change(held)
		if !ok {
			return nil
		}
		if err := u.store.Keep(ctx, in.Room, in.Account, next); err != nil {
			return err //nolint:wrapcheck // the store names the room.
		}
		now, err = u.store.Writer(ctx, in.Room, in.Account)
		changed = true
		return err //nolint:wrapcheck // the store names the room.
	}); err != nil {
		return err //nolint:wrapcheck // the store names what failed.
	}
	if changed {
		u.publisher.Publish(feed.WriterChanged(in.Account, in.Room,
			messages.Access{MayWrite: now.Writes && !now.Closed, Closed: now.Closed}))
	}
	return nil
}

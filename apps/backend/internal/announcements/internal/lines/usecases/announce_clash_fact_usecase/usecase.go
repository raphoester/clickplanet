package announce_clash_fact_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
)

type Names interface {
	Name(ctx context.Context, account lines.AccountID) (string, error)
}

type Poster interface {
	Post(ctx context.Context, line lines.Line) error
}

type Rooms interface {
	Open(ctx context.Context, clash string) error
	Allow(ctx context.Context, clash string, account lines.AccountID, version uint64) error
	Stop(ctx context.Context, clash string, account lines.AccountID, version uint64, final bool) error
	Close(ctx context.Context, clash string) error
}

// In is a fact of a clash's room: Room changes its writers first, then Fact writes its line with Account's name.
type In struct {
	Account lines.AccountID
	Room    func(ctx context.Context, rooms Rooms) error
	Fact    func(name string) lines.ClashFact
	At      time.Time
}

func New(names Names, poster Poster, rooms Rooms) *UseCase {
	return &UseCase{names: names, poster: poster, rooms: rooms}
}

type UseCase struct {
	names  Names
	poster Poster
	rooms  Rooms
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	if in.Room != nil {
		if err := in.Room(ctx, u.rooms); err != nil {
			return fmt.Errorf("failed to tell the chat who writes in a clash's room: %w", err)
		}
	}
	if in.Fact == nil {
		return nil
	}

	var name string
	if in.Account != lines.NoAccount {
		var err error
		if name, err = u.names.Name(ctx, in.Account); err != nil {
			return fmt.Errorf("failed to name the player a clash's room tells of: %w", err)
		}
	}

	line, err := in.Fact(name).Line(in.At)
	if err != nil {
		return fmt.Errorf("cannot tell the clash's room: %w", err)
	}

	return u.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

package announce_bomb_usecase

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

type In struct {
	Position uint64
	Account  lines.AccountID
	Country  string
	Ground   string
	Landmass uint32
	Tile     uint32
	Cleared  uint32
	Grounds  []string
	Fish     uint64
	At       time.Time
}

func New(names Names, poster Poster) *UseCase {
	return &UseCase{names: names, poster: poster}
}

type UseCase struct {
	names  Names
	poster Poster
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	name, err := u.names.Name(ctx, in.Account)
	if err != nil {
		return fmt.Errorf("failed to name the bomb's dropper: %w", err)
	}

	told, err := lines.BombOf(in.Position, name, in.Country, in.Ground, in.Landmass, in.Tile,
		in.Cleared, in.Grounds, in.Fish).Lines(in.At)
	if err != nil {
		return fmt.Errorf("cannot announce the bomb: %w", err)
	}

	for _, line := range told {
		if err := u.poster.Post(ctx, line); err != nil {
			return err //nolint:wrapcheck // the poster named it.
		}
	}
	return nil
}

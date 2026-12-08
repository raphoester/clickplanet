package announce_move_usecase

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
	Tiles    uint32
	At       time.Time
}

func New(names Names, poster Poster) *UseCase {
	return &UseCase{names: names, poster: poster}
}

type UseCase struct {
	names  Names
	poster Poster
}

// Execute tells the world of a move under the name its player has now.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	name, err := u.names.Name(ctx, in.Account)
	if err != nil {
		return fmt.Errorf("failed to name the player who moved: %w", err)
	}

	line, err := lines.MoveOf(in.Position, name, in.Country, in.Tiles).Line(in.At)
	if err != nil {
		return fmt.Errorf("cannot announce the move: %w", err)
	}

	return u.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

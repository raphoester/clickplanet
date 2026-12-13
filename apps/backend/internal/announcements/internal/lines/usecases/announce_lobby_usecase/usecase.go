package announce_lobby_usecase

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
	Lobby     string
	Organiser lines.AccountID
	Country   string
	Board     string
	Province  uint32
	Count     uint32
	At        time.Time
}

func New(names Names, poster Poster) *UseCase {
	return &UseCase{names: names, poster: poster}
}

type UseCase struct {
	names  Names
	poster Poster
}

// Execute tells the world of a lobby opened, under the name its organiser has now.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	name, err := u.names.Name(ctx, in.Organiser)
	if err != nil {
		return fmt.Errorf("failed to name the player who opened a lobby: %w", err)
	}

	line, err := lines.LobbyOf(in.Lobby, name, in.Country, in.Board, in.Province, in.Count).Line(in.At)
	if err != nil {
		return fmt.Errorf("cannot announce the lobby: %w", err)
	}

	return u.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

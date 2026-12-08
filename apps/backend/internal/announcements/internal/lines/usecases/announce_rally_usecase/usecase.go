package announce_rally_usecase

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
	Rally    lines.RallyID
	Account  lines.AccountID
	Country  string
	Ground   string
	Landmass uint32
	At       time.Time
}

func New(names Names, poster Poster) *UseCase {
	return &UseCase{names: names, poster: poster}
}

type UseCase struct {
	names  Names
	poster Poster
}

// Execute tells the flag's room of a rally under the name its caller has now.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	name, err := u.names.Name(ctx, in.Account)
	if err != nil {
		return fmt.Errorf("failed to name the rally's caller: %w", err)
	}

	line, err := lines.RallyOf(in.Rally, name, in.Country, in.Ground, in.Landmass).Line(in.At)
	if err != nil {
		return fmt.Errorf("cannot announce the rally: %w", err)
	}

	return u.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

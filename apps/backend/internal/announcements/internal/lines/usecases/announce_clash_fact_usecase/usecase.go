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

// In is a fact of a clash's room. Fact writes it with the name of Account, or with none when it names nobody.
type In struct {
	Account lines.AccountID
	Fact    func(name string) lines.ClashFact
	At      time.Time
}

func New(names Names, poster Poster) *UseCase {
	return &UseCase{names: names, poster: poster}
}

type UseCase struct {
	names  Names
	poster Poster
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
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

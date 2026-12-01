package announce_champion_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
)

type Results interface {
	Table(ctx context.Context, book lines.BookID) ([]lines.Place, error)
}

type Poster interface {
	Post(ctx context.Context, line lines.Line) error
}

type In struct {
	Season uint32
	Book   lines.BookID
	At     time.Time
}

func New(results Results, poster Poster) *UseCase {
	return &UseCase{results: results, poster: poster}
}

type UseCase struct {
	results Results
	poster  Poster
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	table, err := u.results.Table(ctx, in.Book)
	if err != nil {
		return fmt.Errorf("failed to read the table of book %q: %w", in.Book, err)
	}

	champion := lines.ChampionOf(in.Season, table)
	if !champion.Crowned() {
		return nil
	}

	line, err := champion.Line(in.At)
	if err != nil {
		return fmt.Errorf("cannot announce the champion of season %d: %w", in.Season, err)
	}

	return u.poster.Post(ctx, line)
}

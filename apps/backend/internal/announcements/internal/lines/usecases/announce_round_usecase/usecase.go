package announce_round_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
)

type Results interface {
	Round(ctx context.Context, round lines.RoundID) ([]lines.Place, error)
}

type Poster interface {
	Post(ctx context.Context, line lines.Line) error
}

type In struct {
	Round   lines.Round
	RoundID lines.RoundID
	At      time.Time
}

func New(results Results, poster Poster) *UseCase {
	return &UseCase{results: results, poster: poster}
}

type UseCase struct {
	results Results
	poster  Poster
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	places, err := u.results.Round(ctx, in.RoundID)
	if err != nil {
		return fmt.Errorf("failed to read the results of round %q: %w", in.RoundID, err)
	}

	line, err := in.Round.Placed(places).Line(in.At)
	if err != nil {
		return fmt.Errorf("cannot announce round %q: %w", in.RoundID, err)
	}

	return u.poster.Post(ctx, line)
}

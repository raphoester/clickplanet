package fortified_subscriber

import (
	"context"
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Poster interface {
	Post(ctx context.Context, line lines.Line) error
}

func New(poster Poster) Subscriber {
	return Subscriber{poster: poster}
}

type Subscriber struct {
	poster Poster
}

var _ cpredis.Handler[*planetv1.Fortified] = Subscriber{}

var errNoTime = errors.New("the fortify has no time")

func (s Subscriber) Handle(ctx context.Context, event *planetv1.Fortified) error {
	if err := event.GetFortifiedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}

	// A province of tiles is a count of its board's: as much ground is as newsworthy on any board.
	scale, err := cpboards.ScaleOf(event.GetBoard())
	if err != nil {
		return fmt.Errorf("failed to scale the fortify to its board: %w", err)
	}
	fortify := lines.FortifyOf(event.GetPosition(), event.GetCountry(), event.GetGround(), event.GetProvinceId(),
		event.GetLandmassId(), event.GetTiles(), scale)
	if !fortify.Newsworthy() {
		return nil
	}

	line, err := fortify.Line(event.GetFortifiedAt().AsTime())
	if err != nil {
		return err //nolint:wrapcheck // Line named it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

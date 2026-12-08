package flag_knocked_out_subscriber

import (
	"context"
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers"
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

var _ cpredis.Handler[*planetv1.FlagKnockedOut] = Subscriber{}

var errNoTime = errors.New("the knock-out has no time")

func (s Subscriber) Handle(ctx context.Context, event *planetv1.FlagKnockedOut) error {
	if err := event.GetKnockedOutAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}

	line, err := lines.KnockOutOf(event.GetPosition(), event.GetCountry(), event.GetBy()).
		Line(event.GetKnockedOutAt().AsTime())
	if err != nil {
		return err //nolint:wrapcheck // Line named it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

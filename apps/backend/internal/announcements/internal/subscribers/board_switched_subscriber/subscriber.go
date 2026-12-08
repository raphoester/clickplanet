package board_switched_subscriber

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

var _ cpredis.Handler[*planetv1.BoardSwitched] = Subscriber{}

var errNoTime = errors.New("the switch has no time")

// Handle announces the world's switch of board in the world chat, once: an arena plays the board its set names and is
// no switch.
func (s Subscriber) Handle(ctx context.Context, event *planetv1.BoardSwitched) error {
	if err := event.GetSwitchedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}
	if event.GetMap() != "world" {
		return nil
	}
	line, err := lines.SwitchOf(event.GetPosition(), event.GetFrom(), event.GetTo(), event.GetFromTiles(),
		event.GetToTiles()).Line(event.GetSwitchedAt().AsTime())
	if err != nil {
		return err //nolint:wrapcheck // Line named it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()
	return s.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

package clash_ended_subscriber

import (
	"context"
	"errors"
	"fmt"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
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

var _ cpredis.Handler[*clashesv1.ClashEnded] = Subscriber{}

var (
	errNoClash  = errors.New("the clash has no clash")
	errNoWinner = errors.New("the clash has no ranking")
	errNoTime   = errors.New("the clash has no time")
)

// A cancelled clash is told in its room alone.
func (s Subscriber) Handle(ctx context.Context, event *clashesv1.ClashEnded) error {
	if event.GetCancelReason() != clashesv1.CancelReason_CANCEL_REASON_UNSPECIFIED || event.GetTest() {
		return nil
	}
	if event.GetClashId() == "" {
		return errNoClash
	}
	if len(event.GetRanking()) == 0 {
		return errNoWinner
	}
	if err := event.GetEndedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}

	var tiles uint32
	for _, gift := range event.GetGifts() {
		tiles += gift.GetTiles()
	}
	line, err := lines.ClashEndedOf(event.GetClashId(), event.GetRanking()[0], event.GetBoard(), event.GetProvinceId(), tiles).
		Line(event.GetEndedAt().AsTime())
	if err != nil {
		return err //nolint:wrapcheck // Line named it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

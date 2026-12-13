package lobby_battle_ended_subscriber

import (
	"context"
	"errors"
	"fmt"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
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

var _ cpredis.Handler[*lobbiesv1.BattleEnded] = Subscriber{}

var (
	errNoLobby  = errors.New("the battle has no lobby")
	errNoWinner = errors.New("the battle has no ranking")
	errNoTime   = errors.New("the battle has no time")
)

func (s Subscriber) Handle(ctx context.Context, event *lobbiesv1.BattleEnded) error {
	if event.GetLobbyId() == "" {
		return errNoLobby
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
	line, err := lines.LobbyBattleOf(event.GetLobbyId(), event.GetRanking()[0], event.GetBoard(), event.GetProvinceId(), tiles).
		Line(event.GetEndedAt().AsTime())
	if err != nil {
		return err //nolint:wrapcheck // Line named it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

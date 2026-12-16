package log_minigame

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

func New(inner minigame.Minigame, kind string, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, kind: kind, logger: logger}
}

type Logged struct {
	inner  minigame.Minigame
	kind   string
	logger *slog.Logger
}

var _ minigame.Minigame = (*Logged)(nil)

func (l *Logged) Play(ctx context.Context, setup minigame.Setup) (minigame.Ranking, error) {
	countries := make([]string, len(setup.Teams))
	players := 0
	for k, team := range setup.Teams {
		countries[k] = string(team.Country)
		players += len(team.Players)
	}
	attrs := []any{
		slog.String("minigame", l.kind), slog.String("match", setup.Match.String()), slog.String("board", setup.Province.Board),
		slog.Int("province", int(setup.Province.ID)), slog.Any("countries", countries), slog.Int("players", players),
	}
	l.logger.Info("a minigame started", attrs...)
	setup.Ticks = &minigame.TickLateness{}
	ranking, err := l.inner.Play(ctx, setup)
	if err != nil {
		l.logger.Warn("a minigame did not end", append(attrs, slog.Any("error", err))...)
		return nil, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	order := make([]string, len(ranking))
	var lag []any
	for k, standing := range ranking {
		order[k] = string(standing.Country)
		for _, pilot := range standing.Lag {
			lag = append(lag, map[string]any{
				"country": string(standing.Country), "late": pilot.Late, "missed": pilot.Missed, "gap_ms": pilot.Gap.Milliseconds(),
			})
		}
	}
	l.logger.Info("a minigame ended", append(attrs, slog.Any("ranking", order), slog.Any("lag", lag),
		slog.Float64("tick_late_max_ms", float64(setup.Ticks.Max.Microseconds())/1000),
		slog.Int("ticks_late_over_10_ms", setup.Ticks.Over10))...)
	return ranking, nil
}

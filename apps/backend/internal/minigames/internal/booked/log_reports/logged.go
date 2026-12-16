package log_reports

import (
	"fmt"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

type Reports interface {
	Report(match minigame.MatchID, pilot minigame.AccountID, stats booked.MatchStats) (booked.Seat, error)
}

type Logged struct {
	inner  Reports
	logger *slog.Logger
}

func New(inner Reports, logger *slog.Logger) Logged {
	return Logged{inner: inner, logger: logger}
}

func (l Logged) Report(match minigame.MatchID, pilot minigame.AccountID, s booked.MatchStats) (booked.Seat, error) {
	seat, err := l.inner.Report(match, pilot, s)
	if err != nil {
		return booked.Seat{}, fmt.Errorf("match report refused: %w", err)
	}
	input := "mouse"
	if s.Touch {
		input = "touch"
	}
	l.logger.Info("a minigame pilot reported",
		slog.String("minigame", string(seat.Game)), slog.String("match", match.String()),
		slog.String("country", string(seat.Country)), slog.String("network_country", s.NetworkCountry),
		slog.String("input", input), slog.Float64("played_seconds", s.PlayedSeconds), slog.Float64("hidden_seconds", s.HiddenSeconds),
		slog.Int("rtt_p50_ms", int(s.RTTP50Ms)), slog.Int("rtt_p95_ms", int(s.RTTP95Ms)),
		slog.Int("tick_gap_p50_ms", int(s.TickGapP50Ms)), slog.Int("tick_gap_p95_ms", int(s.TickGapP95Ms)),
		slog.Int("tick_gap_max_ms", int(s.TickGapMaxMs)), slog.Int("tick_gaps_over_100_ms", int(s.TickGapsOver100Ms)),
		slog.Int("tick_gaps_over_250_ms", int(s.TickGapsOver250Ms)), slog.Int("corrections", int(s.Corrections)),
		slog.Int("knocks", int(s.Knocks)), slog.Float64("correction_p50_tiles", s.CorrectionP50Tiles),
		slog.Float64("correction_p95_tiles", s.CorrectionP95Tiles), slog.Float64("correction_max_tiles", s.CorrectionMaxTiles),
		slog.Float64("extrapolated_share", s.ExtrapolatedShare), slog.Float64("frozen_share", s.FrozenShare),
		slog.Int("fps_p50", int(s.FPSP50)), slog.Int("fps_p5", int(s.FPSP5)), slog.Int("frames_over_50_ms", int(s.FramesOver50Ms)))
	return seat, nil
}

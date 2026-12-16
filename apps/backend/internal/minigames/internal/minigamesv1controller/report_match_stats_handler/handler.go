package report_match_stats_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
)

type Reports interface {
	Report(match minigame.MatchID, pilot minigame.AccountID, stats booked.MatchStats) (booked.Seat, error)
}

type ReportMatchStatsHandler struct {
	reports Reports
}

func New(reports Reports) ReportMatchStatsHandler {
	return ReportMatchStatsHandler{reports: reports}
}

func (h ReportMatchStatsHandler) ReportMatchStats(
	ctx context.Context,
	req *connect.Request[minigamesv1.ReportMatchStatsRequest],
) (*connect.Response[minigamesv1.ReportMatchStatsResponse], error) {
	pilot, err := caller.PilotOf(ctx)
	if err != nil {
		return nil, fmt.Errorf("report match statistics: %w", err)
	}
	m := req.Msg
	match, err := minigame.MatchIDOf(m.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	_, err = h.reports.Report(match, pilot, booked.MatchStats{
		NetworkCountry: networkCountry(req.Header().Get("Cf-Ipcountry")),
		RTTP50Ms:       m.GetRttP50Ms(), RTTP95Ms: m.GetRttP95Ms(),
		TickGapP50Ms: m.GetTickGapP50Ms(), TickGapP95Ms: m.GetTickGapP95Ms(), TickGapMaxMs: m.GetTickGapMaxMs(),
		TickGapsOver100Ms: m.GetTickGapsOver_100Ms(), TickGapsOver250Ms: m.GetTickGapsOver_250Ms(),
		Knocks: m.GetKnocks(), CorrectionP50Tiles: m.GetCorrectionP50Tiles(),
		Corrections: m.GetCorrections(), CorrectionP95Tiles: m.GetCorrectionP95Tiles(), CorrectionMaxTiles: m.GetCorrectionMaxTiles(),
		ExtrapolatedShare: m.GetExtrapolatedShare(), FrozenShare: m.GetFrozenShare(),
		FPSP50: m.GetFpsP50(), FPSP5: m.GetFpsP5(), FramesOver50Ms: m.GetFramesOver_50Ms(),
		PlayedSeconds: m.GetPlayedSeconds(), HiddenSeconds: m.GetHiddenSeconds(), Touch: m.GetTouch(),
	})
	if errors.Is(err, booked.ErrInvalidStats) {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&minigamesv1.ReportMatchStatsResponse{}), nil
}

func networkCountry(code string) string {
	if len(code) != 2 || code == "XX" {
		return ""
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return ""
		}
	}
	return code
}

package report_match_stats_handler_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked/log_reports"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/report_match_stats_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type reports struct {
	match minigame.MatchID
	pilot minigame.AccountID
	stats booked.MatchStats
	err   error
}

func (r *reports) Report(match minigame.MatchID, pilot minigame.AccountID, stats booked.MatchStats) (booked.Seat, error) {
	r.match, r.pilot, r.stats = match, pilot, stats
	return booked.Seat{Game: records.Flags, Country: "fr"}, r.err
}

func TestTheReportNamesOnlyTheMatchFlagGameAndNetworkCountry(t *testing.T) {
	id, pilot := minigame.NewMatchID(), minigame.AccountID{15: 1}
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), pilot.String()))
	got := &reports{}
	var output bytes.Buffer
	handler := report_match_stats_handler.New(log_reports.New(got, slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{}))))
	req := connect.NewRequest(&minigamesv1.ReportMatchStatsRequest{
		MatchId: id.String(), RttP50Ms: 120, RttP95Ms: 250,
		TickGapP50Ms: 33, TickGapP95Ms: 43, TickGapMaxMs: 301, TickGapsOver_100Ms: 3, TickGapsOver_250Ms: 1,
		Knocks: 7, CorrectionP50Tiles: 0.05,
		Corrections: 8, CorrectionP95Tiles: 0.1, CorrectionMaxTiles: 0.2, ExtrapolatedShare: 0.02, FrozenShare: 0.01,
		FpsP50: 60, FpsP5: 30, FramesOver_50Ms: 6, PlayedSeconds: 120, HiddenSeconds: 4, Touch: true,
	})
	req.Header().Set("Cf-Ipcountry", "BR")
	req.Header().Set("Cf-Connecting-IP", "203.0.113.1")
	_, err := handler.ReportMatchStats(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, pilot, got.pilot)
	assert.Equal(t, id, got.match)
	assert.Equal(t, booked.MatchStats{
		NetworkCountry: "BR", RTTP50Ms: 120, RTTP95Ms: 250,
		TickGapP50Ms: 33, TickGapP95Ms: 43, TickGapMaxMs: 301, TickGapsOver100Ms: 3, TickGapsOver250Ms: 1,
		Knocks: 7, CorrectionP50Tiles: 0.05,
		Corrections: 8, CorrectionP95Tiles: 0.1, CorrectionMaxTiles: 0.2, ExtrapolatedShare: 0.02, FrozenShare: 0.01,
		FPSP50: 60, FPSP5: 30, FramesOver50Ms: 6, PlayedSeconds: 120, HiddenSeconds: 4, Touch: true,
	}, got.stats)
	line := output.String()
	assert.Equal(t, 1, strings.Count(line, "\n"))
	assert.Contains(t, line, "minigame=flags match="+id.String()+" country=fr network_country=BR input=touch")
	assert.Contains(t, line, "tick_gaps_over_250_ms=1")
	assert.Contains(t, line, "knocks=7 correction_p50_tiles=0.05")
	assert.NotContains(t, line, pilot.String())
	assert.NotContains(t, line, "203.0.113.1")
	for _, value := range []string{"XX", "T1", "fr", "203.0.113.1", "Name", ""} {
		req.Header().Set("Cf-Ipcountry", value)
		_, err = handler.ReportMatchStats(ctx, req)
		require.NoError(t, err)
		assert.Empty(t, got.stats.NetworkCountry)
	}
}

func TestRefusedReportsAreSilent(t *testing.T) {
	guest := cpctx.AddAccountToContext(t.Context(), minigame.AccountID{15: 1}.String())
	pilot := cpctx.AddLinkedToContext(guest)
	got := &reports{}
	var output bytes.Buffer
	handler := report_match_stats_handler.New(log_reports.New(got, slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{}))))
	req := connect.NewRequest(&minigamesv1.ReportMatchStatsRequest{})
	_, err := handler.ReportMatchStats(t.Context(), req)
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	_, err = handler.ReportMatchStats(guest, req)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = handler.ReportMatchStats(pilot, req)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	req.Msg.MatchId = minigame.NewMatchID().String()
	got.err = booked.ErrInvalidStats
	_, err = handler.ReportMatchStats(pilot, req)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	got.err = booked.ErrNoReport
	_, err = handler.ReportMatchStats(pilot, req)
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	assert.Empty(t, output.String())
}

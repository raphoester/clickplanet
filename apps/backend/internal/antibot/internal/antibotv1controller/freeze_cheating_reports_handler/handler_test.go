package freeze_cheating_reports_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/freeze_cheating_reports_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_reports_usecase"
)

type fakeFreezer struct {
	got []freeze_case_usecase.In
}

func (f *fakeFreezer) Execute(_ context.Context, in freeze_case_usecase.In) (freeze_case_usecase.Out, error) {
	f.got = append(f.got, in)
	if len(f.got) == 1 {
		return freeze_case_usecase.Out{Outcome: freeze_case_usecase.AlreadyFrozen}, nil
	}
	if in.DryRun {
		return freeze_case_usecase.Out{Outcome: freeze_case_usecase.WouldFreeze, Accounts: 2, Takes: 7}, nil
	}
	return freeze_case_usecase.Out{Outcome: freeze_case_usecase.Frozen, Accounts: 2, Takes: 7}, nil
}

func reportOf(id string) *antibotv1.ReportToFreeze {
	return &antibotv1.ReportToFreeze{
		ReportId:          id,
		ReporterAccountId: "00000000-0000-4000-8000-00000000000c",
		ReportedAccountId: "00000000-0000-4000-8000-00000000000a",
		Text:              "a bot",
		ReportedAt:        timestamppb.New(time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)),
	}
}

func handlerOf(freezer *fakeFreezer) freeze_cheating_reports_handler.FreezeCheatingReportsHandler {
	return freeze_cheating_reports_handler.New(freeze_reports_usecase.New(freezer))
}

func TestTheBackfillFreezesEachReportAsTheBackfill(t *testing.T) {
	freezer := &fakeFreezer{}

	res, err := handlerOf(freezer).FreezeCheatingReports(t.Context(), connect.NewRequest(&antibotv1.FreezeCheatingReportsRequest{
		Reports: []*antibotv1.ReportToFreeze{
			reportOf("00000000-0000-4000-8000-0000000000f1"), reportOf("00000000-0000-4000-8000-0000000000f2"),
		},
	}))

	require.NoError(t, err)
	require.Len(t, freezer.got, 2)
	for _, in := range freezer.got {
		assert.Equal(t, cheating_cases.Backfill, in.Capture)
	}
	require.Len(t, res.Msg.GetReports(), 2)
	assert.Equal(t, antibotv1.FreezeOutcome_FREEZE_OUTCOME_ALREADY_FROZEN, res.Msg.GetReports()[0].GetOutcome())
	assert.Equal(t, "00000000-0000-4000-8000-0000000000f2", res.Msg.GetReports()[1].GetReportId())
	assert.Equal(t, antibotv1.FreezeOutcome_FREEZE_OUTCOME_FROZEN, res.Msg.GetReports()[1].GetOutcome())
	assert.Equal(t, uint32(7), res.Msg.GetReports()[1].GetTakes())
}

func TestADryRunSaysWhatItWouldFreeze(t *testing.T) {
	freezer := &fakeFreezer{}

	res, err := handlerOf(freezer).FreezeCheatingReports(t.Context(), connect.NewRequest(&antibotv1.FreezeCheatingReportsRequest{
		Reports: []*antibotv1.ReportToFreeze{
			reportOf("00000000-0000-4000-8000-0000000000f1"), reportOf("00000000-0000-4000-8000-0000000000f2"),
		},
		DryRun: true,
	}))

	require.NoError(t, err)
	assert.True(t, freezer.got[1].DryRun)
	assert.Equal(t, antibotv1.FreezeOutcome_FREEZE_OUTCOME_WOULD_FREEZE, res.Msg.GetReports()[1].GetOutcome())
}

func TestABadReportRefusesTheWholeCall(t *testing.T) {
	freezer := &fakeFreezer{}
	bad := reportOf("00000000-0000-4000-8000-0000000000f2")
	bad.ReportedAt = nil

	_, err := handlerOf(freezer).FreezeCheatingReports(t.Context(), connect.NewRequest(&antibotv1.FreezeCheatingReportsRequest{
		Reports: []*antibotv1.ReportToFreeze{reportOf("00000000-0000-4000-8000-0000000000f1"), bad},
	}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, freezer.got)
}

func TestTooManyReportsAreRefused(t *testing.T) {
	freezer := &fakeFreezer{}
	reports := make([]*antibotv1.ReportToFreeze, freeze_reports_usecase.MaxReports+1)
	for i := range reports {
		reports[i] = reportOf("00000000-0000-4000-8000-0000000000f1")
	}

	_, err := handlerOf(freezer).FreezeCheatingReports(t.Context(), connect.NewRequest(&antibotv1.FreezeCheatingReportsRequest{
		Reports: reports,
	}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, freezer.got)
}

package player_reported_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/subscribers/player_reported_subscriber"
)

type advisor struct{ asked []cheating_cases.ReportID }

func (a *advisor) Advise(_ context.Context, id cheating_cases.ReportID) error {
	a.asked = append(a.asked, id)
	return nil
}

type fakeFreezer struct {
	got []freeze_case_usecase.In
}

func (f *fakeFreezer) Execute(_ context.Context, in freeze_case_usecase.In) (freeze_case_usecase.Out, error) {
	f.got = append(f.got, in)
	return freeze_case_usecase.Out{Outcome: freeze_case_usecase.Frozen}, nil
}

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func reportOf(reason supportv1.ReportReason) *supportv1.PlayerReported {
	return &supportv1.PlayerReported{
		ReportId:          "00000000-0000-4000-8000-0000000000f1",
		ReporterAccountId: "00000000-0000-4000-8000-00000000000c",
		ReportedAccountId: "00000000-0000-4000-8000-00000000000a",
		Reason:            reason,
		Text:              "a bot",
		ReportedAt:        timestamppb.New(at),
	}
}

func TestACheatingReportIsFrozenAsItComes(t *testing.T) {
	freezer := &fakeFreezer{}

	advice := &advisor{}
	require.NoError(t, player_reported_subscriber.New(freezer, advice).Handle(t.Context(),
		reportOf(supportv1.ReportReason_REPORT_REASON_CHEATING)))

	require.Len(t, freezer.got, 1)
	assert.Equal(t, []cheating_cases.ReportID{freezer.got[0].Report.ID}, advice.asked)
	assert.Equal(t, cheating_cases.AtReport, freezer.got[0].Capture)
	assert.False(t, freezer.got[0].DryRun)
	assert.Equal(t, "00000000-0000-4000-8000-00000000000a", freezer.got[0].Report.Reported.String())
	assert.Equal(t, "a bot", freezer.got[0].Report.Text)
	assert.Equal(t, at, freezer.got[0].Report.At)
}

func TestTheOtherReportsAreNotTheAntibots(t *testing.T) {
	freezer := &fakeFreezer{}
	subscriber := player_reported_subscriber.New(freezer, &advisor{})

	for _, reason := range []supportv1.ReportReason{
		supportv1.ReportReason_REPORT_REASON_CHAT_ABUSE, supportv1.ReportReason_REPORT_REASON_BAD_NAME,
		supportv1.ReportReason_REPORT_REASON_OTHER, supportv1.ReportReason_REPORT_REASON_UNSPECIFIED,
	} {
		require.NoError(t, subscriber.Handle(t.Context(), reportOf(reason)))
	}

	assert.Empty(t, freezer.got)
}

func TestAReasonTheAntibotDoesNotKnowIsRefused(t *testing.T) {
	err := player_reported_subscriber.New(&fakeFreezer{}, &advisor{}).Handle(t.Context(), reportOf(supportv1.ReportReason(99)))

	require.ErrorIs(t, err, player_reported_subscriber.ErrUnknownReason)
}

func TestACheatingReportWithNoReportedAccountIsRefused(t *testing.T) {
	event := reportOf(supportv1.ReportReason_REPORT_REASON_CHEATING)
	event.ReportedAccountId = ""

	err := player_reported_subscriber.New(&fakeFreezer{}, &advisor{}).Handle(t.Context(), event)

	require.ErrorIs(t, err, cheating_cases.ErrInvalidAccount)
}

package report_judged_subscriber_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/subscribers/report_judged_subscriber"
)

var (
	at     = time.Date(2026, 12, 11, 20, 0, 0, 0, time.UTC)
	first  = judgements.ReportID{15: 1}
	second = judgements.ReportID{15: 2}
)

type asking struct {
	asked []judgements.Closing
	err   error
}

func (a *asking) Close(_ context.Context, closing judgements.Closing) error {
	a.asked = append(a.asked, closing)
	return a.err
}

func acted() *chatv1.ReportJudged {
	return &chatv1.ReportJudged{
		ReportId: first.String(), Outcome: supportv1.ReportOutcome_REPORT_OUTCOME_ACTED,
		Comment: "Claude judge: offence 1 (chat): a slur; 1 message removed", JudgedAt: timestamppb.New(at),
	}
}

func dismissed() *chatv1.ReportJudged {
	return &chatv1.ReportJudged{
		ReportId: second.String(), Outcome: supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED,
		Comment: "Claude judge: no offence: banter", JudgedAt: timestamppb.New(at),
	}
}

func TestEachReportIsAskedOfSupportUnderItsIDWhateverTheOrderAndAgain(t *testing.T) {
	support := &asking{}
	subscriber := report_judged_subscriber.New(support)

	for _, event := range []*chatv1.ReportJudged{dismissed(), acted(), dismissed()} {
		require.NoError(t, subscriber.Handle(t.Context(), event))
	}

	actedOn := judgements.Closing{
		Report: first, Verdict: judgements.Acted, Comment: "Claude judge: offence 1 (chat): a slur; 1 message removed",
	}
	leftAlone := judgements.Closing{
		Report: second, Verdict: judgements.Dismissed, Comment: "Claude judge: no offence: banter",
	}
	assert.Equal(t, []judgements.Closing{leftAlone, actedOn, leftAlone}, support.asked,
		"asked again: support keeps one decision per report")
}

func TestARefusalForGoodIsAckedAndAnyOtherErrorTriedAgain(t *testing.T) {
	refusal := fmt.Errorf("%w: the report is no longer kept", judgements.ErrUnclosable)
	require.NoError(t, report_judged_subscriber.New(&asking{err: refusal}).Handle(t.Context(), acted()))

	cause := errors.New("support is down")
	require.ErrorIs(t, report_judged_subscriber.New(&asking{err: cause}).Handle(t.Context(), acted()), cause)
}

func TestAFactWithNoReportOrNoOutcomeIsRefusedBeforeTheCall(t *testing.T) {
	support := &asking{}
	subscriber := report_judged_subscriber.New(support)
	noReport, noOutcome := acted(), acted()
	noReport.ReportId = "nope"
	noOutcome.Outcome = supportv1.ReportOutcome_REPORT_OUTCOME_UNSPECIFIED

	require.ErrorIs(t, subscriber.Handle(t.Context(), noReport), judgements.ErrInvalidReport)
	require.ErrorIs(t, subscriber.Handle(t.Context(), noOutcome), judgements.ErrUnknownVerdict)
	assert.Empty(t, support.asked)
}

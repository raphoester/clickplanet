package report_judged_subscriber

import (
	"context"
	"errors"
	"fmt"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Reports interface {
	Close(ctx context.Context, closing judgements.Closing) error
}

func New(reports Reports) Subscriber {
	return Subscriber{reports: reports}
}

// The judge's fact is the call's to-do: acked once support answered, or refused it for good.
type Subscriber struct {
	reports Reports
}

var _ cpredis.Handler[*chatv1.ReportJudged] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *chatv1.ReportJudged) error {
	report, err := judgements.ReportIDOf(event.GetReportId())
	if err != nil {
		return err //nolint:wrapcheck // the sentinel says what is wrong.
	}
	verdict, err := verdictOf(event.GetOutcome())
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	err = s.reports.Close(ctx, judgements.Closing{DecisionID: moderation.DecisionID(event.GetDecisionId()), Report: report, Verdict: verdict, Comment: event.GetComment()})
	if errors.Is(err, judgements.ErrUnclosable) {
		return nil
	}
	return err //nolint:wrapcheck // the adapter named it.
}

func verdictOf(outcome supportv1.ReportOutcome) (judgements.Verdict, error) {
	switch outcome {
	case supportv1.ReportOutcome_REPORT_OUTCOME_ACTED:
		return judgements.Acted, nil
	case supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED:
		return judgements.Dismissed, nil
	case supportv1.ReportOutcome_REPORT_OUTCOME_UNSPECIFIED:
	}
	return 0, fmt.Errorf("%w: %s", judgements.ErrUnknownVerdict, outcome)
}

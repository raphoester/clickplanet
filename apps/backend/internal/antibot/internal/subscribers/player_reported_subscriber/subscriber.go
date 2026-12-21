package player_reported_subscriber

import (
	"context"
	"errors"
	"fmt"
	"time"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

const timeout = 2 * time.Minute

type Advisor interface {
	Advise(context.Context, cheating_cases.ReportID) error
}

func New(useCase freeze_case_usecase.Executor, advisor Advisor) Subscriber {
	return Subscriber{useCase: useCase, advisor: advisor}
}

// support.v1.PlayerReported, in the antibot's words: a report of cheating freezes its evidence; the others are the
// chat's and the operator's.
type Subscriber struct {
	advisor Advisor

	useCase freeze_case_usecase.Executor
}

var _ cpredis.Handler[*supportv1.PlayerReported] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *supportv1.PlayerReported) error {
	switch event.GetReason() {
	case supportv1.ReportReason_REPORT_REASON_CHEATING:
	case supportv1.ReportReason_REPORT_REASON_CHAT_ABUSE, supportv1.ReportReason_REPORT_REASON_BAD_NAME,
		supportv1.ReportReason_REPORT_REASON_OTHER, supportv1.ReportReason_REPORT_REASON_UNSPECIFIED:
		return nil
	default:
		return fmt.Errorf("%w: %v", ErrUnknownReason, event.GetReason())
	}

	report, err := cheating_cases.ReportOf(event.GetReportId(), event.GetReporterAccountId(), event.GetReportedAccountId(),
		event.GetText(), event.GetReportedAt())
	if err != nil {
		return err //nolint:wrapcheck // the sentinel says what is wrong.
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, err := s.useCase.Execute(ctx, freeze_case_usecase.In{Report: report, Capture: cheating_cases.AtReport})
	if err != nil {
		return fmt.Errorf("freeze report: %w", err)
	}
	if out.Outcome == freeze_case_usecase.Frozen || out.Outcome == freeze_case_usecase.AlreadyFrozen {
		if err := s.advisor.Advise(ctx, report.ID); err != nil {
			return fmt.Errorf("advise: %w", err)
		}
	}
	return nil
}

var ErrUnknownReason = errors.New("a report reason the antibot does not know")

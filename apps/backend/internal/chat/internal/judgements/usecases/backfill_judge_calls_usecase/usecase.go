package backfill_judge_calls_usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements/claude_judge"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type Judged interface {
	Judgements(ctx context.Context) ([]judgements.Judgement, error)
}

type Reports interface {
	// judgements.ErrReportGone for a report support keeps no more.
	Report(ctx context.Context, id judgements.ReportID) (judgements.Report, error)
}

type Conversations interface {
	ConversationAsOf(
		ctx context.Context, message messages.MessageID, account messages.AccountID, since, until time.Time,
	) (judgements.Conversation, error)
}

type Arbitration interface {
	RecordPast(
		ctx context.Context, req *connect.Request[arbitrationv1.RecordPastRequest],
	) (*connect.Response[arbitrationv1.RecordPastResponse], error)
}

type Out struct {
	Judged         int
	Recorded       int
	RecordedBefore int
	Skipped        int
}

func New(judged Judged, reports Reports, conversations Conversations, arbitration Arbitration, window messages.Window) *UseCase {
	return &UseCase{judged: judged, reports: reports, conversations: conversations, arbitration: arbitration, window: window}
}

type UseCase struct {
	judged        Judged
	reports       Reports
	conversations Conversations
	arbitration   Arbitration
	window        messages.Window
}

type kept struct {
	Verdict string `json:"verdict"`
	Flagged bool   `json:"flagged"`
	Reason  string `json:"reason"`
}

// Execute records in arbitration each report the model read, with the conversation as it stood at the judgement and
// what the judgement kept. A report or a conversation no longer kept is skipped.
func (u *UseCase) Execute(ctx context.Context, dryRun bool) (Out, error) {
	judged, err := u.judged.Judgements(ctx)
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the store names it.
	}
	var out Out
	for _, judgement := range judged {
		if !judgement.Asked() {
			continue
		}
		out.Judged++
		snapshot := judgement.TakeSnapshot()
		content, err := u.content(ctx, snapshot)
		if errors.Is(err, judgements.ErrReportGone) || errors.Is(err, messages.ErrNotKept) {
			out.Skipped++
			continue
		}
		if err != nil {
			return out, err
		}
		answer, err := json.Marshal(kept{Verdict: snapshot.Verdict.String(), Flagged: snapshot.Flagged, Reason: snapshot.Reason})
		if err != nil {
			return out, fmt.Errorf("failed to write the judgement: %w", err)
		}
		recorded, err := u.arbitration.RecordPast(ctx, connect.NewRequest(&arbitrationv1.RecordPastRequest{
			Task: arbitrationv1.Task_TASK_CHAT_REPORT, Subject: snapshot.Report.String(), Content: content,
			Answer: string(answer), DecidedAt: timestamppb.New(snapshot.At), DryRun: dryRun,
		}))
		if err != nil {
			return out, fmt.Errorf("failed to record %s: %w", snapshot.Report, err)
		}
		if recorded.Msg.GetRecorded() {
			out.Recorded++
		} else {
			out.RecordedBefore++
		}
	}
	return out, nil
}

func (u *UseCase) content(ctx context.Context, judged judgements.Snapshot) (*arbitrationv1.Content, error) {
	report, err := u.reports.Report(ctx, judged.Report)
	if err != nil {
		return nil, err //nolint:wrapcheck // the reports name it.
	}
	conversation, err := u.conversations.ConversationAsOf(ctx, report.Message, report.Reported, u.window.Since(judged.At), judged.At)
	if err != nil {
		return nil, fmt.Errorf("failed to read the conversation of %s: %w", judged.Report, err)
	}
	if conversation.Empty() {
		return nil, fmt.Errorf("%w: nothing the player said", messages.ErrNotKept)
	}
	return claude_judge.ContentOf(report, conversation), nil
}

package claude_judge

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/lib/pq"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/reviewclient"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Outcomes interface {
	GetReportOutcomes(context.Context, *connect.Request[supportv1.GetReportOutcomesRequest]) (*connect.Response[supportv1.GetReportOutcomesResponse], error)
}

func (j *Judge) Evaluations(client reviewclient.Client, db cppg.Conn, support Outcomes, log *slog.Logger) reviewclient.Runner {
	request := j.RequestOf(judgements.Report{}, judgements.Conversation{})
	return reviewclient.Runner{
		Client: client, Logger: log, Task: v1.Task_TASK_CHAT_REPORT, Instructions: request.GetInstructions(),
		Schema: request.GetAnswerSchema(), Observe: func(ctx context.Context, work *v1.SyncEvaluationsResponse) ([]*v1.Observation, error) {
			return observations(ctx, db, support, work.GetSubjects())
		}, Project: project,
	}
}

func project(trial *v1.ToProject) (v1.Decision, string) {
	answer, err := answerOf(trial.GetAnswer())
	if err != nil || !slices.Contains(judgements.Categories, answer.Category) {
		return v1.Decision_DECISION_UNSPECIFIED, "Unreadable chat answer"
	}
	// Older captures predate the slate. Never pretend that those players had a clean history.
	if len(trial.GetReplayContext()) == 0 {
		switch answer.Category {
		case judgements.CategoryNone:
			return v1.Decision_DECISION_DISMISS, answer.Why
		case judgements.CategoryOffence, judgements.CategorySpam:
			if len(answer.Offending) > 0 {
				return v1.Decision_DECISION_ACT, answer.Why
			}
		}
		return v1.Decision_DECISION_REVIEW, answer.Why
	}
	applied, err := judgements.Replay(trial.GetReplayContext(), answer)
	if err != nil {
		return v1.Decision_DECISION_UNSPECIFIED, "Unreadable context"
	}
	switch applied.Judgement.TakeSnapshot().Verdict {
	case judgements.Dismissed:
		return v1.Decision_DECISION_DISMISS, answer.Why
	case judgements.Acted:
		switch applied.Mute {
		case 15 * time.Minute:
			return v1.Decision_DECISION_MUTE_15_MIN, answer.Why
		case time.Hour:
			return v1.Decision_DECISION_MUTE_1_HOUR, answer.Why
		case 24 * time.Hour:
			return v1.Decision_DECISION_MUTE_24_HOURS, answer.Why
		default:
			return v1.Decision_DECISION_REMOVE, answer.Why
		}
	default:
		return v1.Decision_DECISION_REVIEW, answer.Why
	}
}

func recorded(verdict, reason string) v1.Decision {
	switch verdict {
	case "dismissed":
		return v1.Decision_DECISION_DISMISS
	case "left_open":
		return v1.Decision_DECISION_REVIEW
	case "acted":
		// These suffixes are emitted by Decide, after all user and model text. GIF mutes use the same steps.
		action := strings.TrimSuffix(reason, " from the GIFs")
		switch {
		case strings.HasSuffix(action, ", muted 15 minutes"):
			return v1.Decision_DECISION_MUTE_15_MIN
		case strings.HasSuffix(action, ", muted 1 hour"):
			return v1.Decision_DECISION_MUTE_1_HOUR
		case strings.HasSuffix(action, ", muted 24 hours"):
			return v1.Decision_DECISION_MUTE_24_HOURS
		case strings.HasSuffix(action, " removed"):
			return v1.Decision_DECISION_REMOVE
		default:
			return v1.Decision_DECISION_ACT
		}
	default:
		return v1.Decision_DECISION_UNSPECIFIED
	}
}

func observations(ctx context.Context, db cppg.Conn, support Outcomes, ids []string) ([]*v1.Observation, error) {
	result := make([]*v1.Observation, 0, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := db.On(ctx).QueryContext(ctx, `SELECT i.id,COALESCE(j.verdict::text,''),COALESCE(j.reason,'')
 FROM unnest($1::uuid[]) AS i(id) LEFT JOIN judgements j ON j.report_id=i.id`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("read the chat's decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	eligible := make([]string, 0, len(ids))
	for rows.Next() {
		var id, verdict, why string
		if err := rows.Scan(&id, &verdict, &why); err != nil {
			return nil, fmt.Errorf("read a chat judgement: %w", err)
		}
		o := &v1.Observation{Subject: id, Original: recorded(verdict, why), Summary: why}
		if verdict == "left_open" {
			// Only an actual doubt can be escalated. Safety cases, cheating and post-mute actions remain human.
			o.NeedsOpinion = (why == "unsure" || strings.HasPrefix(why, "unsure:")) &&
				!strings.HasPrefix(why, "unsure: "+judgements.ErrUnjudgeable.Error())
			o.Sensitive = !o.NeedsOpinion
		}
		// Support also records a later operator correction to an automatic decision.
		// Its private read excludes all closures made by the live judge.
		if !o.Sensitive && o.Original != v1.Decision_DECISION_UNSPECIFIED {
			eligible = append(eligible, id)
		}
		result = append(result, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read chat judgements: %w", err)
	}
	if len(eligible) > 0 {
		res, err := support.GetReportOutcomes(ctx, connect.NewRequest(&supportv1.GetReportOutcomesRequest{ReportIds: eligible}))
		if err != nil {
			return nil, fmt.Errorf("read moderation outcomes: %w", err)
		}
		for _, o := range result {
			switch res.Msg.GetOutcomes()[o.GetSubject()] {
			case supportv1.ReportOutcome_REPORT_OUTCOME_ACTED:
				o.Resolved = v1.Decision_DECISION_ACT
			case supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED:
				o.Resolved = v1.Decision_DECISION_DISMISS
			}
		}
	}
	return result, nil
}

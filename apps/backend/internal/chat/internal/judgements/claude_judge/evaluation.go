package claude_judge

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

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

// How bad the answer says it is, never what the game would do about it: that depends on the player's history.
func project(trial *v1.ToProject) (v1.Decision, string) {
	answer, err := answerOf(trial.GetAnswer())
	if err != nil || !slices.Contains(judgements.Categories, answer.Category) {
		return v1.Decision_DECISION_UNSPECIFIED, "Unreadable chat answer"
	}
	switch answer.Category {
	case judgements.CategoryNone:
		return v1.Decision_DECISION_DISMISS, answer.Why
	case judgements.CategoryOffence, judgements.CategorySpam:
	default:
		return v1.Decision_DECISION_REVIEW, answer.Why
	}
	named := len(answer.Offending) > 0
	// Older captures do not say which messages could be named.
	if len(trial.GetReplayContext()) > 0 {
		if named, err = judgements.NamesEligible(trial.GetReplayContext(), answer); err != nil {
			return v1.Decision_DECISION_UNSPECIFIED, "Unreadable context"
		}
	}
	if !named {
		return v1.Decision_DECISION_REVIEW, answer.Why
	}
	return severityOf(answer.Severe), answer.Why
}

func severityOf(severe bool) v1.Decision {
	if severe {
		return v1.Decision_DECISION_SEVERE
	}
	return v1.Decision_DECISION_OFFENCE
}

func recorded(verdict string, severe bool) v1.Decision {
	switch verdict {
	case "dismissed":
		return v1.Decision_DECISION_DISMISS
	case "left_open":
		return v1.Decision_DECISION_REVIEW
	case "acted":
		return severityOf(severe)
	default:
		return v1.Decision_DECISION_UNSPECIFIED
	}
}

func observations(ctx context.Context, db cppg.Conn, support Outcomes, ids []string) ([]*v1.Observation, error) {
	result := make([]*v1.Observation, 0, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := db.On(ctx).QueryContext(ctx, `SELECT i.id,COALESCE(j.verdict::text,''),COALESCE(j.reason,''),COALESCE(j.flagged,false)
 FROM unnest($1::uuid[]) AS i(id) LEFT JOIN judgements j ON j.report_id=i.id`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("read the chat's decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	eligible := make([]string, 0, len(ids))
	for rows.Next() {
		var id, verdict, why string
		var severe bool
		if err := rows.Scan(&id, &verdict, &why, &severe); err != nil {
			return nil, fmt.Errorf("read a chat judgement: %w", err)
		}
		o := &v1.Observation{Subject: id, Original: recorded(verdict, severe), Summary: why}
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

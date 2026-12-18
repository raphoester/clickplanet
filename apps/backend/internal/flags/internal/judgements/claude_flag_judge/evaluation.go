package claude_flag_judge

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/lib/pq"
	"google.golang.org/protobuf/proto"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/reviewclient"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func Evaluations(client reviewclient.Client, db cppg.Conn, log *slog.Logger) reviewclient.Runner {
	return reviewclient.Runner{
		Client: client, Logger: log, Task: v1.Task_TASK_FLAG_SUBMISSION,
		Instructions: []*v1.Instruction{{Text: Instructions}}, Schema: answerSchema,
		Observe: func(ctx context.Context, work *v1.SyncEvaluationsResponse) ([]*v1.Observation, error) {
			return observations(ctx, db, work.GetSubjects())
		}, Project: project,
	}
}

func project(trial *v1.ToProject) (v1.Decision, string) {
	var read answer
	if json.Unmarshal([]byte(trial.GetAnswer()), &read) != nil || decision(judgements.Verdict(read.Verdict)) == v1.Decision_DECISION_UNSPECIFIED {
		return v1.Decision_DECISION_UNSPECIFIED, "Unreadable flag answer"
	}
	ruling := rulingOf(&v1.Answered{Text: proto.String(trial.GetAnswer())})
	return decision(ruling.Verdict), ruling.Why
}

func decision(verdict judgements.Verdict) v1.Decision {
	switch verdict {
	case judgements.Approve:
		return v1.Decision_DECISION_APPROVE
	case judgements.Reject:
		return v1.Decision_DECISION_REJECT
	case judgements.Unsure:
		return v1.Decision_DECISION_REVIEW
	default:
		return v1.Decision_DECISION_UNSPECIFIED
	}
}

// An unappealed automated decision is never a label. A replaced draft can still be reviewed as captured,
// but is no longer an operational submission and has no final disposition to import.
func observations(ctx context.Context, db cppg.Conn, ids []string) ([]*v1.Observation, error) {
	result := make([]*v1.Observation, 0, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := db.On(ctx).QueryContext(ctx, `SELECT i.id,COALESCE(j.verdict::text,''),COALESCE(j.why,''),
 COALESCE(s.state::text,''),COALESCE(a.state::text,''),f.id IS NOT NULL,
 EXISTS (SELECT 1 FROM time_held h WHERE h.submission_id=i.id
 AND NOT EXISTS(SELECT 1 FROM time_grants g WHERE g.id=h.grant_id)
 AND NOT EXISTS(SELECT 1 FROM time_takebacks t WHERE t.grant_id=h.grant_id))
 FROM unnest($1::uuid[]) AS i(id)
 LEFT JOIN judgements j ON j.submission_id=i.id LEFT JOIN submissions s ON s.id=i.id
 LEFT JOIN appeals a ON a.submission_id=i.id
 LEFT JOIN flags f ON s.state='opened' AND s.flag=f.id AND f.state='removed'
 AND (s.name,s.picture_hash,s.pin_latitude,s.pin_longitude,s.picture_stretch,s.picture_focus_x,s.picture_focus_y)
 = (f.name,f.picture_hash,f.pin_latitude,f.pin_longitude,f.picture_stretch,f.picture_focus_x,f.picture_focus_y)`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("read flag evaluations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, verdict, why, state, appeal string
		var removed, paid bool
		if err := rows.Scan(&id, &verdict, &why, &state, &appeal, &removed, &paid); err != nil {
			return nil, fmt.Errorf("read a flag evaluation: %w", err)
		}
		o := &v1.Observation{Subject: id, Original: decision(judgements.Verdict(verdict)), Summary: string([]rune(why)[:min(500, len([]rune(why)))])}
		if appeal == "answered" || verdict == "unsure" {
			switch state {
			case "approved", "opened":
				o.Resolved = v1.Decision_DECISION_APPROVE
			case "rejected":
				o.Resolved = v1.Decision_DECISION_REJECT
			}
		}
		// A removal concerns the submitted work only while the picture, crop, name and capital
		// are unchanged. Expiry closes a flag automatically and says nothing about its quality.
		if removed {
			o.Resolved = v1.Decision_DECISION_REJECT
		}
		// Appeals always go directly to the operator. Guessing a second time is not a human appeal.
		o.NeedsOpinion = paid && state == "waiting" && verdict == "unsure" && appeal == ""
		o.Sensitive = appeal == "asked" || why == "the model refused to judge it"
		result = append(result, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read flag judgements: %w", err)
	}
	return result, nil
}

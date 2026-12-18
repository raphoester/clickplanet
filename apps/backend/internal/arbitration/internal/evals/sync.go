package evals

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
)

const pageSize = 64

// Sync is called over loopback by the task owner. It cannot change a reference entered by a reviewer.
func (s *Service) Sync(ctx context.Context, in *v1.SyncEvaluationsRequest) (*v1.SyncEvaluationsResponse, error) {
	task := in.GetTask()
	if !validTask(task) || len(in.GetObservations()) > 100 || len(in.GetProjections()) > 100 ||
		len(in.GetInstructions()) == 0 || !json.Valid([]byte(in.GetAnswerSchema())) {
		return nil, ErrInvalid
	}
	set := s.settings[taskName(task)]
	if task == cheating {
		set = calls.Settings{Model: s.config.CheatingReport.Model, Effort: "medium", MaxTokens: 1500}
	}
	p := policy{Model: set.Model, Effort: set.Effort, MaxTokens: set.MaxTokens, Instructions: instructionsOf(in.GetInstructions()), Schema: in.GetAnswerSchema()}
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("encode active policy: %w", err)
	}
	now := s.clock.Now().UTC()
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `INSERT INTO eval_policies (task, policy, fingerprint) VALUES ($1,$2,$3)
 ON CONFLICT (task) DO UPDATE SET policy=EXCLUDED.policy, fingerprint=EXCLUDED.fingerprint
 WHERE eval_policies.fingerprint<>EXCLUDED.fingerprint`, int32(task), raw, p.fingerprint()); err != nil {
			return fmt.Errorf("save active policy: %w", err)
		}
		if task != cheating {
			// An API retry is not another example. Prefer the latest answer when importing existing subjects.
			if _, err := tx.ExecContext(ctx, `INSERT INTO eval_cases (id,task,subject,call_id,captured_at,backfilled)
 SELECT DISTINCT ON (c.subject) c.id,$1,c.subject,c.id,c.answered_at,c.origin='backfilled'
 FROM calls c WHERE c.task=$2 AND c.erased_at IS NULL AND c.subject ~ '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$'
 AND c.subject<>'00000000-0000-0000-0000-000000000000'
 AND NOT EXISTS (SELECT 1 FROM eval_cases e WHERE e.task=$1 AND e.subject=c.subject)
 ORDER BY c.subject,c.asked_at DESC,c.id DESC LIMIT 256 ON CONFLICT DO NOTHING`,
				int32(task), string(taskName(task))); err != nil {
				return fmt.Errorf("index captured cases: %w", err)
			}
		}
		for _, o := range in.GetObservations() {
			if err := s.observe(ctx, task, o, now); err != nil {
				return err
			}
		}
		if len(in.GetObservations()) > 0 {
			if err := s.assign(ctx, task); err != nil {
				return err
			}
		}
		for _, a := range in.GetProjections() {
			id, err := parseID(a.GetAttemptId())
			if err != nil || len(a.GetReason()) > 4096 {
				return ErrInvalid
			}
			// A malformed answer fails just its own trial. Never let it block later grades or score as a referral.
			status, decision := "done", a.GetDecision()
			if !validDecision(task, decision) {
				status, decision = "failed", none
			}
			if _, err := tx.ExecContext(ctx, `UPDATE eval_attempts a SET status=$5,answer='',decision=$3,reason=$4
 FROM eval_cases e WHERE e.id=a.case_id AND e.task=$1 AND NOT e.erased AND a.id=$2 AND a.status='answered'`,
				int32(task), id, int32(decision), strings.ToValidUTF8(a.GetReason(), ""), status); err != nil {
				return fmt.Errorf("project an answer: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("sync evaluation facts: %w", err)
	}
	return s.next(ctx, task, now)
}

func (s *Service) observe(ctx context.Context, task v1.Task, o *v1.Observation, now time.Time) error {
	_, err := parseID(o.GetSubject())
	if err != nil || (o.GetOriginal() != none && !validDecision(task, o.GetOriginal())) ||
		(o.GetResolved() != none && !validDecision(task, o.GetResolved())) || len(o.GetSummary()) > 2048 {
		return ErrInvalid
	}
	tx := s.db.On(ctx)
	if task == cheating && o.GetEvidence() != "" {
		if o.GetCapturedAt().CheckValid() != nil || len(o.GetEvidence()) > 64*1024 || !json.Valid([]byte(o.GetEvidence())) {
			return ErrInvalid
		}
		id, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("id of a frozen case: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO eval_cases (id,task,subject,captured_at,backfilled,evidence)
 VALUES ($1,$2,$3,$4,false,$5) ON CONFLICT (task,subject) DO NOTHING`, id, int32(task), o.GetSubject(), o.GetCapturedAt().AsTime(), o.GetEvidence()); err != nil {
			return fmt.Errorf("keep a frozen case: %w", err)
		}
	}
	// The game's own approvals and closures are predictions, never independent references.
	resolved := o.GetResolved()
	removed := o.GetOriginal() == approve && resolved == reject
	if (task == chat && o.GetOriginal() == none) || o.GetSensitive() ||
		(task == flags && o.GetOriginal() != reject && o.GetOriginal() != review && !removed) {
		resolved = none
	}
	// A later operator correction replaces an imported report outcome. A report that disappears on
	// account deletion has no new outcome to supply and leaves the captured outcome in place.
	// Flags supply their full state, so restoring a removed flag retracts that implicit rejection.
	if _, err := tx.ExecContext(ctx, `UPDATE eval_cases SET original=$3,
 resolved=CASE WHEN $6 THEN 0 WHEN $9 THEN $4::smallint ELSE COALESCE(NULLIF($4::smallint,0),resolved) END,
 needs_opinion=$5 AND resolved=0,sensitive=$6,
 summary=$7, observed_at=$8, skipped=skipped AND $4::smallint=0, revision=revision+CASE WHEN (original,sensitive) IS DISTINCT FROM
 ($3::smallint,$6::boolean) OR (($4<>0 OR $9) AND resolved<>$4) THEN 1 ELSE 0 END
 WHERE task=$1 AND subject=$2 AND NOT erased`, int32(task), o.GetSubject(), int32(o.GetOriginal()), int32(resolved),
		o.GetNeedsOpinion() && !o.GetSensitive() && resolved == none, o.GetSensitive(), o.GetSummary(), now, task == flags); err != nil {
		return fmt.Errorf("record the game's decision: %w", err)
	}
	return nil
}

func (s *Service) next(ctx context.Context, task v1.Task, now time.Time) (*v1.SyncEvaluationsResponse, error) {
	var out v1.SyncEvaluationsResponse
	if task == cheating {
		var at time.Time
		err := s.db.On(ctx).QueryRowContext(ctx, `SELECT captured_at,subject FROM eval_cases WHERE task=$1
 ORDER BY captured_at DESC,subject DESC LIMIT 1`, int32(task)).Scan(&at, &out.LastSubject)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("read the frozen report cursor: %w", err)
		}
		if err == nil {
			out.CapturedAt = timestamppb.New(at)
		}
	}
	// A capture may commit just before the game saves its judgement. Look again on the next
	// sync instead of leaving a fresh call without an action for half an hour.
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT subject FROM eval_cases
 WHERE task=$1 AND NOT erased AND (observed_at IS NULL OR
 (original=0 AND task<>$7 AND observed_at<$8 AND captured_at>=$9) OR
 (needs_opinion AND observed_at<$2 AND captured_at>=$5) OR (resolved=0 AND observed_at<$3)
 OR (resolved<>0 AND observed_at<$6))
 ORDER BY observed_at NULLS FIRST,captured_at DESC LIMIT $4`, int32(task), now.Add(-time.Minute), now.Add(-30*time.Minute), pageSize,
		now.Add(-7*24*time.Hour), now.Add(-6*time.Hour), int32(cheating), now.Add(-10*time.Second), now.Add(-5*time.Minute))
	if err != nil {
		return nil, fmt.Errorf("list open subjects: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var subject string
		if err := rows.Scan(&subject); err != nil {
			return nil, fmt.Errorf("read subject: %w", err)
		}
		out.Subjects = append(out.Subjects, subject)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read subjects: %w", err)
	}
	answers, err := s.db.On(ctx).QueryContext(ctx, `SELECT a.id,a.answer,c.replay_context FROM eval_attempts a
 JOIN eval_cases e ON e.id=a.case_id LEFT JOIN calls c ON c.id=e.call_id
 WHERE e.task=$1 AND NOT e.erased AND a.status='answered' ORDER BY a.created_at LIMIT 16`, int32(task))
	if err != nil {
		return nil, fmt.Errorf("list ungraded answers: %w", err)
	}
	defer func() { _ = answers.Close() }()
	for answers.Next() {
		var item v1.ToProject
		if err := answers.Scan(&item.AttemptId, &item.Answer, &item.ReplayContext); err != nil {
			return nil, fmt.Errorf("read ungraded answer: %w", err)
		}
		out.Answers = append(out.Answers, &item)
	}
	if err := answers.Err(); err != nil {
		return nil, fmt.Errorf("read ungraded answers: %w", err)
	}
	return &out, nil
}

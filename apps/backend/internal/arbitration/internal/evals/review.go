package evals

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type example struct {
	observation
	id       uuid.UUID
	at       time.Time
	revision uint32
}

func (e example) item() *v1.ReviewItem {
	ref, source := e.reference()
	item := &v1.ReviewItem{
		Id: e.id.String(), CapturedAt: timestamppb.New(e.at), Backfilled: e.backfilled,
		HasContext: e.hasContext, Pinned: e.pinned, Revision: e.revision, Reference: ref, Source: source,
		CanPin: e.original != none && !e.sensitive && !e.backfilled, Skipped: e.skipped,
	}
	// The blind queue never sends an answer, a model name or an explanation to the browser.
	if ref != none {
		item.Original = e.original
		item.Opinion = e.opinion
		item.Disagreement = e.disagreement()
	}
	return item
}

const exampleColumns = `e.id,e.subject,e.captured_at,e.original,e.resolved,e.reference,e.skipped,e.pinned,
 e.backfilled,e.sensitive,c.replay_context IS NOT NULL,e.revision,COALESCE(a.decision,0),e.independent,COALESCE(e.split,'')`

const exampleFrom = ` FROM eval_cases e LEFT JOIN calls c ON c.id=e.call_id
 LEFT JOIN eval_attempts a ON a.case_id=e.id AND a.run_id IS NULL`

func (e *example) fields() []any {
	return []any{
		&e.id, &e.subject, &e.at, &e.original, &e.resolved, &e.manual, &e.skipped, &e.pinned,
		&e.backfilled, &e.sensitive, &e.hasContext, &e.revision, &e.opinion, &e.independent, &e.split,
	}
}

func (s *Service) Overview(ctx context.Context) (*v1.GetEvaluationOverviewResponse, error) {
	var out v1.GetEvaluationOverviewResponse
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT
 EXISTS (SELECT 1 FROM eval_cases WHERE task=$1 AND NOT erased AND observed_at IS NOT NULL AND
 NOT backfilled AND original<>0 AND reference=0 AND resolved=0 AND NOT skipped)
 AND NOT EXISTS (SELECT 1 FROM eval_cases WHERE task=$1 AND NOT erased AND independent)`,
		int32(flags)).Scan(&out.NeedsFirstFlagReview)
	if err != nil {
		return nil, fmt.Errorf("check first review: %w", err)
	}
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT e.task,e.original,a.decision FROM eval_attempts a
 JOIN eval_cases e ON e.id=a.case_id WHERE a.kind='audit' AND a.status='done' AND NOT e.erased
 AND NOT e.skipped AND e.reference=0 AND e.resolved=0`)
	if err != nil {
		return nil, fmt.Errorf("list open audits: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var task v1.Task
		var o observation
		if err := rows.Scan(&task, &o.original, &o.opinion); err != nil {
			return nil, fmt.Errorf("read open audit: %w", err)
		}
		if !o.disagreement() {
			continue
		}
		switch task {
		case flags:
			out.FlagDisagreements++
		case chat:
			out.ChatDisagreements++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read open audits: %w", err)
	}
	return &out, nil
}

func (s *Service) List(ctx context.Context, in *v1.ListEvaluationsRequest) (*v1.ListEvaluationsResponse, error) {
	task := in.GetTask()
	q := in.GetQueue()
	if q == v1.Queue_QUEUE_UNSPECIFIED {
		q = v1.Queue_QUEUE_BLIND
	}
	if !validTask(task) || q < v1.Queue_QUEUE_BLIND || q > v1.Queue_QUEUE_SKIPPED {
		return nil, ErrInvalid
	}
	after := in.GetAfter()
	if after != "" {
		if _, err := parseID(after); err != nil {
			return nil, err
		}
	}
	out := &v1.ListEvaluationsResponse{Score: newScorecard(), MonthLimit: s.config.MonthlyDollars, Enabled: s.config.Enabled}
	if err := s.listCases(ctx, task, in.GetIncludeBackfilled(), q, after, out); err != nil {
		return nil, err
	}
	p, err := s.current(ctx, task)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err == nil {
		out.Model = p.Model
		out.Policy = p.fingerprint()
	}
	out.SeniorModel = s.config.advice(task).Model
	out.ArbitrationLimit = s.config.ArbitrationDollars
	err = s.db.On(ctx).QueryRowContext(ctx, `SELECT
 (SELECT COALESCE(sum(dollars),0) FROM calls WHERE asked_at>=$1),
 COALESCE(sum(a.dollars) FILTER (WHERE a.started_at>=$1),0),
 count(*) FILTER (WHERE e.task=$2 AND a.status IN ('queued','running','answered')),
 count(*) FILTER (WHERE e.task=$2 AND a.status='failed' AND a.created_at>=$1)
 FROM eval_attempts a JOIN eval_cases e ON e.id=a.case_id`, monthStart(s.clock.Now()), int32(task)).Scan(&out.LiveCost, &out.MonthCost, &out.Pending, &out.Failed)
	if err != nil {
		return nil, fmt.Errorf("read evaluation spend: %w", err)
	}
	out.Runs, err = s.recent(ctx, task)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Read only scalars, never the pictures or the transcript. A stable shuffle avoids reviewing just the newest
// reports, and lets a bookmark resume without an offset shifting under it as labels arrive.
func (s *Service) listCases(ctx context.Context, task v1.Task, include bool, q v1.Queue, after string, out *v1.ListEvaluationsResponse) error {
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT `+exampleColumns+exampleFrom+`
 WHERE e.task=$1 AND NOT e.erased AND e.observed_at IS NOT NULL ORDER BY md5(e.subject),e.id`, int32(task))
	if err != nil {
		return fmt.Errorf("list evaluation cases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	const limit = 40
	for rows.Next() {
		var e example
		if err := rows.Scan(e.fields()...); err != nil {
			return fmt.Errorf("read review facts: %w", err)
		}
		if e.backfilled {
			out.Score.Backfilled++
			if !include {
				continue
			}
		}
		e.addTo(out.Score, task)
		if after != "" {
			if after == e.id.String() {
				after = ""
			}
			continue
		}
		if e.queue() != q {
			continue
		}
		if len(out.Items) < limit {
			out.Items = append(out.Items, e.item())
		} else {
			out.Next = out.Items[limit-1].GetId()
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read review list: %w", err)
	}
	return nil
}

func (s *Service) Get(ctx context.Context, id string) (*v1.GetEvaluationResponse, error) {
	key, err := parseID(id)
	if err != nil {
		return nil, err
	}
	var (
		e                                                                         example
		out                                                                       v1.GetEvaluationResponse
		raw, replay                                                               []byte
		evidence, explanation, opinionReason, opinionModel, note, model, policyID string
	)
	err = s.db.On(ctx).QueryRowContext(ctx, `SELECT `+exampleColumns+`,e.task,e.evidence,c.content,c.replay_context,e.summary,
 COALESCE(a.reason,''),COALESCE(a.model,''),e.note,COALESCE(c.model,''),
 COALESCE((SELECT string_agg(encode(i.hash,'hex'),'/' ORDER BY i.position) FROM call_instructions i WHERE i.call_id=e.call_id),'')`+
		exampleFrom+` WHERE e.id=$1 AND NOT e.erased AND c.erased_at IS NULL`, key).Scan(
		append(e.fields(), &out.Task, &evidence, &raw, &replay, &explanation, &opinionReason, &opinionModel, &note, &model, &policyID)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMissing
	}
	if err != nil {
		return nil, fmt.Errorf("read a review case: %w", err)
	}
	out.Item = e.item()
	out.Evidence = &v1.Content{}
	if out.Task == cheating {
		out.Evidence.Blocks = []*v1.Block{{Kind: &v1.Block_Text{Text: evidence}}}
	} else if err := protojson.Unmarshal(raw, out.Evidence); err != nil {
		return nil, fmt.Errorf("decode a case: %w", err)
	}
	if len(replay) > 0 {
		var contextInfo struct{ Summary string }
		if err := json.Unmarshal(replay, &contextInfo); err != nil {
			return nil, fmt.Errorf("decode the step summary: %w", err)
		}
		out.Summary = contextInfo.Summary
	}
	if out.Item.GetReference() != none {
		out.Explanation = explanation
		out.OpinionReason = opinionReason
		out.OpinionModel = opinionModel
		out.Subject = e.subject
		out.Note = note
		out.Model = model
		out.Policy = policyID
	}
	return &out, nil
}

func (s *Service) Review(ctx context.Context, in *v1.ReviewEvaluationRequest) (*v1.ReviewEvaluationResponse, error) {
	key, err := parseID(in.GetId())
	if err != nil {
		return nil, err
	}
	note := strings.TrimSpace(in.GetNote())
	if utf8.RuneCountInString(note) > 500 || strings.ContainsRune(note, 0) {
		return nil, ErrInvalid
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		var task v1.Task
		var version uint32
		var hasContext, canPin bool
		var resolved, manual decision
		err := tx.QueryRowContext(ctx, `SELECT e.task,e.revision,e.resolved,e.reference,c.replay_context IS NOT NULL,
 e.original<>0 AND NOT e.sensitive AND NOT e.backfilled
 FROM eval_cases e LEFT JOIN calls c ON c.id=e.call_id WHERE e.id=$1 AND NOT e.erased FOR UPDATE OF e`, key).
			Scan(&task, &version, &resolved, &manual, &hasContext, &canPin)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return fmt.Errorf("lock review: %w", err)
		}
		if version != in.GetRevision() {
			return ErrChanged
		}
		ref := in.GetReference()
		switch {
		case in.GetSkip():
			if ref != none || in.GetPinned() || note != "" || manual != none || resolved != none {
				return ErrInvalid
			}
		case !validDecision(task, ref), task == chat && !hasContext && ref >= remove:
			return ErrInvalid
		case in.GetPinned() && (task == cheating || !canPin):
			return ErrInvalid
		}
		_, err = tx.ExecContext(ctx, `UPDATE eval_cases SET reference=$2,note=$3,pinned=$4,skipped=$5,revision=revision+1,reviewed_at=$6,
 split=CASE WHEN $4 THEN 'tuning' ELSE split END,
 independent=($2::smallint<>0 AND ((resolved=0 AND reference=0) OR (independent AND reference=$2))) WHERE id=$1`,
			key, int32(ref), note, in.GetPinned(), in.GetSkip(), s.clock.Now().UTC())
		if err != nil {
			return fmt.Errorf("save independent review: %w", err)
		}
		return s.assign(ctx, task)
	})
	if err != nil {
		return nil, fmt.Errorf("review evaluation: %w", err)
	}
	updated, err := s.Get(ctx, in.GetId())
	if err != nil {
		return nil, err
	}
	return &v1.ReviewEvaluationResponse{Review: updated}, nil
}

func (s *Service) Opinion(ctx context.Context, in *v1.GetOpinionRequest) (*v1.GetOpinionResponse, error) {
	if !validTask(in.GetTask()) {
		return nil, ErrInvalid
	}
	if _, err := parseID(in.GetSubject()); err != nil {
		return nil, err
	}
	var out v1.GetOpinionResponse
	var status string
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT a.status,a.decision,a.reason,a.model,
 CASE WHEN e.task=$3 THEN e.evidence ELSE '' END FROM eval_cases e
 JOIN eval_attempts a ON a.case_id=e.id AND a.run_id IS NULL
 WHERE e.task=$1 AND e.subject=$2 AND NOT e.erased AND NOT e.sensitive AND e.resolved=0
 AND a.kind='opinion'`, int32(in.GetTask()), in.GetSubject(), int32(cheating)).Scan(&status, &out.Opinion, &out.Reason, &out.Model, &out.Activity)
	if errors.Is(err, sql.ErrNoRows) {
		return &out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("look up the advisory opinion: %w", err)
	}
	out.Pending = status == "answered" || status == "queued" || status == "running"
	out.Unavailable = status == "failed"
	return &out, nil
}

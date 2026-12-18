package evals

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
)

type Worker struct {
	Service *Service
	Logger  *slog.Logger
}

func (w Worker) Name() string { return "arbitration-evaluations" }

// Only one call in flight, outside every transaction. Stop after a lost response rather than paying twice.
func (w Worker) Run(ctx context.Context) {
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	var nextSample time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		now := w.Service.clock.Now()
		if !now.Before(nextSample) {
			if err := w.Service.schedule(ctx); err != nil && ctx.Err() == nil {
				w.Logger.Warn("could not plan evaluation work", slog.String("error", err.Error()))
			}
			nextSample = now.Add(time.Minute)
		}
		took, err := w.Service.step(ctx)
		if err != nil && ctx.Err() == nil {
			// Provider errors can contain the case. Never print the error body.
			w.Logger.Warn("evaluation attempt could not complete", slog.Bool("claimed", took))
		}
		delay := 10 * time.Second
		if took && err == nil {
			delay = time.Second
		}
		timer.Reset(delay)
	}
}

func (s *Service) schedule(ctx context.Context) error {
	now := s.clock.Now().UTC()
	day := now.Truncate(24 * time.Hour)
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `UPDATE eval_attempts SET status='failed',answer='' WHERE
 (status='running' AND started_at<$1) OR (status='answered' AND started_at<$2)
 OR (status='queued' AND created_at<$3)`, now.Add(-3*time.Minute), now.Add(-30*time.Minute), now.Add(-24*time.Hour)); err != nil {
			return fmt.Errorf("expire abandoned trials: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO eval_attempts (id,case_id,kind,created_at)
 SELECT gen_random_uuid(),e.id,'opinion',$1 FROM eval_cases e WHERE
 e.needs_opinion AND NOT e.sensitive AND NOT e.erased AND NOT e.backfilled AND e.resolved=0
 AND e.captured_at>=$2 AND NOT EXISTS (SELECT 1 FROM eval_attempts a WHERE a.case_id=e.id AND a.run_id IS NULL)
 ORDER BY e.captured_at DESC LIMIT 16 ON CONFLICT DO NOTHING`, now, now.Add(-7*24*time.Hour)); err != nil {
			return fmt.Errorf("queue second opinions: %w", err)
		}
		for _, task := range []v1.Task{flags, chat, cheating} {
			n := s.config.advice(task).CalibrationLimit
			if n == 0 {
				continue
			}
			// A small, one-time check of the adviser on already settled cases. Never open the held-out set.
			if _, err := tx.ExecContext(ctx, `INSERT INTO eval_attempts (id,case_id,kind,created_at)
 SELECT gen_random_uuid(),e.id,'calibration',$1 FROM eval_cases e WHERE
 e.task=$2 AND e.resolved<>0 AND NOT e.erased AND NOT e.sensitive AND NOT e.backfilled
 AND NOT e.pinned AND NOT e.skipped AND (e.split='tuning' OR e.call_id IS NULL)
 AND NOT EXISTS (SELECT 1 FROM eval_attempts a WHERE a.case_id=e.id AND a.run_id IS NULL)
 ORDER BY md5(e.subject)
 LIMIT GREATEST(0,$3::bigint-(SELECT count(*) FROM eval_attempts a JOIN eval_cases c ON c.id=a.case_id
 WHERE a.kind='calibration' AND c.task=$2)) ON CONFLICT DO NOTHING`, now, int32(task), n); err != nil {
				return fmt.Errorf("queue comparison with past outcomes: %w", err)
			}
		}
		if now.Hour() < 2 {
			return nil
		}
		for _, task := range []v1.Task{flags, chat} {
			n := s.config.advice(task).DailySample
			if n == 0 {
				continue
			}
			// One durable quota per UTC day, including restarts. Sample only decisions made without a person.
			if _, err := tx.ExecContext(ctx, `INSERT INTO eval_attempts (id,case_id,kind,created_at)
 SELECT gen_random_uuid(),e.id,'audit',$1 FROM eval_cases e
 WHERE e.task=$2 AND e.captured_at>=$3 AND NOT e.erased AND NOT e.sensitive AND NOT e.backfilled
 AND e.original NOT IN (0,$4) AND NOT e.needs_opinion AND e.resolved=0 AND e.reference=0 AND NOT e.skipped
 AND NOT EXISTS (SELECT 1 FROM eval_attempts a WHERE a.case_id=e.id AND a.run_id IS NULL)
 ORDER BY md5(e.subject || $5)
 LIMIT GREATEST(0, $6::bigint-(SELECT count(*) FROM eval_attempts t JOIN eval_cases c ON c.id=t.case_id
 WHERE t.kind='audit' AND c.task=$2 AND t.created_at>=$7)) ON CONFLICT DO NOTHING`,
				now, int32(task), now.Add(-7*24*time.Hour), int32(review), day.Format(time.DateOnly), n, day); err != nil {
				return fmt.Errorf("sample automatic decisions: %w", err)
			}
		}
		return nil
	})
}

type attempt struct {
	id       uuid.UUID
	task     v1.Task
	p        policy
	question calls.Question
}

func reservePrice(p policy, content *v1.Content) (float64, error) {
	// Reserve all output, one input token per UTF-8 byte plus framing, and a generous image allowance.
	// Even uncached input is reserved at the higher cache-write price. No SDK retries on this path.
	price, err := calls.PriceOf(p.Model)
	if err != nil {
		return 0, fmt.Errorf("price an evaluation: %w", err)
	}
	size := 2048 + len(p.Schema)
	for _, block := range p.Instructions {
		size += len(block.Text) + 64
	}
	for _, block := range content.GetBlocks() {
		size += len(block.GetText()) + 64
		if block.GetPicture() != nil || block.GetPictureLink() != nil {
			size += 8192
		}
	}
	return price.Dollars(calls.Usage{CacheWrite: int64(size), Output: p.MaxTokens}), nil
}

func (s *Service) take(ctx context.Context, now time.Time) (attempt, error) {
	var work attempt
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		// Serialize claims across overlapping server processes. The budget counts unfinished reservations.
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(79430353)`); err != nil {
			return fmt.Errorf("serialize evaluation spend: %w", err)
		}
		var (
			kind, subject, evidence string
			run                     uuid.NullUUID
			budget                  float64
			raw, content            []byte
			eligible                bool
		)
		err := tx.QueryRowContext(ctx, `SELECT a.id,e.task,a.kind,a.run_id,e.subject,e.evidence,c.content,
 CASE a.kind WHEN 'baseline' THEN r.baseline WHEN 'candidate' THEN r.candidate ELSE p.policy END,
 COALESCE(r.max_dollars,0),
 (NOT e.sensitive AND NOT e.erased AND c.erased_at IS NULL AND (a.run_id IS NOT NULL OR
 (a.kind='opinion' AND e.needs_opinion AND e.resolved=0) OR (a.kind='audit' AND e.resolved=0 AND e.reference=0 AND NOT e.skipped)
 OR (a.kind='calibration' AND e.resolved<>0 AND NOT e.pinned AND NOT e.skipped AND (e.split='tuning' OR e.call_id IS NULL))))
 FROM eval_attempts a JOIN eval_cases e ON e.id=a.case_id
 LEFT JOIN calls c ON c.id=e.call_id LEFT JOIN eval_runs r ON r.id=a.run_id
 JOIN eval_policies p ON p.task=e.task
 WHERE a.status='queued' AND (a.kind<>'opinion' OR
 (SELECT count(*) FROM eval_attempts WHERE kind='opinion' AND started_at>$1)<$2)
 ORDER BY CASE a.kind WHEN 'opinion' THEN 0 WHEN 'audit' THEN 2 WHEN 'calibration' THEN 3 ELSE 1 END,a.created_at,a.pass,a.case_id,a.kind
 LIMIT 1 FOR UPDATE OF a SKIP LOCKED`, now.Add(-time.Hour), s.config.AdvicePerHour).
			Scan(&work.id, &work.task, &kind, &run, &subject, &evidence, &content, &raw, &budget, &eligible)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("claim evaluation: %w", err)
		}
		if err := json.Unmarshal(raw, &work.p); err != nil {
			return fmt.Errorf("decode policy: %w", err)
		}
		if !run.Valid {
			work.p.Model = s.config.advice(work.task).Model
		}
		work.question = calls.Question{
			Task: taskName(work.task), Subject: calls.Subject(subject), Instructions: work.p.Instructions,
			Schema: work.p.Schema, Content: &v1.Content{},
		}
		if work.task == cheating {
			work.question.Content.Blocks = []*v1.Block{{Kind: &v1.Block_Text{Text: evidence}}}
		} else if err := protojson.Unmarshal(content, work.question.Content); err != nil {
			return fmt.Errorf("decode replay input: %w", err)
		}
		hold, err := reservePrice(work.p, work.question.Content)
		if err != nil {
			return err
		}
		var live, month, spent float64
		if err := tx.QueryRowContext(ctx, `SELECT (SELECT COALESCE(sum(dollars),0) FROM calls WHERE asked_at>=$1),
 COALESCE(sum(dollars) FILTER (WHERE started_at>=$1),0),
 COALESCE(sum(dollars) FILTER (WHERE run_id=$2),0) FROM eval_attempts WHERE started_at>=$1 OR run_id=$2`,
			monthStart(now), run).Scan(&live, &month, &spent); err != nil {
			return fmt.Errorf("price pending calls: %w", err)
		}
		if !eligible || month+hold > s.config.MonthlyDollars || live+month+hold > s.config.ArbitrationDollars || (run.Valid && spent+hold > budget) {
			// Never let an empty, partially funded or invalidated run go green.
			if _, err := tx.ExecContext(ctx, `UPDATE eval_attempts SET status='failed' WHERE status='queued' AND (id=$1 OR run_id=$2)`, work.id, run); err != nil {
				return fmt.Errorf("stop an unfunded comparison: %w", err)
			}
			work.id = uuid.Nil
			return nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE eval_attempts SET status='running',started_at=$2,model=$3,policy=$4,dollars=$5 WHERE id=$1`,
			work.id, now, work.p.Model, work.p.fingerprint(), hold); err != nil {
			return fmt.Errorf("reserve evaluation budget: %w", err)
		}
		return nil
	})
	if err != nil {
		return attempt{}, fmt.Errorf("reserve an evaluation: %w", err)
	}
	return work, nil
}

func (s *Service) step(ctx context.Context) (bool, error) {
	if !s.config.Enabled {
		return false, nil
	}
	work, err := s.take(ctx, s.clock.Now().UTC())
	if err != nil || work.id == uuid.Nil {
		return false, err
	}
	reply, askErr := s.model.Ask(ctx, work.p.settings(), work.question)
	status, text := "failed", ""
	if askErr == nil && reply.Ending() == calls.Finished && reply.Texted && json.Valid([]byte(reply.Text)) {
		status, text = "answered", reply.Text
	}
	price, err := calls.PriceOf(work.p.Model)
	if err != nil {
		return true, fmt.Errorf("price the answer: %w", err)
	}
	used := reply.Usage
	// An uncertain charge (timeout, process death) keeps the reservation. A definite refusal by the API costs zero.
	known := askErr == nil || errors.Is(askErr, calls.ErrRejected)
	if _, err := s.db.On(ctx).ExecContext(ctx, `UPDATE eval_attempts SET status=$2,answer=$3,
 dollars=CASE WHEN $4 THEN $5 ELSE dollars END,input_tokens=$6,output_tokens=$7
 WHERE id=$1 AND status='running'`, work.id, status, text, known, price.Dollars(used),
		used.Input+used.CacheRead+used.CacheWrite, used.Output); err != nil {
		return true, fmt.Errorf("record a shadow answer: %w", err)
	}
	if askErr != nil {
		return true, ErrUnavailable
	}
	return true, nil
}

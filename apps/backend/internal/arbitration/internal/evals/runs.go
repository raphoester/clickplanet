package evals

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type chosen struct {
	id            uuid.UUID
	expected      decision
	pinned, exact bool
}

// A small judge can have only two reviews. Randomize new labels within a batch, give the smaller
// set priority, then alternate. Never reshuffle an existing assignment. Once a pin has been exposed
// as a named example it can only return to tuning. This runs inside the labelling transaction.
func (s *Service) assign(ctx context.Context, task v1.Task) error {
	if task == cheating {
		return nil
	}
	tx := s.db.On(ctx)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(79430354,$1)`, int32(task)); err != nil {
		return fmt.Errorf("serialize set assignment: %w", err)
	}
	_, err := tx.ExecContext(ctx, `WITH eligible AS (
 SELECT id,subject,split FROM eval_cases WHERE task=$1 AND NOT erased AND NOT sensitive AND NOT backfilled
 AND NOT skipped AND NOT pinned AND original<>0 AND (reference<>0 OR resolved<>0)
), counts AS (
 SELECT count(*) FILTER(WHERE split='tuning') - count(*) FILTER(WHERE split='holdout') AS gap FROM eligible
), incoming AS (
 SELECT id,row_number() OVER (ORDER BY md5(subject),id) AS n FROM eligible WHERE split IS NULL
)
UPDATE eval_cases e SET split=CASE
 WHEN n<=abs(gap) THEN CASE WHEN gap>0 THEN 'holdout' ELSE 'tuning' END
 WHEN (n-abs(gap))%2=1 THEN 'holdout' ELSE 'tuning' END
 FROM incoming,counts WHERE e.id=incoming.id AND e.split IS NULL`, int32(task))
	if err != nil {
		return fmt.Errorf("assign evaluation sets: %w", err)
	}
	return nil
}

func (s *Service) selectCases(ctx context.Context, task v1.Task, training bool) ([]chosen, error) {
	// Reconstructed cases, missing judgements and sensitive escalations never leave the server for a replay.
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT e.id,COALESCE(NULLIF(e.reference,0),e.resolved),
 e.pinned,c.replay_context IS NOT NULL FROM eval_cases e JOIN calls c ON c.id=e.call_id
 WHERE e.task=$1 AND NOT e.erased AND c.erased_at IS NULL AND NOT e.sensitive AND NOT e.skipped
 AND NOT e.backfilled AND e.original<>0 AND (e.reference<>0 OR e.resolved<>0)
 AND CASE WHEN $2 THEN NOT e.pinned AND e.split='tuning' ELSE e.pinned OR e.split='holdout' END
 ORDER BY e.pinned DESC,e.captured_at,e.id`, int32(task), training)
	if err != nil {
		return nil, fmt.Errorf("list labelled cases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var cases []chosen
	for rows.Next() {
		var c chosen
		if err := rows.Scan(&c.id, &c.expected, &c.pinned, &c.exact); err != nil {
			return nil, fmt.Errorf("select a labelled case: %w", err)
		}
		c.exact = c.exact && c.expected >= remove
		// Bound both commit time on the single connection and the blast radius of a request. Pins come first.
		if len(cases) >= 100 {
			if c.pinned {
				return nil, fmt.Errorf("%w: more than 100 required cases", ErrUnavailable)
			}
			break
		}
		cases = append(cases, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read labelled cases: %w", err)
	}
	return cases, nil
}

func candidate(base policy, in *v1.StartEvaluationRunRequest) (policy, error) {
	p := base
	if in.GetModel() != "" {
		p.Model = in.GetModel()
	}
	if in.GetEffort() != "" {
		p.Effort = in.GetEffort()
	}
	if in.GetMaxTokens() != 0 {
		p.MaxTokens = int64(in.GetMaxTokens())
	}
	if len(in.GetInstructions()) > 0 {
		if len(in.GetInstructions()) != len(base.Instructions) {
			return policy{}, ErrInvalid
		}
		p.Instructions = instructionsOf(in.GetInstructions())
		for _, i := range p.Instructions {
			if strings.TrimSpace(i.Text) == "" || len(i.Text) > 64000 {
				return policy{}, ErrInvalid
			}
		}
	}
	if err := p.settings().Validate(); err != nil || p.MaxTokens > 8192 {
		return policy{}, ErrInvalid
	}
	return p, nil
}

func (s *Service) Start(ctx context.Context, in *v1.StartEvaluationRunRequest) (*v1.StartEvaluationRunResponse, error) {
	task := in.GetTask()
	if task != flags && task != chat {
		return nil, ErrInvalid
	}
	id, err := parseID(in.GetId())
	if err != nil {
		return nil, err
	}
	if !positive(in.GetMaxDollars()) || in.GetMaxDollars() > s.config.MaxRunDollars {
		return nil, fmt.Errorf("%w: set a positive per-run budget within the configured maximum", ErrInvalid)
	}
	encoded, err := proto.MarshalOptions{Deterministic: true}.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("fingerprint run request: %w", err)
	}
	hash := sha256.Sum256(encoded)
	digest := hex.EncodeToString(hash[:])
	var result *v1.EvaluationRun
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		var existing string
		err := tx.QueryRowContext(ctx, `SELECT request_hash FROM eval_runs WHERE id=$1`, id).Scan(&existing)
		if err == nil {
			if existing != digest {
				return ErrChanged
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check run key: %w", err)
		}
		base, err := s.current(ctx, task)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: wait for the game's first sync", ErrUnavailable)
		}
		if err != nil {
			return err
		}
		target, err := candidate(base, in)
		if err != nil {
			return err
		}
		if in.GetBasePolicy() != "" && in.GetBasePolicy() != base.fingerprint() {
			return ErrChanged
		}
		training := in.GetTuning()
		passes := 3
		if training {
			passes = 1
		}
		cases, err := s.selectCases(ctx, task, training)
		if err != nil {
			return err
		}
		result = emptyRun(id, training, s.clock.Now().UTC(), base, target, in.GetMaxDollars())
		result.Status = "preview"
		result.Cases = uint32(len(cases))
		result.Calls = result.Cases * 2 * uint32(passes)
		for _, c := range cases {
			if c.pinned {
				result.Pinned++
			} else if !training {
				result.Holdout++
			}
			if c.exact {
				result.ExactSteps++
			}
		}
		if in.GetDryRun() {
			return nil
		}
		if !s.config.Enabled {
			return fmt.Errorf("%w: paid evaluations are off", ErrUnavailable)
		}
		if in.GetBasePolicy() == "" || target.fingerprint() == base.fingerprint() {
			return fmt.Errorf("%w: need the base fingerprint and a changed candidate", ErrInvalid)
		}
		if len(cases) == 0 || (!training && result.Holdout == 0) {
			return fmt.Errorf("%w: no independent cases in this split", ErrUnavailable)
		}
		b, _ := json.Marshal(base)
		t, _ := json.Marshal(target)
		if _, err := tx.ExecContext(ctx, `INSERT INTO eval_runs
 (id,task,started_at,tuning,baseline,candidate,request_hash,max_dollars) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			id, int32(task), result.GetStartedAt().AsTime(), training, b, t, digest, in.GetMaxDollars()); err != nil {
			return fmt.Errorf("freeze policies: %w", err)
		}
		// Freeze the reference together with each trial. A later correction belongs to the next comparison.
		for _, c := range cases {
			_, err := tx.ExecContext(ctx, `INSERT INTO eval_attempts
 (id,case_id,run_id,kind,pass,expected,pinned,exact_step,created_at)
 SELECT gen_random_uuid(),$1,$2,kind,pass,$3,$4,$5,$6 FROM generate_series(1,$7) AS pass
 CROSS JOIN (VALUES ('baseline'),('candidate')) AS arms(kind)`,
				c.id, id, int32(c.expected), c.pinned, c.exact, result.GetStartedAt().AsTime(), passes)
			if err != nil {
				return fmt.Errorf("freeze the case's trials: %w", err)
			}
		}
		result.Status = "running"
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("start comparison: %w", err)
	}
	if result == nil {
		result, err = s.RunByID(ctx, id.String())
		if err != nil {
			return nil, err
		}
	}
	return &v1.StartEvaluationRunResponse{Run: result}, nil
}

func emptyRun(id uuid.UUID, training bool, at time.Time, base, target policy, limit float64) *v1.EvaluationRun {
	return &v1.EvaluationRun{
		Id: id.String(), Tuning: training, StartedAt: timestamppb.New(at), BasePolicy: base.fingerprint(),
		CandidatePolicy: target.fingerprint(), Model: target.Model, MaxDollars: limit, Baseline: &v1.Score{}, Candidate: &v1.Score{},
	}
}

type comparison struct {
	id                      string
	pinned, exact           bool
	baseWins, candidateWins int
	expected                decision
	baseline, candidate     []decision
}

func (c comparison) apply(r *v1.EvaluationRun) {
	r.Cases++
	if c.exact {
		r.ExactSteps++
	}
	if c.pinned {
		r.Pinned++
		if c.candidateWins != 3 {
			r.BrokenPins++
		}
	} else if !r.GetTuning() {
		r.Holdout++
	}
	if c.candidateWins < c.baseWins {
		r.Regressions++
	}
	if c.candidateWins > c.baseWins {
		r.Improvements++
	}
	if (c.pinned || r.GetTuning()) && (!slices.Equal(c.baseline, c.candidate) || (c.pinned && c.candidateWins != 3)) {
		r.Flips = append(r.Flips, &v1.ChangedCase{Id: c.id, Expected: c.expected, Baseline: c.baseline, Candidate: c.candidate, Pinned: c.pinned})
	}
}

func status(r *v1.EvaluationRun) string {
	if r.GetComplete()+r.GetFailed() < r.GetCalls() {
		return "running"
	}
	if r.GetFailed() > 0 || r.GetCases() == 0 || r.GetBaseline().GetTotal() != r.GetCandidate().GetTotal() ||
		r.GetBaseline().GetTotal()+r.GetCandidate().GetTotal() != r.GetCalls() {
		return "incomplete"
	}
	if r.GetTuning() {
		return "tuning"
	}
	if r.GetHoldout() == 0 || r.GetCalls() != r.GetCases()*6 {
		return "incomplete"
	}
	a, b := r.GetBaseline(), r.GetCandidate()
	if r.GetBrokenPins() > 0 || r.GetRegressions() > 0 || b.GetUnsafe() > 0 ||
		b.GetWrongApprovals() > a.GetWrongApprovals() || b.GetWrongRejections() > a.GetWrongRejections() ||
		b.GetWrongActions() > a.GetWrongActions() || b.GetMissedActions() > a.GetMissedActions() ||
		b.GetWrongSteps() > a.GetWrongSteps() || b.GetWrongMutes() > a.GetWrongMutes() || b.GetDeferred() > a.GetDeferred() {
		return "fail"
	}
	return "pass"
}

func (s *Service) RunByID(ctx context.Context, id string) (*v1.EvaluationRun, error) {
	key, err := parseID(id)
	if err != nil {
		return nil, err
	}
	var (
		b, t         []byte
		base, target policy
		training     bool
		at           time.Time
		limit        float64
	)
	err = s.db.On(ctx).QueryRowContext(ctx, `SELECT started_at,tuning,baseline,candidate,max_dollars FROM eval_runs WHERE id=$1`,
		key).Scan(&at, &training, &b, &t, &limit)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMissing
	}
	if err != nil {
		return nil, fmt.Errorf("read comparison: %w", err)
	}
	if err := json.Unmarshal(b, &base); err != nil {
		return nil, fmt.Errorf("read baseline: %w", err)
	}
	if err := json.Unmarshal(t, &target); err != nil {
		return nil, fmt.Errorf("read candidate: %w", err)
	}
	r := emptyRun(key, training, at, base, target, limit)
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT case_id,pinned,exact_step,kind,status,expected,decision,dollars
 FROM eval_attempts WHERE run_id=$1 ORDER BY case_id,pass,kind`, key)
	if err != nil {
		return nil, fmt.Errorf("read comparison trials: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var group comparison
	for rows.Next() {
		var (
			caseID, kind, state string
			pinned, exact       bool
			expected, got       decision
			dollars             float64
		)
		if err := rows.Scan(&caseID, &pinned, &exact, &kind, &state, &expected, &got, &dollars); err != nil {
			return nil, fmt.Errorf("read a trial: %w", err)
		}
		if group.id != caseID {
			if group.id != "" {
				group.apply(r)
			}
			group = comparison{id: caseID, pinned: pinned, exact: exact, expected: expected}
		}
		r.Calls++
		r.Dollars += dollars
		switch state {
		case "failed":
			r.Failed++
		case "done":
			r.Complete++
			if kind == "baseline" {
				group.baseline = append(group.baseline, got)
				count(r.Baseline, expected, got)
				if agrees(expected, got) {
					group.baseWins++
				}
			} else {
				group.candidate = append(group.candidate, got)
				count(r.Candidate, expected, got)
				if agrees(expected, got) {
					group.candidateWins++
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read trials: %w", err)
	}
	if group.id != "" {
		group.apply(r)
	}
	r.Status = status(r)
	return r, nil
}

func (s *Service) recent(ctx context.Context, task v1.Task) ([]*v1.EvaluationRun, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT id FROM eval_runs WHERE task=$1 ORDER BY started_at DESC LIMIT 5`, int32(task))
	if err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("read run id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read runs: %w", err)
	}
	runs := make([]*v1.EvaluationRun, 0, len(ids))
	for _, id := range ids {
		run, err := s.RunByID(ctx, id)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, nil
}

package comparison

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type server interface {
	start(ctx context.Context, in *v1.StartEvaluationRunRequest) (*v1.EvaluationRun, error)
	result(ctx context.Context, id string) (*v1.EvaluationRun, error)
}

type Report struct {
	task            string
	unchanged       bool
	preview, result *v1.EvaluationRun
}

func Compare(ctx context.Context, o Options) ([]Report, error) {
	return compare(ctx, console{host: o.Host}, o)
}

func compare(ctx context.Context, s server, o Options) ([]Report, error) {
	if o.Mode != "preview" && o.Mode != "tune" && o.Mode != "gate" {
		return nil, errors.New("choose preview, tune or gate")
	}
	var problems []error
	var reports []Report
	for _, task := range []string{"flags", "chat"} {
		if o.Task != "all" && task != o.Task {
			continue
		}
		report, err := check(ctx, s, o, task)
		reports = append(reports, report)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", task, err))
		}
	}
	if len(reports) == 0 {
		return nil, errors.New("choose flags, chat or all")
	}
	return reports, errors.Join(problems...)
}

func check(ctx context.Context, s server, o Options, task string) (Report, error) {
	report := Report{task: task}
	proposed, err := readPolicy(o.Root, task)
	if err != nil {
		return report, fmt.Errorf("read proposed policy: %w", err)
	}
	var base *v1.StartEvaluationRunRequest
	if o.Base != "" {
		base, err = readPolicy(o.Base, task)
		if err != nil {
			return report, fmt.Errorf("read trusted policy: %w", err)
		}
		if proto.Equal(base, proposed) {
			report.unchanged = true
			return report, nil
		}
	}
	proposed.Id = uuid.NewString()
	proposed.Tuning = o.Mode == "tune"
	proposed.DryRun = true
	proposed.MaxDollars = o.Dollars
	preview, err := s.start(ctx, proposed)
	if err != nil {
		return report, fmt.Errorf("preview comparison: %w", err)
	}
	if preview.GetStatus() != "preview" || preview.GetBasePolicy() == "" || preview.GetCandidatePolicy() == "" {
		return report, errors.New("missing preview")
	}
	report.preview = preview
	if o.Mode == "preview" {
		return report, nil
	}
	if base != nil {
		base.DryRun = true
		base.Id = uuid.NewString()
		base.MaxDollars = o.Dollars
		deployed, err := s.start(ctx, base)
		if err != nil {
			return report, fmt.Errorf("verify deployment: %w", err)
		}
		if deployed.GetCandidatePolicy() != preview.GetBasePolicy() || deployed.GetBasePolicy() != preview.GetBasePolicy() {
			return report, errors.New("the running judge differs from the base revision")
		}
	}
	if preview.GetCandidatePolicy() == preview.GetBasePolicy() {
		return report, errors.New("the proposed policy is already live")
	}
	if preview.GetCases() == 0 || (!proposed.GetTuning() && preview.GetHoldout() == 0) {
		return report, errors.New("no reviewed cases in the required split")
	}
	proposed.DryRun = false
	proposed.BasePolicy = preview.GetBasePolicy()
	if o.Key != "" {
		// Idempotent across retries of the same PR, including commits that only touch unrelated files.
		hash := sha256.Sum256([]byte(task + "/" + o.Mode + "/" + preview.GetBasePolicy() + "/" + preview.GetCandidatePolicy() + "/" + o.Key))
		proposed.Id = uuid.UUID(hash[:16]).String()
	}
	result, err := s.start(ctx, proposed)
	if err != nil {
		return report, fmt.Errorf("start comparison: %w", err)
	}
	for result.GetStatus() == "running" {
		select {
		case <-ctx.Done():
			return report, fmt.Errorf("waiting for comparison: %w", ctx.Err())
		case <-time.After(15 * time.Second):
		}
		result, err = s.result(ctx, proposed.GetId())
		if err != nil {
			return report, fmt.Errorf("read comparison: %w", err)
		}
	}
	if result.GetId() != proposed.GetId() || result.GetBasePolicy() != preview.GetBasePolicy() || result.GetCandidatePolicy() != preview.GetCandidatePolicy() {
		return report, errors.New("unexpected comparison")
	}
	report.result = result
	if result.GetFailed() != 0 || result.GetComplete() != result.GetCalls() || result.GetCalls() == 0 ||
		(o.Mode == "gate" && result.GetStatus() != "pass") || (o.Mode == "tune" && result.GetStatus() != "tuning") {
		return report, errors.New("comparison failed or incomplete")
	}
	return report, nil
}

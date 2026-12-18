// Package reviewclient is the client side of the private arbitration protocol. Each judge publishes
// its own observations and interprets shadow answers through its own pure decision code.
package reviewclient

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"connectrpc.com/connect"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type Client interface {
	SyncEvaluations(context.Context, *connect.Request[v1.SyncEvaluationsRequest]) (*connect.Response[v1.SyncEvaluationsResponse], error)
}

type Runner struct {
	Client       Client
	Logger       *slog.Logger
	Task         v1.Task
	Instructions []*v1.Instruction
	Schema       string
	Observe      func(context.Context, *v1.SyncEvaluationsResponse) ([]*v1.Observation, error)
	Project      func(*v1.ToProject) (v1.Decision, string)
}

func (r Runner) Name() string {
	return "evaluation-" + strings.ToLower(strings.TrimPrefix(r.Task.String(), "TASK_"))
}

func (r Runner) Run(ctx context.Context) {
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		deadline, cancel := context.WithTimeout(ctx, 10*time.Second)
		busy, err := r.Sync(deadline)
		cancel()
		if err != nil && ctx.Err() == nil {
			r.Logger.Warn("could not synchronize evaluation facts", slog.String("task", r.Task.String()), slog.String("error", err.Error()))
		}
		delay := 30 * time.Second
		if busy && err == nil {
			delay = 2 * time.Second
		}
		timer.Reset(delay)
	}
}

// Read work afresh after every failure. Observations upsert by subject and grades only move from answered to done.
func (r Runner) Sync(ctx context.Context) (bool, error) {
	req := &v1.SyncEvaluationsRequest{Task: r.Task, Instructions: r.Instructions, AnswerSchema: r.Schema}
	res, err := r.Client.SyncEvaluations(ctx, connect.NewRequest(req))
	if err != nil {
		return false, fmt.Errorf("read evaluation work: %w", err)
	}
	work := res.Msg
	req.Observations, err = r.Observe(ctx, work)
	if err != nil {
		return false, fmt.Errorf("read decisions: %w", err)
	}
	for _, a := range work.GetAnswers() {
		d, why := r.Project(a)
		reason := []rune(strings.ReplaceAll(why, "\x00", ""))
		req.Projections = append(req.Projections, &v1.Projection{AttemptId: a.GetAttemptId(), Decision: d, Reason: string(reason[:min(len(reason), 500)])})
	}
	if len(req.Observations)+len(req.Projections) == 0 {
		return false, nil
	}
	next, err := r.Client.SyncEvaluations(ctx, connect.NewRequest(req))
	if err != nil {
		return false, fmt.Errorf("save evaluation facts: %w", err)
	}
	return len(next.Msg.GetSubjects()) > 0 || len(next.Msg.GetAnswers()) > 0 || len(req.Projections) > 0, nil
}

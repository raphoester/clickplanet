package prune_ban_history_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/ban_history/usecases/prune_ban_history_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var now = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

type pruner struct {
	cutoffs []time.Time
}

func (p *pruner) DeleteBefore(_ context.Context, cutoff time.Time) (int64, error) {
	p.cutoffs = append(p.cutoffs, cutoff)
	return 3, nil
}

func TestTheHistoryIsPrunedPastTheRetention(t *testing.T) {
	history := &pruner{}

	deleted, err := prune_ban_history_usecase.New(90*24*time.Hour, cptime.NewFixedClock(now), history).Execute(t.Context())
	require.NoError(t, err)

	assert.Equal(t, int64(3), deleted)
	assert.Equal(t, []time.Time{now.Add(-90 * 24 * time.Hour)}, history.cutoffs)
}

type countingExecutor struct {
	calls chan struct{}
}

func (c countingExecutor) Execute(context.Context) (int64, error) {
	c.calls <- struct{}{}
	return 0, nil
}

func TestTheRunnerPrunesAtStartThenEveryIntervalUntilStopped(t *testing.T) {
	executor := countingExecutor{calls: make(chan struct{}, 10)}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		prune_ban_history_usecase.NewRunner(10*time.Millisecond, executor).Run(ctx)
		close(done)
	}()

	<-executor.calls
	<-executor.calls
	cancel()

	assert.Eventually(t, func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}, time.Second, time.Millisecond)
}

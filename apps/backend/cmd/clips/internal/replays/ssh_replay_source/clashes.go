package ssh_replay_source

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

const clashCount = `timeout 15 docker exec cp-postgres psql -U clickplanet -d clickplanet -tAc "SELECT count(*) FROM clashes.clashes WHERE phase IN ('locking', 'locked', 'playing')"`

func (s *Source) WaitForClashes(ctx context.Context, logger *slog.Logger) {
	waitForClashes(ctx, logger, s.ask)
}

func waitForClashes(ctx context.Context, logger *slog.Logger, ask func(context.Context, string) ([]byte, error)) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	for {
		count, err := inPlay(ctx, ask)
		if err != nil {
			logger.Warn("could not count the clashes in play, fetching anyway", slog.Any("error", err))
			return
		}
		if count == 0 {
			return
		}
		logger.Info("waiting for clashes to finish", slog.Uint64("clashes", count))
		select {
		case <-ctx.Done():
			logger.Warn("clash wait ended, fetching anyway", slog.Uint64("clashes", count))
			return
		case <-time.After(10 * time.Second):
		}
	}
}

func inPlay(ctx context.Context, ask func(context.Context, string) ([]byte, error)) (uint64, error) {
	raw, err := ask(ctx, clashCount)
	if err != nil {
		return 0, err
	}
	count, err := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid clash count: %w", err)
	}
	return count, nil
}

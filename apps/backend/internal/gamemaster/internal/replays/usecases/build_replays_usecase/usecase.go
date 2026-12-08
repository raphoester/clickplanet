package build_replays_usecase

import (
	"context"
	"fmt"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
)

type Plans interface {
	Plan(ctx context.Context) (moments.Plan, error)
}

type Store interface {
	Built(ctx context.Context) ([]replays.Part, error)
	Keep(ctx context.Context, part replays.Part, key replays.Key) error
}

// Histories is planet's map of a window, read from its whole ledger.
type Histories interface {
	History(ctx context.Context, frames replays.Frames) (*planetv1.MapHistory, error)
}

type Bucket interface {
	Write(ctx context.Context, part replays.Part, history *planetv1.MapHistory) (replays.Key, error)
}

type Executor interface {
	Execute(ctx context.Context) ([]replays.Part, error)
}

// Planet reads its whole ledger for one caller at a time, 10 minutes at most from its turn.
const buildTimeout = time.Hour

func New(plans Plans, store Store, histories Histories, bucket Bucket) *UseCase {
	return &UseCase{plans: plans, store: store, histories: histories, bucket: bucket}
}

// UseCase builds each part of the sealed seasons with no snapshot, one after the other.
type UseCase struct {
	plans     Plans
	store     Store
	histories Histories
	bucket    Bucket
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) ([]replays.Part, error) {
	plan, err := u.plans.Plan(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to plan the seasons: %w", err)
	}
	built, err := u.store.Built(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store names the read.
	}
	var done []replays.Part
	for _, due := range replays.DueOf(plan.Sealed(), built) {
		if err := u.build(ctx, due); err != nil {
			return done, err
		}
		done = append(done, due.Part)
	}
	return done, nil
}

func (u *UseCase) build(ctx context.Context, due replays.Due) error {
	ctx, cancel := context.WithTimeout(ctx, buildTimeout)
	defer cancel()

	history, err := u.histories.History(ctx, due.Frames)
	if err != nil {
		return err //nolint:wrapcheck // the adapter names the window.
	}
	key, err := u.bucket.Write(ctx, due.Part, history)
	if err != nil {
		return err //nolint:wrapcheck // the bucket names the season.
	}
	return u.store.Keep(ctx, due.Part, key) //nolint:wrapcheck // the store names the season.
}

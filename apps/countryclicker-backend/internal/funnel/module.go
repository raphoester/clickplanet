// Package funnel keeps what the funnel's reads need (docs/funnel.md): each arrival and where it came from, the page's
// heartbeats, and the steps a guest reaches in a match. The matches report their steps through Steps.
package funnel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/generated/proto/funnel/v1/funnelv1connect"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/funnelv1controller"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/postgres_visit_store"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/prune"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/visit"
	"github.com/raphoester/countryclicker-backend/internal/guests"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

const moduleName = "funnel"

type Step string

const (
	FirstClick         = Step(visit.FirstClick)
	TenClicks          = Step(visit.TenClicks)
	MatchStarted       = Step(visit.MatchStarted)
	MatchFinished      = Step(visit.MatchFinished)
	Rematched          = Step(visit.Rematched)
	RematchStarted     = Step(visit.RematchStarted)
	BombDropped        = Step(visit.BombDropped)
	KnockedOut         = Step(visit.KnockedOut)
	EndedLastStanding  = Step(visit.EndedLastStanding)
	ChatMessage        = Step(visit.ChatMessage)
	StoppedCountdown   = Step(visit.StoppedCountdown)
	RestartedCountdown = Step(visit.RestartedCountdown)
	StartedNow         = Step(visit.StartedNow)
	ChangedSettings    = Step(visit.ChangedSettings)
	BoxLooted          = Step(visit.BoxLooted)
	SpreadUsed         = Step(visit.SpreadUsed)
	EncloseUsed        = Step(visit.EncloseUsed)
	VirusUsed          = Step(visit.VirusUsed)
	ShieldPlaced       = Step(visit.ShieldPlaced)
	RefillUsed         = Step(visit.RefillUsed)
)

// Steps is how the matches report a guest's step. Ready once the module is built: a step before that is dropped.
type Steps struct {
	steps *visit.Steps
}

// Reached is the guest's step in match, played by humans guests.
func (s *Steps) Reached(guest string, step Step, match uuid.UUID, humans int, at time.Time) {
	if s.steps == nil {
		return
	}
	id, err := uuid.Parse(guest)
	if err != nil {
		return
	}
	s.steps.Reach(visit.Reached{Guest: id, Step: visit.Step(step), Match: match, Humans: humans, At: at})
}

// Played is the board match started on.
func (s *Steps) Played(match uuid.UUID, board string, at time.Time) {
	if s.steps == nil {
		return
	}
	s.steps.Play(visit.Played{Match: match, Board: board, At: at})
}

type Module struct {
	config  Config
	callers *guests.Callers
	steps   *Steps
}

func New(config Config, callers *guests.Callers) *Module {
	return &Module{config: config, callers: callers, steps: &Steps{}}
}

func (m *Module) Steps() *Steps {
	return m.steps
}

func (m *Module) Bootstrap() cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:       moduleName,
		Enabled:    true,
		DiSequence: m.build,
	}
}

func (m *Module) build(ctx context.Context, props cpbootstrap.Props) error {
	db := cppg.New(m.config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the funnel to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", m.config.Database.Schema, err)
	}

	store := postgres_visit_store.New(db)
	steps := visit.NewSteps(store, props.Logger)
	storage := m.config.Storage.withDefaults()
	// Not a closer: closers run before the steps' last flush.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, steps,
		prune.NewRunner(store, storage.BeatRetention, storage.PruneInterval, time.Now, props.Logger)))
	m.steps.steps = steps
	arriveLimiter := cpratelimit.New("funnel arrive limiter", arriveLimiterOf(m.config.ArriveLimiter), cptime.SystemClock{})
	props.Runners.Add(arriveLimiter)
	beatLimiter := cpratelimit.New("funnel beat limiter", beatLimiterOf(m.config.BeatLimiter), cptime.SystemClock{})
	props.Runners.Add(beatLimiter)

	service := funnelv1controller.Service{Callers: guestIDs{callers: m.callers}, Store: store, Now: time.Now}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return funnelv1connect.NewFunnelServiceHandler(service, options...)
	},
		funnelv1controller.NewArriveRateLimitInterceptor(arriveLimiter),
		funnelv1controller.NewBeatRateLimitInterceptor(beatLimiter),
	); err != nil {
		return fmt.Errorf("failed to mount funnel.v1.FunnelService: %w", err)
	}

	props.Logger.Info("funnel built",
		slog.String("schema", m.config.Database.Schema),
		slog.Duration("beatRetention", storage.BeatRetention),
	)
	return nil
}

type guestIDs struct {
	callers *guests.Callers
}

func (g guestIDs) GuestOf(ctx context.Context, header http.Header) (uuid.UUID, error) {
	caller, err := g.callers.CallerOf(ctx, header)
	if errors.Is(err, guests.ErrUnknownCaller) {
		return uuid.UUID{}, fmt.Errorf("%w: %w", funnelv1controller.ErrUnknownCaller, err)
	}
	if err != nil {
		return uuid.UUID{}, err //nolint:wrapcheck // the guests module names why.
	}
	return uuid.UUID(caller.ID), nil
}

const (
	defaultBeatRetention = 30 * 24 * time.Hour
	defaultPruneInterval = time.Hour

	defaultArrivalsPerSecond = 0.5
	defaultArrivalBurst      = 20
	defaultBeatsPerSecond    = 2
	defaultBeatBurst         = 60
)

type Storage struct {
	BeatRetention time.Duration
	PruneInterval time.Duration
}

func (s Storage) withDefaults() Storage {
	if s.BeatRetention <= 0 {
		s.BeatRetention = defaultBeatRetention
	}
	if s.PruneInterval <= 0 {
		s.PruneInterval = defaultPruneInterval
	}
	return s
}

func arriveLimiterOf(limiter cpratelimit.Config) cpratelimit.Config {
	if limiter.PerSecond <= 0 {
		limiter.PerSecond = defaultArrivalsPerSecond
	}
	if limiter.Burst <= 0 {
		limiter.Burst = defaultArrivalBurst
	}
	return limiter
}

func beatLimiterOf(limiter cpratelimit.Config) cpratelimit.Config {
	if limiter.PerSecond <= 0 {
		limiter.PerSecond = defaultBeatsPerSecond
	}
	if limiter.Burst <= 0 {
		limiter.Burst = defaultBeatBurst
	}
	return limiter
}

type Config struct {
	Database cppg.Config

	Storage Storage

	ArriveLimiter cpratelimit.Config
	BeatLimiter   cpratelimit.Config
}

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("funnel.database: %w", err)
	}
	return nil
}

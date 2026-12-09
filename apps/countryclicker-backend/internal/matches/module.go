// Package matches is the game: public rooms guests share, that wait 60 seconds, bots that fill them, ten minutes of
// clicks on one board, the result, and the rematch in the same room. The matches play in memory, kept in postgres
// every few seconds: a deploy pauses them.
package matches

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/generated/proto/matches/v1/matchesv1connect"
	"github.com/raphoester/countryclicker-backend/internal/funnel"
	"github.com/raphoester/countryclicker-backend/internal/guests"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/matchesv1controller"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/observer"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/postgres_room_store"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/postgres_rules_store"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/log_keep"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/log_rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/prom_keep"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/prom_rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

const moduleName = "matches"

var (
	// ErrNoRoom is a room the server does not hold.
	ErrNoRoom = errors.New("no such room")
	// ErrNotMember is a guest with no seat in the room, or one kicked from it.
	ErrNotMember = errors.New("the guest has no seat in the room")
)

// Members tells the other modules who is in a room. Ready once the module is built.
type Members struct {
	rooms *rooms.Rooms
}

// MemberOf is the match the guest is in, in room: the room's match, or the result it shows, with how many guests it
// has. A guest kicked from the room is no member.
func (m *Members) MemberOf(room uuid.UUID, guest string) (uuid.UUID, int, error) {
	if m.rooms == nil {
		return uuid.UUID{}, 0, errors.New("the matches module is not built")
	}
	id, humans, err := m.rooms.Member(match.ID(room), guest)
	switch {
	case errors.Is(err, rooms.ErrNoRoom):
		return uuid.UUID{}, 0, fmt.Errorf("%w: %w", ErrNoRoom, err)
	case errors.Is(err, rooms.ErrKicked), errors.Is(err, match.ErrNotSeated):
		return uuid.UUID{}, 0, fmt.Errorf("%w: %w", ErrNotMember, err)
	case err != nil:
		return uuid.UUID{}, 0, err //nolint:wrapcheck // the rooms name why.
	}
	return uuid.UUID(id), humans, nil
}

type Module struct {
	config  Config
	callers *guests.Callers
	renames *guests.Renames
	steps   *funnel.Steps
	members *Members
}

func New(config Config, callers *guests.Callers, renames *guests.Renames, steps *funnel.Steps) *Module {
	return &Module{config: config, callers: callers, renames: renames, steps: steps, members: &Members{}}
}

// Members is how the other modules read who is in a room.
func (m *Module) Members() *Members {
	return m.members
}

func (m *Module) Bootstrap() cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:       moduleName,
		Enabled:    true,
		DiSequence: m.build,
	}
}

func (m *Module) build(ctx context.Context, props cpbootstrap.Props) error {
	grounds, err := loadGrounds()
	if err != nil {
		return err
	}

	db := cppg.New(m.config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the matches to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", m.config.Database.Schema, err)
	}

	store := postgres_rules_store.Remembering(postgres_rules_store.New(db), time.Now, props.Logger)
	if _, err := store.InForce(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to read the rules: %w", err)
	}

	kept := log_keep.New(prom_keep.New(postgres_room_store.New(db), props.Metrics), props.Logger)
	all := rooms.New(grounds, m.config.maxRooms(), time.Now, milestones{steps: m.steps},
		observer.New(props.Logger, props.Metrics), kept)
	if err := all.Load(ctx, props.Logger); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to resume the rooms: %w", err)
	}
	m.renames.Listen(func(id guests.GuestID, name string) { all.Rename(id.String(), name) })
	m.members.rooms = all
	observer.CountRooms(all, props.Metrics)
	// Not a closer: closers run before the runner's last keep.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, all.Runner()))

	roomLimiter := cpratelimit.New("room limiter", m.config.rateLimiter(), cptime.SystemClock{})
	props.Runners.Add(roomLimiter)
	clickLimiter := cpratelimit.New("click limiter", m.config.clickLimiter(), cptime.SystemClock{})
	props.Runners.Add(clickLimiter)

	service := matchesv1controller.Service{
		Callers:   players{callers: m.callers},
		Rules:     store,
		Rooms:     log_rooms.New(prom_rooms.New(all, props.Metrics), props.Logger),
		Heartbeat: props.Server.StreamHeartbeat,
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return matchesv1connect.NewMatchServiceHandler(service, options...)
	},
		matchesv1controller.NewRateLimitInterceptor(cpconnect.CountRefusals(roomLimiter, "rooms", props.Metrics)),
		matchesv1controller.NewClickRateLimitInterceptor(cpconnect.CountRefusals(clickLimiter, "clicks", props.Metrics)),
	); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to mount matches.v1.MatchService: %w", err)
	}

	props.Logger.Info("matches built",
		slog.Int("boards", len(grounds)),
		slog.Int("max_rooms", m.config.maxRooms()),
	)
	return nil
}

// loadGrounds loads the board of every map size: a room plays any of them, and the boot resumes a room on its own.
func loadGrounds() ([]*ground.Ground, error) {
	var grounds []*ground.Ground
	for _, size := range rules.Sizes() {
		name, err := size.Board()
		if err != nil {
			return nil, fmt.Errorf("failed to name the %s map's board: %w", size, err)
		}
		board, err := cpboards.Named(cpboards.Files(), name)
		if err != nil {
			return nil, fmt.Errorf("failed to read the board of the %s map: %w", size, err)
		}
		g, err := ground.Load(board)
		if err != nil {
			return nil, fmt.Errorf("failed to load the board %s: %w", name, err)
		}
		grounds = append(grounds, g)
	}
	return grounds, nil
}

type milestones struct {
	steps *funnel.Steps
}

func (m milestones) Played(id match.ID, board string, at time.Time) {
	m.steps.Played(uuid.UUID(id), board, at)
}

func (m milestones) Reached(guest string, milestone rooms.Milestone, id match.ID, humans int, at time.Time) {
	switch milestone {
	case rooms.FirstClick:
		m.steps.Reached(guest, funnel.FirstClick, uuid.UUID(id), humans, at)
	case rooms.TenClicks:
		m.steps.Reached(guest, funnel.TenClicks, uuid.UUID(id), humans, at)
	case rooms.MatchStarted:
		m.steps.Reached(guest, funnel.MatchStarted, uuid.UUID(id), humans, at)
	case rooms.MatchFinished:
		m.steps.Reached(guest, funnel.MatchFinished, uuid.UUID(id), humans, at)
	case rooms.Rematched:
		m.steps.Reached(guest, funnel.Rematched, uuid.UUID(id), humans, at)
	case rooms.RematchStarted:
		m.steps.Reached(guest, funnel.RematchStarted, uuid.UUID(id), humans, at)
	case rooms.BombDropped:
		m.steps.Reached(guest, funnel.BombDropped, uuid.UUID(id), humans, at)
	case rooms.KnockedOut:
		m.steps.Reached(guest, funnel.KnockedOut, uuid.UUID(id), humans, at)
	case rooms.EndedLastStanding:
		m.steps.Reached(guest, funnel.EndedLastStanding, uuid.UUID(id), humans, at)
	case rooms.StoppedCountdown:
		m.steps.Reached(guest, funnel.StoppedCountdown, uuid.UUID(id), humans, at)
	case rooms.RestartedCountdown:
		m.steps.Reached(guest, funnel.RestartedCountdown, uuid.UUID(id), humans, at)
	case rooms.StartedNow:
		m.steps.Reached(guest, funnel.StartedNow, uuid.UUID(id), humans, at)
	case rooms.ChangedSettings:
		m.steps.Reached(guest, funnel.ChangedSettings, uuid.UUID(id), humans, at)
	case rooms.BoxLooted:
		m.steps.Reached(guest, funnel.BoxLooted, uuid.UUID(id), humans, at)
	case rooms.SpreadUsed:
		m.steps.Reached(guest, funnel.SpreadUsed, uuid.UUID(id), humans, at)
	case rooms.EncloseUsed:
		m.steps.Reached(guest, funnel.EncloseUsed, uuid.UUID(id), humans, at)
	case rooms.VirusUsed:
		m.steps.Reached(guest, funnel.VirusUsed, uuid.UUID(id), humans, at)
	case rooms.ShieldPlaced:
		m.steps.Reached(guest, funnel.ShieldPlaced, uuid.UUID(id), humans, at)
	case rooms.RefillUsed:
		m.steps.Reached(guest, funnel.RefillUsed, uuid.UUID(id), humans, at)
	}
}

type players struct {
	callers *guests.Callers
}

func (p players) PlayerOf(ctx context.Context, header http.Header) (match.Player, error) {
	caller, err := p.callers.CallerOf(ctx, header)
	if errors.Is(err, guests.ErrUnknownCaller) {
		return match.Player{}, fmt.Errorf("%w: %w", matchesv1controller.ErrUnknownCaller, err)
	}
	if err != nil {
		return match.Player{}, err //nolint:wrapcheck // the guests module names why.
	}
	return match.Player{Guest: caller.ID.String(), Name: caller.Name}, nil
}

const (
	defaultMaxRooms = 200

	defaultPerSecond      = 20
	defaultBurst          = 100
	defaultClickPerSecond = 100
	defaultClickBurst     = 1000
)

type Config struct {
	Database cppg.Config

	// The most matches the process holds at once. Default: 200.
	MaxRooms int

	RateLimiter  cpratelimit.Config
	ClickLimiter cpratelimit.Config
}

func (c Config) rateLimiter() cpratelimit.Config {
	limiter := c.RateLimiter
	if limiter.PerSecond <= 0 {
		limiter.PerSecond = defaultPerSecond
	}
	if limiter.Burst <= 0 {
		limiter.Burst = defaultBurst
	}
	return limiter
}

func (c Config) clickLimiter() cpratelimit.Config {
	limiter := c.ClickLimiter
	if limiter.PerSecond <= 0 {
		limiter.PerSecond = defaultClickPerSecond
	}
	if limiter.Burst <= 0 {
		limiter.Burst = defaultClickBurst
	}
	return limiter
}

func (c Config) maxRooms() int {
	if c.MaxRooms <= 0 {
		return defaultMaxRooms
	}
	return c.MaxRooms
}

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("matches.database: %w", err)
	}
	return nil
}

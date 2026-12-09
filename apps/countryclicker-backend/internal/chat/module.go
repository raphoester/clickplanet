// Package chat is a room's chat (docs/chat.md): one per room, the lobby included, kept across its rematches, for the
// guests with a seat in it. ClickPlanet's chat, copied and trimmed to one room channel: the rate limit, the length, the
// banned phrases, the reports and the 30 days' retention with the senders' addresses.
package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/generated/proto/chat/v1/chatv1connect"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/chatv1controller"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/feed"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/log_reports"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/postgres_message_store"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/prune"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/removals"
	"github.com/raphoester/countryclicker-backend/internal/funnel"
	"github.com/raphoester/countryclicker-backend/internal/guests"
	"github.com/raphoester/countryclicker-backend/internal/matches"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

const moduleName = "chat"

type Module struct {
	config  Config
	callers *guests.Callers
	members *matches.Members
	steps   *funnel.Steps
}

func New(config Config, callers *guests.Callers, members *matches.Members, steps *funnel.Steps) *Module {
	return &Module{config: config, callers: callers, members: members, steps: steps}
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
		return fmt.Errorf("failed to connect the chat to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", m.config.Database.Schema, err)
	}

	storage := m.config.Storage.withDefaults()
	store := postgres_message_store.New(db)
	room := feed.New()
	// Not a closer: closers run before the runners stop.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger,
		prune.NewRunner(store, storage.Retention, storage.PruneInterval, time.Now, props.Logger),
		removals.NewRunner(store, room, storage.RemovalInterval, props.Logger)))
	limiter := cpratelimit.New("chat message limiter", m.config.RateLimiter, cptime.SystemClock{})
	props.Runners.Add(limiter)
	reportLimiter := cpratelimit.New("chat report limiter", reportLimiterOf(m.config.ReportLimiter), cptime.SystemClock{})
	props.Runners.Add(reportLimiter)
	historyLimiter := cpratelimit.New("chat history limiter", historyLimiterOf(m.config.HistoryLimiter), cptime.SystemClock{})
	props.Runners.Add(historyLimiter)

	service := chatv1controller.Service{
		Callers:   callers{callers: m.callers},
		Members:   members{members: m.members},
		Steps:     steps{steps: m.steps},
		Store:     log_reports.New(store, props.Logger),
		Feed:      room,
		Limits:    message.NewLimits(0, message.Banned()),
		Window:    message.NewWindow(storage.HistorySize, storage.Retention),
		Now:       time.Now,
		Heartbeat: props.Server.StreamHeartbeat,
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return chatv1connect.NewChatServiceHandler(service, options...)
	},
		chatv1controller.NewRateLimitInterceptor(cpconnect.CountRefusals(limiter, "chat_messages", props.Metrics)),
		chatv1controller.NewReportRateLimitInterceptor(cpconnect.CountRefusals(reportLimiter, "chat_reports", props.Metrics)),
		chatv1controller.NewHistoryRateLimitInterceptor(cpconnect.CountRefusals(historyLimiter, "chat_history", props.Metrics)),
	); err != nil {
		return fmt.Errorf("failed to mount chat.v1.ChatService: %w", err)
	}

	props.Logger.Info("chat built",
		slog.String("schema", m.config.Database.Schema),
		slog.Duration("retention", storage.Retention),
	)
	return nil
}

type callers struct {
	callers *guests.Callers
}

func (c callers) CallerOf(ctx context.Context, header http.Header) (chatv1controller.Caller, error) {
	caller, err := c.callers.CallerOf(ctx, header)
	if errors.Is(err, guests.ErrUnknownCaller) {
		return chatv1controller.Caller{}, fmt.Errorf("%w: %w", chatv1controller.ErrUnknownCaller, err)
	}
	if err != nil {
		return chatv1controller.Caller{}, err //nolint:wrapcheck // the guests module names why.
	}
	return chatv1controller.Caller{Guest: message.Guest(caller.ID), Name: caller.Name}, nil
}

type members struct {
	members *matches.Members
}

func (m members) MemberOf(room message.Room, guest message.Guest) (uuid.UUID, int, error) {
	match, humans, err := m.members.MemberOf(uuid.UUID(room), guest.String())
	switch {
	case errors.Is(err, matches.ErrNoRoom):
		return uuid.UUID{}, 0, fmt.Errorf("%w: %w", chatv1controller.ErrNoRoom, err)
	case errors.Is(err, matches.ErrNotMember):
		return uuid.UUID{}, 0, fmt.Errorf("%w: %w", chatv1controller.ErrNotMember, err)
	case err != nil:
		return uuid.UUID{}, 0, err //nolint:wrapcheck // the matches module names why.
	}
	return match, humans, nil
}

type steps struct {
	steps *funnel.Steps
}

func (s steps) Sent(guest message.Guest, match uuid.UUID, humans int, at time.Time) {
	s.steps.Reached(guest.String(), funnel.ChatMessage, match, humans, at)
}

const (
	defaultHistorySize     = 200
	defaultRetention       = 30 * 24 * time.Hour
	defaultPruneInterval   = time.Hour
	defaultRemovalInterval = 5 * time.Second

	defaultReportsPerSecond = 1.0 / 60
	defaultReportBurst      = 3
	defaultHistoryPerSecond = 2
	defaultHistoryBurst     = 30
)

type Storage struct {
	// The newest messages a room shows. Default: 200, ClickPlanet's.
	HistorySize int
	// How long a message is kept, with its sender's address. Default: 720h, ClickPlanet's.
	Retention time.Duration
	// How often the prune runs. Default: 1h.
	PruneInterval   time.Duration
	RemovalInterval time.Duration
}

func (s Storage) withDefaults() Storage {
	if s.HistorySize <= 0 {
		s.HistorySize = defaultHistorySize
	}
	if s.Retention <= 0 {
		s.Retention = defaultRetention
	}
	if s.PruneInterval <= 0 {
		s.PruneInterval = defaultPruneInterval
	}
	if s.RemovalInterval <= 0 {
		s.RemovalInterval = defaultRemovalInterval
	}
	return s
}

func reportLimiterOf(limiter cpratelimit.Config) cpratelimit.Config {
	if limiter.PerSecond <= 0 {
		limiter.PerSecond = defaultReportsPerSecond
	}
	if limiter.Burst <= 0 {
		limiter.Burst = defaultReportBurst
	}
	return limiter
}

func historyLimiterOf(limiter cpratelimit.Config) cpratelimit.Config {
	if limiter.PerSecond <= 0 {
		limiter.PerSecond = defaultHistoryPerSecond
	}
	if limiter.Burst <= 0 {
		limiter.Burst = defaultHistoryBurst
	}
	return limiter
}

type Config struct {
	Database cppg.Config

	Storage Storage

	// SendMessage's bucket per caller's scope. ClickPlanet's: 0.33 a second, 5 in hand.
	RateLimiter    cpratelimit.Config
	ReportLimiter  cpratelimit.Config
	HistoryLimiter cpratelimit.Config
}

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("chat.database: %w", err)
	}
	return nil
}

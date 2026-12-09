// Package guests is who plays: a guest named by a token the page keeps in its localStorage and sends as
// X-Session-Token, with a generated name it may change. No sign-in. The other modules read the caller through Callers,
// and hear a new name through Renames.
package guests

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/generated/proto/guests/v1/guestsv1connect"
	"github.com/raphoester/countryclicker-backend/internal/guests/internal/guest"
	"github.com/raphoester/countryclicker-backend/internal/guests/internal/guestsv1controller"
	"github.com/raphoester/countryclicker-backend/internal/guests/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/guests/internal/postgres_guest_store"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

const moduleName = "guests"

// ErrUnknownCaller is a call whose token names no guest.
var ErrUnknownCaller = errors.New("the call's token names no guest")

type GuestID uuid.UUID

func (id GuestID) String() string {
	return uuid.UUID(id).String()
}

type Caller struct {
	ID   GuestID
	Name string
}

// Callers reads who made a call, from its X-Session-Token. Ready once the module is built.
type Callers struct {
	directory *guest.Directory
}

func (c *Callers) CallerOf(ctx context.Context, header http.Header) (Caller, error) {
	if c.directory == nil {
		return Caller{}, errors.New("the guests module is not built")
	}
	token := header.Get(cpconnect.SessionHeader)
	if token == "" {
		return Caller{}, ErrUnknownCaller
	}
	g, err := c.directory.ByToken(ctx, guest.Token(token))
	if errors.Is(err, guest.ErrUnknown) {
		return Caller{}, ErrUnknownCaller
	}
	if err != nil {
		return Caller{}, fmt.Errorf("failed to read the caller: %w", err)
	}
	return Caller{ID: GuestID(g.ID), Name: string(g.Name)}, nil
}

// Renames tells the other modules each guest's new name. They listen as they build; a name set before goes to no one.
type Renames struct {
	mu        sync.Mutex
	listeners []func(id GuestID, name string)
}

func (r *Renames) Listen(listener func(id GuestID, name string)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.listeners = append(r.listeners, listener)
}

func (r *Renames) Renamed(id guest.ID, name guest.Name) {
	r.mu.Lock()
	listeners := slices.Clone(r.listeners)
	r.mu.Unlock()
	for _, listener := range listeners {
		listener(GuestID(id), string(name))
	}
}

type Module struct {
	config  Config
	callers *Callers
	renames *Renames
}

func New(config Config) *Module {
	return &Module{config: config, callers: &Callers{}, renames: &Renames{}}
}

// Callers is how the other modules read the caller of a call.
func (m *Module) Callers() *Callers {
	return m.callers
}

// Renames is how the other modules hear a guest's new name.
func (m *Module) Renames() *Renames {
	return m.renames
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
		return fmt.Errorf("failed to connect the guests to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", m.config.Database.Schema, err)
	}
	props.Closers.Add("guests postgres", db.Close)

	store := postgres_guest_store.New(db)
	directory := guest.NewDirectory(store, cptime.SystemClock{})
	props.Runners.Add(directory)
	m.callers.directory = directory
	limiter := cpratelimit.New("guest limiter", m.config.rateLimiter(), cptime.SystemClock{})
	props.Runners.Add(limiter)

	service := guestsv1controller.Service{Store: store, Directory: directory, Renames: m.renames, Now: time.Now}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return guestsv1connect.NewGuestServiceHandler(service, options...)
	}, guestsv1controller.NewRateLimitInterceptor(cpconnect.CountRefusals(limiter, "guests", props.Metrics))); err != nil {
		return fmt.Errorf("failed to mount guests.v1.GuestService: %w", err)
	}

	props.Logger.Info("guests built", slog.String("schema", m.config.Database.Schema))
	return nil
}

const (
	defaultPerSecond = 0.2
	defaultBurst     = 30
)

type Config struct {
	Database cppg.Config

	RateLimiter cpratelimit.Config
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

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("guests.database: %w", err)
	}
	return nil
}

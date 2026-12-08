// Package guests is who plays: a guest named by a token the page keeps in its localStorage and sends as
// X-Session-Token, with a generated name. No sign-in. The other modules read the caller through Callers.
package guests

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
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

type Module struct {
	config  Config
	callers *Callers
}

func New(config Config) *Module {
	return &Module{config: config, callers: &Callers{}}
}

// Callers is how the other modules read the caller of a call.
func (m *Module) Callers() *Callers {
	return m.callers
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
	directory := guest.NewDirectory(store)
	m.callers.directory = directory

	service := guestsv1controller.Service{Store: store, Directory: directory, Now: time.Now}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return guestsv1connect.NewGuestServiceHandler(service, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount guests.v1.GuestService: %w", err)
	}

	props.Logger.Info("guests built", slog.String("schema", m.config.Database.Schema))
	return nil
}

type Config struct {
	Database cppg.Config
}

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("guests.database: %w", err)
	}
	return nil
}

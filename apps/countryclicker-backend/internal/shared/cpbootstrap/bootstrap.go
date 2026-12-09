// Package cpbootstrap is ClickPlanet's, trimmed to what Country Clicker serves: one public listener with its metrics,
// the modules' runners and closers, the error net, the drain and the boot id. No admin, console or internal listener.
package cpbootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cphttpserver"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpprom"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpsecrets"
)

type Module struct {
	Name string

	Enabled bool

	DiSequence func(ctx context.Context, props Props) error
}

type Props struct {
	Logger *slog.Logger

	Server ServerConfig

	Metrics prometheus.Registerer

	RPC     RPCRegistrar
	Runners RunnerRegistrar
	Closers CloserRegistrar
}

type RPCRegistrar interface {
	Mount(build ServiceBuilder, interceptors ...connect.Interceptor) error
}

type ServiceBuilder func(options ...connect.HandlerOption) (string, http.Handler)

type RunnerRegistrar interface {
	Add(runner Runner)
}

type Runner interface {
	Name() string
	Run(ctx context.Context)
}

type CloserRegistrar interface {
	Add(name string, close func() error)
}

type ServerConfig struct {
	BindAddress string

	StreamHeartbeat time.Duration

	StartupTimeout time.Duration

	// Every origin the page is served from: the game has two domains and one API host.
	AllowedOrigins []string
}

func (c ServerConfig) Validate() error {
	if c.BindAddress == "" {
		return errors.New("httpServer.bindAddress is empty")
	}

	if len(c.AllowedOrigins) == 0 {
		return errors.New("httpServer.allowedOrigins is empty: set it to the frontend's origins")
	}
	for _, origin := range c.AllowedOrigins {
		if err := validateOrigin(origin); err != nil {
			return err
		}
	}

	return nil
}

func validateOrigin(origin string) error {
	parsed, err := url.Parse(origin)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
		parsed.String() != parsed.Scheme+"://"+parsed.Host {
		return fmt.Errorf(
			"httpServer.allowedOrigins holds %q, which is not an origin: want scheme://host[:port], with no path and not \"*\"",
			origin,
		)
	}

	return nil
}

type Options struct {
	Server ServerConfig

	ShutdownTimeout time.Duration

	Logger *slog.Logger

	Modules []Module
}

const (
	defaultStartupTimeout  = time.Minute
	defaultShutdownTimeout = 5 * time.Second
)

type listenFunc func(ctx context.Context, network, address string) (net.Listener, error)

func Run(ctx context.Context, options Options) error {
	return run(ctx, options, (&net.ListenConfig{}).Listen)
}

func run(ctx context.Context, options Options, listen listenFunc) error {
	options = options.withDefaults()

	if !slices.ContainsFunc(options.Modules, func(m Module) bool { return m.Enabled }) {
		return errors.New("the process serves nothing: every module it was given is off")
	}

	metrics := cpprom.NewRegistry()
	errorNet := cpconnect.NewErrorInterceptor(options.Logger)

	draining, drain := context.WithCancel(context.Background())
	defer drain()

	routes := newRPCRoutes(errorNet, newDrainInterceptor(draining))
	runners := newRunnerRegistry()
	closers := newCloserRegistry()

	boot, err := cpsecrets.RandomHex()
	if err != nil {
		return fmt.Errorf("failed to draw the boot id: %w", err)
	}

	if err := buildModules(ctx, options, metrics, routes, runners, closers); err != nil {
		return err
	}

	router := http.NewServeMux()
	routes.mountOn(router, cphttpserver.MiddlewareStack(
		cphttpserver.NewLoggingMiddleware(options.Logger),
		cphttpserver.NewCorsMiddleware(options.Server.AllowedOrigins),
		cphttpserver.NewBootMiddleware(boot),
		cphttpserver.IPReaderMiddleware,
	))
	mountMetrics(router, metrics, options.Logger)

	public, err := listen(context.Background(), "tcp", options.Server.BindAddress)
	if err != nil {
		return fmt.Errorf("failed to listen on httpServer.bindAddress %q: %w", options.Server.BindAddress, err)
	}

	return serve(ctx, options, public, router, drain, runners, closers)
}

func buildModules(
	ctx context.Context,
	options Options,
	metrics *prometheus.Registry,
	routes *rpcRoutes,
	runners *runnerRegistry,
	closers *closerRegistry,
) error {
	ctx, cancel := context.WithTimeout(ctx, options.Server.StartupTimeout)
	defer cancel()

	for _, module := range options.Modules {
		if !module.Enabled {
			options.Logger.Info("module disabled", slog.String("module", module.Name))
			continue
		}

		before := runners.count()

		err := module.DiSequence(ctx, Props{
			Logger:  options.Logger,
			Server:  options.Server,
			Metrics: metrics,
			RPC:     routes.forModule(module.Name),
			Runners: runners,
			Closers: closers,
		})
		if err != nil {
			return fmt.Errorf("failed to build the %s module: %w", module.Name, err)
		}

		options.Logger.Debug("module built",
			slog.String("module", module.Name),
			slog.Int("runners", runners.count()-before),
		)
	}

	return nil
}

func (o Options) withDefaults() Options {
	if o.Server.StartupTimeout <= 0 {
		o.Server.StartupTimeout = defaultStartupTimeout
	}
	if o.ShutdownTimeout <= 0 {
		o.ShutdownTimeout = defaultShutdownTimeout
	}
	return o
}

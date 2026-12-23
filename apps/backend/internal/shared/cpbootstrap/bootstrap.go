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

	"github.com/prometheus/client_golang/prometheus"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cphttpserver"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpprom"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsecrets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsessionverifier"
)

type Module struct {
	Name string

	Enabled bool

	DiSequence func(ctx context.Context, props Props) error
}

type Props struct {
	Logger  *slog.Logger
	Metrics prometheus.Registerer

	Server ServerConfig

	RPC RPCRegistrar
	// A plain http.Handler on the public listener, beside the services, for what no page calls: a mail's one-click
	// unsubscribe. No CORS, no boot header.
	HTTP    HTTPRegistrar
	Runners RunnerRegistrar
	Closers CloserRegistrar

	AdminRPC  RPCRegistrar
	AdminHTTP HTTPRegistrar
	Admin     Dialer

	InternalRPC RPCRegistrar
	Internal    Dialer

	// The click token's check, one for the whole process: it asks auth for the verifying key once, on the first token.
	Sessions cpconnect.SessionVerifier
}

type Dialer interface {
	Dial() (connect.HTTPClient, string, error)
}

type HTTPRegistrar interface {
	Handle(pattern string, handler http.Handler) error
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

	ConsoleBindAddress string

	AdminBindAddress string

	InternalBindAddress string

	AllowedOrigin string
}

func (c ServerConfig) Validate() error {
	if c.BindAddress == "" {
		return errors.New("httpServer.bindAddress is empty")
	}

	if err := validateOrigin(c.AllowedOrigin); err != nil {
		return err
	}

	if c.ConsoleBindAddress != "" && !isLoopback(c.ConsoleBindAddress) {
		return fmt.Errorf(
			"httpServer.consoleBindAddress %q is not a loopback host:port: the admin services have no authentication",
			c.ConsoleBindAddress,
		)
	}

	if c.AdminBindAddress != "" && !hostPort(c.AdminBindAddress) {
		return fmt.Errorf("httpServer.adminBindAddress %q is not a host:port", c.AdminBindAddress)
	}

	if c.InternalBindAddress != "" && !isLoopback(c.InternalBindAddress) {
		return fmt.Errorf(
			"httpServer.internalBindAddress %q is not a loopback host:port: its callers are trusted",
			c.InternalBindAddress,
		)
	}

	return nil
}

func validateOrigin(origin string) error {
	if origin == "" {
		return errors.New("httpServer.allowedOrigin is empty: set it to the frontend's origin")
	}

	parsed, err := url.Parse(origin)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
		parsed.String() != parsed.Scheme+"://"+parsed.Host {
		return fmt.Errorf(
			"httpServer.allowedOrigin %q is not an origin: want scheme://host[:port], with no path and not \"*\"",
			origin,
		)
	}

	return nil
}

func hostPort(address string) bool {
	_, port, err := net.SplitHostPort(address)
	return err == nil && port != ""
}

func isLoopback(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}

	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type Options struct {
	Server ServerConfig

	ShutdownTimeout time.Duration

	Logger *slog.Logger

	Modules []Module

	AdminGate Gate
}

// What the admin services sit behind on the admin listener: they have no authentication of their own.
type Gate struct {
	Middlewares  []func(http.Handler) http.Handler
	Interceptors []connect.Interceptor
}

func (g Gate) empty() bool {
	return len(g.Interceptors) == 0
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

	drainNet := newDrainInterceptor(draining)
	routes := newRPCRoutes(errorNet, drainNet)
	adminRoutes := newRPCRoutes(errorNet, drainNet)
	internalRoutes := newRPCRoutes(errorNet, drainNet)
	publicHTTP := newHTTPHandlers("public")
	adminHTTP := newHTTPHandlers("admin")
	runners := newRunnerRegistry()
	closers := newCloserRegistry()

	boot, err := cpsecrets.RandomHex()
	if err != nil {
		return fmt.Errorf("failed to draw the boot id: %w", err)
	}

	registrars := registrars{
		routes: routes, http: publicHTTP, admin: adminRoutes, adminHTTP: adminHTTP, internal: internalRoutes,
	}
	if err := buildModules(ctx, options, metrics, registrars, runners, closers); err != nil {
		return err
	}

	router := http.NewServeMux()
	routes.mountOn(router, cphttpserver.MiddlewareStack(
		cphttpserver.StripSessionCookies,
		cphttpserver.NewLoggingMiddleware(options.Logger),
		cphttpserver.IPReaderMiddleware,
		cphttpserver.NewCorsMiddleware(options.Server.AllowedOrigin),
		cphttpserver.NewBootMiddleware(boot),
	))
	if err := publicHTTP.mountOn(router, cphttpserver.MiddlewareStack(
		cphttpserver.NewLoggingMiddleware(options.Logger),
		cphttpserver.IPReaderMiddleware,
	)); err != nil {
		return err
	}
	mountMetrics(router, metrics, options.Logger)

	sides, err := listenSides(options, listen, adminRoutes, adminHTTP, internalRoutes)
	if err != nil {
		return err
	}

	public, err := listen(context.Background(), "tcp", options.Server.BindAddress)
	if err != nil {
		closeSides(sides)
		return fmt.Errorf("failed to listen on httpServer.bindAddress %q: %w", options.Server.BindAddress, err)
	}

	return serve(ctx, options, public, router, sides, drain, runners, closers)
}

func listenSides(options Options, listen listenFunc, adminRoutes *rpcRoutes, adminHTTP *httpHandlers, internalRoutes *rpcRoutes) ([]*sideServer, error) {
	opens := []func() (*sideServer, error){
		func() (*sideServer, error) {
			return listenLoopback(options, listen, "console", "consoleBindAddress", options.Server.ConsoleBindAddress, adminRoutes)
		},
		func() (*sideServer, error) {
			return listenAdmin(options, listen, adminRoutes, adminHTTP)
		},
		func() (*sideServer, error) {
			return listenLoopback(options, listen, "internal", "internalBindAddress", options.Server.InternalBindAddress, internalRoutes)
		},
	}

	var sides []*sideServer
	for _, open := range opens {
		side, err := open()
		if err != nil {
			closeSides(sides)
			return nil, err
		}
		if side != nil {
			sides = append(sides, side)
		}
	}

	return sides, nil
}

func closeSides(sides []*sideServer) {
	for _, side := range sides {
		_ = side.listener.Close()
	}
}

type registrars struct {
	routes    *rpcRoutes
	http      *httpHandlers
	admin     *rpcRoutes
	adminHTTP *httpHandlers
	internal  *rpcRoutes
}

func buildModules(
	ctx context.Context,
	options Options,
	metrics *prometheus.Registry,
	registrars registrars,
	runners *runnerRegistry,
	closers *closerRegistry,
) error {
	ctx, cancel := context.WithTimeout(ctx, options.Server.StartupTimeout)
	defer cancel()

	internal := internalDialer{address: options.Server.InternalBindAddress}
	sessions := cpsessionverifier.New(internal, options.Logger)

	for _, module := range options.Modules {
		if !module.Enabled {
			options.Logger.Info("module disabled", slog.String("module", module.Name))
			continue
		}

		before := runners.count()

		err := module.DiSequence(ctx, Props{
			Logger:      options.Logger,
			Metrics:     metrics,
			Server:      options.Server,
			RPC:         registrars.routes.forModule(module.Name),
			HTTP:        registrars.http.forModule(module.Name),
			AdminRPC:    registrars.admin.forModule(module.Name),
			AdminHTTP:   registrars.adminHTTP.forModule(module.Name),
			Admin:       adminDialer{address: options.Server.AdminBindAddress},
			InternalRPC: registrars.internal.forModule(module.Name),
			Internal:    internal,
			Sessions:    sessions,
			Runners:     runners,
			Closers:     closers,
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

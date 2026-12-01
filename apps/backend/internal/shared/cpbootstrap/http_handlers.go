package cpbootstrap

import (
	"errors"
	"fmt"
	"net"
	"net/http"

	"connectrpc.com/connect"
)

type httpHandler struct {
	module  string
	pattern string
	handler http.Handler
}

// The plain handlers of one listener, the public one or the admin one: what is served there says who may call it.
type httpHandlers struct {
	listener string
	handlers []httpHandler
}

func newHTTPHandlers(listener string) *httpHandlers {
	return &httpHandlers{listener: listener, handlers: nil}
}

func (a *httpHandlers) forModule(module string) HTTPRegistrar {
	return moduleHTTPHandlers{module: module, handlers: a}
}

func (a *httpHandlers) mountOn(router *http.ServeMux, middlewares func(http.Handler) http.Handler) error {
	for _, mounted := range a.handlers {
		if err := a.handle(router, mounted.pattern, middlewares(mounted.handler)); err != nil {
			return fmt.Errorf("module %s: %w", mounted.module, err)
		}
	}

	return nil
}

// The router panics on a pattern that conflicts with one it holds.
func (a *httpHandlers) handle(router *http.ServeMux, pattern string, handler http.Handler) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("cannot serve %q on the %s listener: %v", pattern, a.listener, recovered)
		}
	}()

	router.Handle(pattern, handler)
	return nil
}

type moduleHTTPHandlers struct {
	module   string
	handlers *httpHandlers
}

func (m moduleHTTPHandlers) Handle(pattern string, handler http.Handler) error {
	listener := m.handlers.listener
	if pattern == "" || handler == nil {
		return fmt.Errorf("module %s handed the %s listener an empty pattern or a nil handler", m.module, listener)
	}
	for _, mounted := range m.handlers.handlers {
		if mounted.pattern == pattern {
			return fmt.Errorf("module %s claims %q on the %s listener, which %s already serves", m.module, pattern, listener, mounted.module)
		}
	}

	m.handlers.handlers = append(m.handlers.handlers, httpHandler{module: m.module, pattern: pattern, handler: handler})
	return nil
}

type adminDialer struct {
	address string
}

// An unspecified host listens on loopback too, which is what this process dials.
func (d adminDialer) Dial() (connect.HTTPClient, string, error) {
	if d.address == "" {
		return nil, "", errors.New("httpServer.adminBindAddress is empty: there is no admin listener to call")
	}

	host, port, err := net.SplitHostPort(d.address)
	if err != nil {
		return nil, "", fmt.Errorf("httpServer.adminBindAddress %q is not a host:port: %w", d.address, err)
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}

	return internalClient, "http://" + net.JoinHostPort(host, port), nil
}

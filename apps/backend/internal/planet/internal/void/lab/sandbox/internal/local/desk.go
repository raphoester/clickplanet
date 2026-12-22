// Package local hosts the normal operator panel and rehearsal handlers in
// isolation. There is deliberately no address flag or public bind mode.
package local

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/control_void_rehearsal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_void_front_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_void_rehearsal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/strike_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type Assets struct {
	Player, Desk, Style []byte
}

func Load(args []string) (Assets, error) {
	if len(args) != 2 {
		return Assets{}, errors.New("use npm run void:shared from apps/frontend")
	}
	var a Assets
	for name, dst := range map[string]*[]byte{args[0]: &a.Player, filepath.Join(args[1], "desk.js"): &a.Desk, filepath.Join(args[1], "desk.css"): &a.Style} {
		body, err := os.ReadFile(name) //nolint:gosec // Local build arguments only, read before binding the listener.
		if err != nil {
			return Assets{}, fmt.Errorf("read %s: %w", name, err)
		}
		*dst = body
	}
	if !bytes.Contains(a.Player, []byte(`{"api":"","sitekey":""}`)) {
		return Assets{}, errors.New("the local player build must use only this loopback origin")
	}
	return a, nil
}

func Serve(ctx context.Context, assets Assets, room *rehearsal.Room) error {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen locally: %w", err)
	}
	host, operator := ln.Addr().String(), rand.Text()
	server := &http.Server{
		Handler:           handler(host, operator, assets, room),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second,
	}
	life, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); room.Run(life) }()
	defer func() { cancel(); <-done }()
	stop := context.AfterFunc(life, func() { _ = server.Close() })
	defer stop()
	log.Printf("ClickPlanet · Void rehearsal\nOpen the local desk http://%s/#%s\nUse Invite players, then Open player view. Press Ctrl+C to stop.", host, operator)
	if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve rehearsal: %w", err)
	}
	return nil
}

const index = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>ClickPlanet · Void rehearsal</title><link rel="stylesheet" href="/desk.css"></head><body><main class="page" id="root"></main><script src="/desk.js"></script></body></html>`

func handler(host, operator string, assets Assets, room *rehearsal.Room) http.Handler {
	mux := http.NewServeMux()
	identity := "void_player_" + rand.Text()
	serve := func(kind string, body []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", kind)
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("GET /{$}", serve("text/html; charset=utf-8", []byte(index)))
	mux.HandleFunc("GET /desk.js", serve("text/javascript; charset=utf-8", assets.Desk))
	mux.HandleFunc("GET /desk.css", serve("text/css; charset=utf-8", assets.Style))
	mux.HandleFunc("GET /join", func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie(identity); err != nil {
			// This throwaway practice identity has no account or operator privileges.
			http.SetCookie(w, &http.Cookie{Name: identity, Value: rand.Text(), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode}) //nolint:gosec // The isolated HTTP listener only binds to 127.0.0.1.
		}
		serve("text/html; charset=utf-8", assets.Player)(w, r)
	})
	rpc := func(path string, admin bool, call http.Handler) {
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Origin") != "http://"+host {
				http.Error(w, "local origin required", http.StatusForbidden)
				return
			}
			if admin {
				if r.Header.Get("X-Void-Operator") != operator {
					http.Error(w, "operator required", http.StatusForbidden)
					return
				}
			} else {
				cookie, err := r.Cookie(identity)
				if err != nil || len(cookie.Value) != 26 {
					http.Error(w, "open the local invitation first", http.StatusUnauthorized)
					return
				}
				r = r.WithContext(cpctx.AddAccountToContext(r.Context(), cookie.Value))
			}
			call.ServeHTTP(w, r)
		})
	}
	const (
		status  = planetv1connect.AdminServiceGetVoidRehearsalProcedure
		control = planetv1connect.AdminServiceControlVoidRehearsalProcedure
		front   = planetv1connect.ClickServiceGetVoidFrontProcedure
		strike  = planetv1connect.ClickServiceStrikeVoidProcedure
	)
	rpc(status, true, connect.NewUnaryHandler(status, get_void_rehearsal_handler.New(room).GetVoidRehearsal))
	rpc(control, true, connect.NewUnaryHandler(control, control_void_rehearsal_handler.New(room).ControlVoidRehearsal))
	rpc(front, false, connect.NewUnaryHandler(front, get_void_front_handler.New(room).GetVoidFront))
	rpc(strike, false, connect.NewUnaryHandler(strike, strike_void_handler.New(room).StrikeVoid))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; frame-ancestors 'none'; base-uri 'none'")
		if r.Host != host {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

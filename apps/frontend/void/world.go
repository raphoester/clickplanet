// Command world connects the regular /play page to a disposable local API.
// Only world.sh starts it, with the names of its own two empty containers.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "start this helper with npm run void:world")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	if err := run(ctx, os.Args[1], os.Args[2]); err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Reserve distinct loopback ports for the API, its internal listeners, Vite
// and the desk. A busy port must fail startup, never silently change origins.
func reserve(ctx context.Context, n int) ([]string, error) {
	var hosts []string
	for range n {
		ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		defer ln.Close()
		hosts = append(hosts, ln.Addr().String())
	}
	return hosts, nil
}

func port(ctx context.Context, name, service string) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", "port", name, service+"/tcp").Output()
	if err != nil {
		return "", err
	}
	host, p, err := net.SplitHostPort(strings.TrimSpace(string(out)))
	if err != nil || host != "127.0.0.1" {
		return "", fmt.Errorf("expected a disposable loopback %s", name)
	}
	return p, nil
}

func configure(ctx context.Context, dir, run string, host []string) error {
	pg, err := port(ctx, run+"-pg", "5432")
	if err != nil {
		return err
	}
	redis, err := port(ctx, run+"-redis", "6379")
	if err != nil {
		return err
	}
	source, err := os.ReadFile("../backend/cmd/api/example.yaml")
	if err != nil {
		return err
	}
	seed := make([]byte, 32)
	if _, err := rand.Read(seed); err != nil {
		return err
	}
	config := strings.NewReplacer(
		"0.0.0.0:8080", host[0], "127.0.0.1:8081", host[1], "127.0.0.1:8082", host[2],
		"adminBindAddress: \"\"", "adminBindAddress: "+host[3],
		"localhost:5173", host[4], "localhost:5174", host[5],
		"host: localhost", "host: 127.0.0.1", "port: \"5432\"", "port: \""+pg+"\"",
		"localhost:6379", "127.0.0.1:"+redis,
		"vpnBlocklist:\n  enabled: true", "vpnBlocklist:\n  enabled: false",
		"auth:\n  enabled: false", "auth:\n  enabled: true",
		"admin:\n    origin: \"\"", "admin:\n    origin: http://"+host[5]+"\n    google: {clientId: local, clientSecret: local}",
		"\n  secret: \"\"\n  ttl:", "\n  secret: \""+hex.EncodeToString(seed)+"\"\n  ttl:",
		"tagSalt: \"\"", "tagSalt: "+rand.Text(),
	).Replace(string(source))
	for _, expected := range []string{"bindAddress: " + host[0], "adminBindAddress: " + host[3], "allowedOrigin: http://" + host[4],
		"origin: http://" + host[5], "host: 127.0.0.1", "port: \"" + pg + "\"", "address: 127.0.0.1:" + redis} {
		if !strings.Contains(config, expected) {
			return fmt.Errorf("local configuration needs %q", expected)
		}
	}
	return os.WriteFile(filepath.Join(dir, "local.yaml"), []byte(config), 0600)
}

func ready(ctx context.Context, address string, exited <-chan error) error {
	limit, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	for {
		c, err := (&net.Dialer{Timeout: time.Second}).DialContext(limit, "tcp4", address)
		if err == nil {
			return c.Close()
		}
		select {
		case err := <-exited:
			return fmt.Errorf("process stopped before %s was ready: %v", address, err)
		case <-limit.Done():
			return limit.Err()
		case <-time.After(150 * time.Millisecond):
		}
	}
}

// Seed one short-lived operator only in this run's fresh database. Use
// the ordinary admin gate and keep the cookie out of the player's browser.
func seedOperator(ctx context.Context, run, cookie string) error {
	sum := sha256.Sum256([]byte(cookie))
	create := fmt.Sprintf(`WITH local AS (
		INSERT INTO auth.accounts (id, created_at, last_seen_at, operator)
		VALUES (gen_random_uuid(), now(), now(), true) RETURNING id
	) INSERT INTO auth.admin_sessions (token_hash, account_id, created_at, expires_at)
	SELECT decode('%x', 'hex'), id, now(), now() + interval '12 hours' FROM local;`, sum)
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", run+"-pg", "psql", "-U", "postgres", "-v", "ON_ERROR_STOP=1")
	cmd.Stdin, cmd.Stderr = strings.NewReader(create), os.Stderr
	return cmd.Run()
}

// Match the real coast and tile identifiers used by the Void lab. This
// listener and credential exist only in the blank disposable stack.
func earthTwo(ctx context.Context, admin, origin, cookie string) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+admin+"/planet.v1.AdminService/SwitchBoard",
		strings.NewReader(`{"map":"world","board":"earth-2"}`))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("Origin", "http://"+origin)
	req.Header.Set("Cookie", "cp_admin="+cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		reason, _ := io.ReadAll(io.LimitReader(resp.Body, 240))
		return fmt.Errorf("select local Earth 2: %s %s", resp.Status, reason)
	}
	return nil
}

func desk(dir, host, admin, key, cookie string) http.Handler {
	upstream := &url.URL{Scheme: "http", Host: admin}
	proxy := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(upstream)
		r.Out.Header.Del("X-Void-Operator")
		r.Out.Header.Set("Origin", "http://"+host)
		r.Out.Header.Set("Cookie", "cp_admin="+cookie)
	}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		if r.Host != host {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case "/favicon.ico":
			w.WriteHeader(http.StatusNoContent)
		case "/world":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><title>Local Void · ClickPlanet</title><link rel="stylesheet" href="/desk.css"><main style="width:min(1120px,94%);margin:24px auto"><div id="root"></div></main><script src="/desk.js"></script>`)
		case "/desk.js", "/desk.css":
			http.ServeFile(w, r, filepath.Join(dir, filepath.Base(r.URL.Path)))
		case "/planet.v1.AdminService/GetWorldVoid", "/planet.v1.AdminService/ControlWorldVoid",
			"/planet.v1.AdminService/TopPlayers", "/planet.v1.AdminService/GrantCharges":
			if r.Method != http.MethodPost || r.Header.Get("X-Void-Operator") != key || r.Header.Get("Origin") != "http://"+host {
				http.Error(w, "use the private local desk link", http.StatusForbidden)
				return
			}
			proxy.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
}

func run(parent context.Context, dir, run string) error {
	ctx, cancel := context.WithCancel(parent)
	var processes sync.WaitGroup
	defer func() { cancel(); processes.Wait() }()
	host, err := reserve(ctx, 6)
	if err != nil {
		return err
	}
	if err := configure(ctx, dir, run, host); err != nil {
		return err
	}
	// Wait for the final postgres listener (the initialization server
	// listens on a Unix socket only).
	for i := 0; ; i++ {
		if exec.CommandContext(ctx, "docker", "exec", run+"-pg", "pg_isready", "-h", "127.0.0.1", "-U", "postgres").Run() == nil {
			break
		}
		if i >= 60 || ctx.Err() != nil {
			return errors.New("local PostgreSQL did not start")
		}
		time.Sleep(250 * time.Millisecond)
	}

	log, err := os.Create(filepath.Join(dir, "api.log"))
	if err != nil {
		return err
	}
	defer log.Close()
	exited := make(chan error, 3)
	api := exec.CommandContext(ctx, filepath.Join(dir, "api"), "-config", filepath.Join(dir, "local.yaml"))
	api.Dir, api.Env = "../backend", []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir}
	api.Stderr, api.Stdout = os.Stderr, log
	if err := api.Start(); err != nil {
		return err
	}
	processes.Go(func() { exited <- api.Wait() })
	if err := ready(ctx, host[3], exited); err != nil {
		if ctx.Err() == nil {
			_, _ = log.Seek(0, io.SeekStart)
			_, _ = io.Copy(os.Stderr, log)
		}
		return err
	}
	cookie, key := rand.Text(), rand.Text()
	if err := seedOperator(ctx, run, cookie); err != nil {
		return err
	}
	if err := earthTwo(ctx, host[3], host[5], cookie); err != nil {
		return err
	}
	server := &http.Server{Addr: host[5], Handler: desk(dir, host[5], host[3], key, cookie), ReadHeaderTimeout: 5 * time.Second}
	defer server.Close()
	go func() { exited <- server.ListenAndServe() }()

	_, p, _ := net.SplitHostPort(host[4])
	vite := exec.CommandContext(ctx, "node_modules/.bin/vite", "--host", "127.0.0.1", "--port", p, "--strictPort", "--logLevel", "warn")
	vite.Env = append(os.Environ(), "VITE_API_BASE_URL=http://"+host[0], "VITE_LOCAL_WORLD=1", "VITE_TURNSTILE_SITEKEY=", "VITE_FAKE_BACKEND=", "VITE_KLIPY_KEY=")
	vite.Stdout, vite.Stderr = os.Stdout, os.Stderr
	if err := vite.Start(); err != nil {
		return err
	}
	processes.Go(func() { exited <- vite.Wait() })
	if err := ready(ctx, host[4], exited); err != nil {
		return err
	}
	fmt.Printf("\nPlay     http://%s/play\nOperator http://%s/world#%s\n\nPreview the eruption, then confirm Start live event. Ctrl+C discards this local world.\n", host[4], host[5], key)
	select {
	case err := <-exited:
		return err
	case <-ctx.Done():
		return nil
	}
}

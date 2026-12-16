//go:build testing

// Package cppgtest is apart from cppg so that only the test binaries that start a container pay testcontainers' init.
package cppgtest

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

const (
	image    = "public.ecr.aws/docker/library/postgres:16-alpine"
	password = "postgres"
)

type Database struct {
	config cppg.Config
}

func (d Database) ConfigFor(schema string) cppg.Config {
	config := d.config
	config.Schema = schema
	return config
}

func (d Database) OpenSchema(t testing.TB, schema string, migrations fs.FS) *cppg.Postgres {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	client := cppg.New(d.ConfigFor(schema))
	require.NoError(t, client.ConnectCtx(ctx), "failed to open the test schema")
	t.Cleanup(func() { _ = client.Close() })
	require.NoError(t, client.Migrate(ctx, migrations), "failed to migrate the test schema")

	return client
}

type Server struct {
	Database

	databases atomic.Int64
}

func StartServer(t testing.TB) *Server {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	server := &Server{}
	require.NoError(t, server.start(ctx), "failed to start the test postgres")

	return server
}

func (s *Server) Run(m *testing.M) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	err := s.start(ctx)
	cancel()
	if err != nil {
		log.Fatalf("failed to start the test postgres: %v", err)
	}

	m.Run()
}

func (s *Server) CreateDatabase(t testing.TB) Database {
	t.Helper()

	return s.createDatabase(t, "template1")
}

func (s *Server) OpenNewSchema(t testing.TB, schema string, migrations fs.FS) *cppg.Postgres {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	template, err := s.migrateTemplate(ctx, schema, migrations)
	require.NoError(t, err, "failed to migrate the template of schema %s", schema)

	return s.createDatabase(t, template).OpenSchema(t, schema, migrations)
}

func (s *Server) createDatabase(t testing.TB, template string) Database {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	name := fmt.Sprintf("%s_%d", s.config.DBName, s.databases.Add(1))
	admin, err := s.admin(ctx)
	require.NoError(t, err, "failed to reach the test postgres")
	defer func() { _ = admin.Close() }()
	_, err = admin.ExecContext(ctx, "CREATE DATABASE "+pq.QuoteIdentifier(name)+" TEMPLATE "+pq.QuoteIdentifier(template))
	require.NoError(t, err, "failed to create the test database")

	config := s.config
	config.DBName = name
	return Database{config: config}
}

func (s *Server) migrateTemplate(ctx context.Context, schema string, migrations fs.FS) (string, error) {
	sum, err := sumOf(migrations)
	if err != nil {
		return "", err
	}
	template := "template_" + schema + "_" + hex.EncodeToString(sum[:6])
	building := template + "_building"

	admin, err := s.admin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = admin.Close() }()
	conn, err := admin.Conn(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to hold a connection to the test postgres: %w", err)
	}
	defer func() { _ = conn.Close() }()

	key := int64(binary.BigEndian.Uint64(sum[:8])) //nolint:gosec // a lock key, any bits.
	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", key); err != nil {
		return "", fmt.Errorf("failed to lock the template %s: %w", template, err)
	}
	defer func() { _, _ = conn.ExecContext(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", key) }()

	var exists bool
	if err := conn.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", template).
		Scan(&exists); err != nil {
		return "", fmt.Errorf("failed to look for the template %s: %w", template, err)
	}
	if exists {
		return template, nil
	}

	if _, err := conn.ExecContext(ctx, "DROP DATABASE IF EXISTS "+pq.QuoteIdentifier(building)+" WITH (FORCE)"); err != nil {
		return "", fmt.Errorf("failed to drop the half-built template %s: %w", building, err)
	}
	if _, err := conn.ExecContext(ctx, "CREATE DATABASE "+pq.QuoteIdentifier(building)); err != nil {
		return "", fmt.Errorf("failed to create the template %s: %w", building, err)
	}
	config := s.config
	config.DBName, config.Schema = building, schema
	client := cppg.New(config)
	if err := client.ConnectCtx(ctx); err != nil {
		return "", fmt.Errorf("failed to open the template %s: %w", building, err)
	}
	err = client.Migrate(ctx, migrations)
	_ = client.Close()
	if err != nil {
		return "", fmt.Errorf("failed to migrate the template %s: %w", building, err)
	}
	if _, err := conn.ExecContext(ctx,
		"ALTER DATABASE "+pq.QuoteIdentifier(building)+" RENAME TO "+pq.QuoteIdentifier(template)); err != nil {
		return "", fmt.Errorf("failed to name the template %s: %w", template, err)
	}

	return template, nil
}

func sumOf(migrations fs.FS) ([sha256.Size]byte, error) {
	hash := sha256.New()
	err := fs.WalkDir(migrations, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(migrations, path)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", path, err)
		}
		_, _ = fmt.Fprintf(hash, "%s\x00%d\x00", path, len(content))
		_, _ = hash.Write(content)
		return nil
	})
	if err != nil {
		return [sha256.Size]byte{}, fmt.Errorf("failed to read the migrations: %w", err)
	}
	return [sha256.Size]byte(hash.Sum(nil)), nil
}

func (s *Server) admin(ctx context.Context) (*sql.DB, error) {
	address := url.URL{
		Scheme: "postgres", User: url.UserPassword(s.config.User, s.config.Password),
		Host: net.JoinHostPort(s.config.Host, s.config.Port), Path: "/postgres", RawQuery: "sslmode=disable",
	}
	db, err := sql.Open("postgres", address.String())
	if err != nil {
		return nil, fmt.Errorf("failed to open the test postgres: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to reach the test postgres: %w", err)
	}
	return db, nil
}

// The reaper removes the container a run's packages share once none holds it, and one may start as it goes.
func (s *Server) start(ctx context.Context) error {
	var err error
	for range 3 {
		if err = s.startOnce(ctx); err == nil {
			return nil
		}
		time.Sleep(time.Second)
	}
	return err
}

func (s *Server) startOnce(ctx context.Context) error {
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Name:         "cppgtest-" + testcontainers.SessionID(),
			Image:        image,
			ExposedPorts: []string{"5432/tcp"},
			Env:          map[string]string{"POSTGRES_PASSWORD": password},
			Cmd: []string{
				"postgres", "-c", "max_connections=1000", "-c", "fsync=off", "-c", "synchronous_commit=off",
				"-c", "full_page_writes=off",
			},
			WaitingFor: wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(time.Minute),
		},
		Started: true,
		Reuse:   true,
	})
	if err != nil {
		return fmt.Errorf("failed to start postgres container: %w", err)
	}

	endpoint, err := container.PortEndpoint(ctx, "5432", "")
	if err != nil {
		return fmt.Errorf("failed to get the test postgres endpoint: %w", err)
	}

	host, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		return fmt.Errorf("failed to split host and port: %w", err)
	}

	s.config = cppg.Config{
		Host:     host,
		Port:     port,
		User:     "postgres",
		Password: password,
		DBName:   "postgres",
		SSLMode:  "disable",
	}

	name := "test_" + strings.ToLower(rand.Text()[:16])
	admin, err := s.admin(ctx)
	if err != nil {
		return fmt.Errorf("failed to reach the test postgres: %w", err)
	}
	defer func() { _ = admin.Close() }()
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+pq.QuoteIdentifier(name)); err != nil {
		return fmt.Errorf("failed to create the test database: %w", err)
	}
	s.config.DBName = name
	return nil
}

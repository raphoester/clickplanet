package main

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpconfigs"
)

const psqlSessions = 10

func TestEveryConfigTheRepoShipsIsValid(t *testing.T) {
	t.Setenv("POSTGRES_PASSWORD", "not-real")

	for _, path := range []string{"../../../../deploy/vps/countryclicker.yaml", "../../../../deploy/countryclicker.yaml"} {
		var config Config
		require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile(path)), path)
	}
}

// The box's postgres serves ClickPlanet's pools and Country Clicker's: both sums, and room for psql, under its limit.
func TestTheProductionPoolsOfBothGamesLeaveRoomForPsqlUnderMaxConnections(t *testing.T) {
	pools := 0
	for _, path := range []string{"../../../../deploy/vps/backend.yaml", "../../../../deploy/vps/countryclicker.yaml"} {
		config := loadYAML(t, path)
		for _, key := range config.Keys() {
			block, ok := strings.CutSuffix(key, "database.host")
			if !ok {
				continue
			}
			maxOpen := block + "database.pool.maxOpenConns"
			require.True(t, config.Exists(maxOpen), "%s in %s is unbounded, so the sum below is no bound", maxOpen, path)
			pools += config.Int(maxOpen)
		}
	}

	assert.LessOrEqual(t, pools+psqlSessions, maxConnections(t, "../../../../deploy/vps/docker-compose.yaml"),
		"a psql session past max_connections is \"too many clients\" for every flush")
}

// Caddy answers 404 for a path it does not list, and the client reads a 404 as a service the server does not offer.
func TestCaddyRoutesEveryPublicService(t *testing.T) {
	caddyfile, err := os.ReadFile("../../../../deploy/vps/caddy/Caddyfile")
	require.NoError(t, err)
	_, site, found := strings.Cut(string(caddyfile), "{$COUNTRYCLICKER_API_DOMAIN} {")
	require.True(t, found, "the Caddyfile has no site for Country Clicker's API")

	pkg := regexp.MustCompile(`(?m)^package ([a-z0-9.]+);`)
	service := regexp.MustCompile(`(?m)^service ([A-Za-z]+) \{`)
	var public []string
	protos := os.DirFS("../../../../countryclicker/proto")
	require.NoError(t, fs.WalkDir(protos, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".proto") {
			return err
		}
		source, err := fs.ReadFile(protos, path)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", path, err)
		}
		named := pkg.FindSubmatch(source)
		for _, found := range service.FindAllSubmatch(source, -1) {
			public = append(public, string(named[1])+"."+string(found[1]))
		}
		return nil
	}))
	require.NotEmpty(t, public)

	for _, name := range public {
		assert.Contains(t, site, "handle /"+name+"/* {", "%s is public and Caddy does not route it", name)
	}
}

func TestCaddyKeepsTheMetricsOffThePublicSite(t *testing.T) {
	caddyfile, err := os.ReadFile("../../../../deploy/vps/caddy/Caddyfile")
	require.NoError(t, err)
	_, site, found := strings.Cut(string(caddyfile), "{$COUNTRYCLICKER_API_DOMAIN} {")
	require.True(t, found, "the Caddyfile has no site for Country Clicker's API")

	assert.NotContains(t, site, "metrics")
	assert.Contains(t, site, "\thandle {\n\t\trespond \"not found\" 404\n\t}", "what the site does not list must answer 404")
	for line := range strings.SplitSeq(site, "\n") {
		if route, ok := strings.CutPrefix(strings.TrimSpace(line), "handle /"); ok {
			assert.Regexp(t, `^[a-z]+\.v1\.[A-Za-z]+Service/\* \{$`, route, "a route wider than one service could reach /metrics")
		}
	}
}

func TestThePollerScrapesCountryClicker(t *testing.T) {
	command := strings.Join(
		loadYAML(t, "../../../../deploy/vps/docker-compose.yaml").Strings("services.metrics-poller.command"), "\n")

	found := regexp.MustCompile(`scrape metrics-countryclicker http://countryclicker:8080/metrics '([^']+)'`).
		FindStringSubmatch(command)
	require.NotNil(t, found, "the poller has no scrape of countryclicker")
	filter := regexp.MustCompile(found[1])
	for _, series := range []string{
		"rooms", "room_listeners", "room_listeners_cut_total", "rooms_keep_seconds_bucket", "rooms_opened_total",
		"rooms_closed_total", "matches_started_total", "matches_ended_total", "clicks_total", "rate_limit_refusals_total",
	} {
		assert.Regexp(t, filter, series)
	}
}

func maxConnections(t *testing.T, path string) int {
	t.Helper()

	for _, arg := range loadYAML(t, path).Strings("services.postgres.command") {
		if value, ok := strings.CutPrefix(arg, "max_connections="); ok {
			limit, err := strconv.Atoi(value)
			require.NoError(t, err)
			return limit
		}
	}
	require.FailNow(t, "postgres runs with the default max_connections", path)
	return 0
}

func loadYAML(t *testing.T, path string) *koanf.Koanf {
	t.Helper()

	k := koanf.New(".")
	require.NoError(t, k.Load(file.Provider(path), yaml.Parser()))
	return k
}

//go:build testing

package inmemory_tile_storage_test

import (
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/apply_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/read_occupation_handler"
	world "github.com/raphoester/clickplanet.lol-backend/internal/void/testkit"
)

type occupationPort struct {
	read_occupation_handler.ReadOccupationHandler
	apply_occupation_handler.ApplyOccupationHandler
}

type testWorld struct {
	*storage.Storage
	*world.Pilot
}

func together(t *testing.T, s *storage.Storage, g *clicks.Ground) *testWorld {
	t.Helper()
	port := occupationPort{read_occupation_handler.New(s), apply_occupation_handler.New(s)}
	return &testWorld{Storage: s, Pilot: world.New(t, g, port)}
}

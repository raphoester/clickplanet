//go:build testing

// Package testkit drives the real occupation protocol from integration
// tests. No production module can import the simulation or its controls.
package testkit

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/world"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/control_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/get_world_void_handler"
)

type (
	Order     = world.Order
	Placement = world.Placement
	Settings  = organism.Settings
)

const (
	OpeningBeats = organism.OpeningBeats
	OpeningSize  = organism.OpeningSize
	CounterBeats = organism.CounterBeats
	Period       = organism.Period
)

var (
	ErrBoard        = world.ErrBoard
	ErrStale        = world.ErrStale
	DefaultSettings = organism.DefaultSettings
	OutbreakRules   = organism.OutbreakRules
)

type Pilot struct {
	*live.Loop
	t testing.TB
}

func New(t testing.TB, ground *cpterrain.Ground, port live.Planet) *Pilot {
	t.Helper()
	l := live.New(port, func(name cpterrain.BoardName) (*cpterrain.Ground, error) {
		require.Equal(t, ground.Name(), name)
		return ground, nil
	}, slog.New(slog.DiscardHandler))
	return &Pilot{Loop: l, t: t}
}

func (p *Pilot) PulseVoid() { p.t.Helper(); require.NoError(p.t, p.Pulse(p.t.Context())) }
func (p *Pilot) Reader() get_world_void_handler.GetWorldVoidHandler {
	return get_world_void_handler.New(p.Loop)
}

func (p *Pilot) Controller() control_world_void_handler.ControlWorldVoidHandler {
	return control_world_void_handler.New(p.Loop)
}

func Outbreak(t testing.TB, appearance string) *voidv1.Outbreak {
	t.Helper()
	var info voidv1.Outbreak
	require.NoError(t, proto.Unmarshal([]byte(appearance), &info))
	return &info
}

func Tissue(t testing.TB, appearance string) *voidv1.Tissue {
	t.Helper()
	var info voidv1.Tissue
	require.NoError(t, proto.Unmarshal([]byte(appearance), &info))
	return &info
}

func Capacity(t testing.TB, appearance string) int {
	t.Helper()
	return int(Tissue(t, appearance).GetEnergyCapacity())
}

func fresh(t testing.TB, g *cpterrain.Ground, claims map[uint32]string) *world.Front {
	t.Helper()
	read := func(id uint32) world.TileSnapshot {
		return world.TileSnapshot{ID: id, Settled: claims == nil || claims[id] != ""}
	}
	f, err := world.New(world.Board{World: true, Epoch: 1, Ground: g, Read: read}, organism.OutbreakRules())
	require.NoError(t, err)
	return f
}

// Seed constructs a row in the format that precedes the module split.
func Seed(t testing.TB, g *cpterrain.Ground, origin uint32) (*world.Front, []byte) {
	t.Helper()
	return Erupted(t, g, origin, nil, Settings{Strength: 100, Contain: true})
}

// Erupted supplies the reference simulation with the same initial claims as Planet.
func Erupted(t testing.TB, g *cpterrain.Ground, origin uint32, claims map[uint32]string, settings Settings) (*world.Front, []byte) {
	t.Helper()
	f := fresh(t, g, claims)
	require.NoError(t, f.Control(world.MapVersion{Epoch: 1, Seq: 1}, world.Order{
		Action: "start", Origin: origin, Controls: &settings,
	}))
	for range organism.OpeningBeats {
		f.Beat(0)
	}
	kept := f.Save()
	data, err := world.Encode(&kept)
	require.NoError(t, err)
	return f, data
}

func Restored(t testing.TB, g *cpterrain.Ground, data []byte, impacts []uint32) world.State {
	t.Helper()
	saved, err := world.Decode(data)
	require.NoError(t, err)
	if len(impacts) == 0 {
		return saved
	}
	f := fresh(t, g, nil)
	require.NoError(t, f.Restore(saved, world.MapVersion{Epoch: 1, Seq: 1}))
	for _, id := range impacts {
		require.True(t, f.Replay(id).Hit)
	}
	return f.Save()
}

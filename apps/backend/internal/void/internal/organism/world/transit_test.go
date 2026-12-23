//go:build testing

package world_test

import (
	"reflect"
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/world"
	"github.com/stretchr/testify/require"
)

// Checkpoint a real crossing, including the unfinished charge and sea
// passage. Mutating the original must leave the saved copy untouched.
func TestVoidCheckpointInTransit(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	g, err := embedded.Shipped("earth-2")
	require.NoError(t, err)
	b := world.Board{World: true, Epoch: 1, Ground: g, Read: func(id uint32) world.TileSnapshot {
		return world.TileSnapshot{ID: id, Settled: g.Borders().CountryOf(id) != ""}
	}}
	f, err := world.New(b, organism.OutbreakRules())
	require.NoError(t, err)
	require.NoError(t, f.Erupt(world.MapVersion{Epoch: 1, Seq: 1}, 79722))
	// Start with a busy map so a coastal heart earns level 3 within
	// this opening. Replay the crossing at low activity as before.
	for range 600 {
		f.Beat(30)
		if f.Status().Pending > 1 {
			break
		}
	}
	snapshot := f.Save()
	data, err := world.Encode(&snapshot)
	require.NoError(t, err)
	_, err = world.Decode(data[:len(data)-1])
	require.Error(t, err, "truncated checkpoint")
	saved, err := world.Decode(data)
	require.NoError(t, err)
	require.Greater(t, f.Status().Pending, 1)
	require.NotEmpty(t, saved.Live.Lanes)
	var developed bool
	for _, h := range saved.Live.Hearts {
		developed = developed || h.Level >= 3
	}
	require.True(t, developed, "a crossing started without any seafaring heart")
	for range 15 {
		f.Beat(3)
	}
	g2, err := world.New(b, organism.OutbreakRules())
	require.NoError(t, err)
	require.NoError(t, g2.Restore(saved, world.MapVersion{Epoch: 1, Seq: 1}))
	for range 15 {
		g2.Beat(3)
	}
	if !reflect.DeepEqual(f.Snapshot(), g2.Snapshot()) {
		t.Fatal("crossing diverged after restoring the private organism")
	}
	saved.Live.Cursor = organism.WindowBeats
	require.ErrorIs(t, g2.Restore(saved, world.MapVersion{Epoch: 1, Seq: 1}), organism.ErrCheckpoint)
}

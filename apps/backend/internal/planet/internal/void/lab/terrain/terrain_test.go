package terrain_test

import (
	"sync"
	"testing"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/terrain"
)

var europe = sync.OnceValues(terrain.Europe)

func TestRealBoard(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	world, err := europe()
	if err != nil {
		t.Fatal(err)
	}
	if len(world.Tiles) < 5000 || len(world.Neighbours(world.Centre)) != 6 {
		t.Fatalf("bad location: %d cells, %d neighbours", len(world.Tiles), len(world.Neighbours(world.Centre)))
	}
	flags := map[string]int{}
	for _, tile := range world.Tiles {
		flags[tile.Flag]++
	}
	t.Log(world.Board, world.Centre, len(world.Tiles), flags)
}

func TestOutbreakAvoidsTheCapitalsOfEarthTwo(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	region, err := europe()
	if err != nil {
		t.Fatal(err)
	}
	start, err := lab.New(region, lab.Options{Scenario: lab.Outbreak, Tactics: lab.Mixed}, organism.OutbreakRules())
	if err != nil {
		t.Fatal(err)
	}
	if start.Void.Cells[region.Epicentre] == nil || len(start.Void.Cells) != 1 {
		t.Fatal("unexpected starting point")
	}
	var capitals []uint32
	for _, tile := range region.Tiles {
		if tile.Capital {
			capitals = append(capitals, tile.ID)
		}
	}
	if len(capitals) == 0 {
		t.Fatal("capital data missing")
	}
	for i := range organism.OpeningBeats + 200 {
		start.Void.Step(1000)
		for _, id := range capitals {
			if start.Void.Cells[id] != nil {
				t.Fatal("covered a capital", id)
			}
		}
		if i+1 == organism.OpeningBeats && (len(start.Void.Hearts) != 12 || len(start.Void.Cells) != organism.OpeningSize) {
			t.Fatal("incomplete opening", len(start.Void.Hearts), len(start.Void.Cells))
		}
	}
}

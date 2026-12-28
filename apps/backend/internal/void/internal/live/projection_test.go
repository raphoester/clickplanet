//go:build testing

package live

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/world"
)

func TestProjectionConfirmsOnlyTheLandingParent(t *testing.T) {
	l := &Loop{front: &world.Front{}, board: &terrain{}}
	for _, from := range []uint32{8, 0} {
		d := world.Change{SeedWindow: organism.SeedWindow{
			MinimumTiles: 37, ColonyTiles: 19, JourneyBeats: 18, LandedFrom: from, Wait: 60,
		}}
		req, err := l.proposal(d, false)
		if err != nil {
			t.Fatal(err)
		}
		var event voidv1.Outbreak
		if err := proto.Unmarshal(req.Patch.Appearance, &event); err != nil {
			t.Fatal(err)
		}
		if w := event.SeedWindow; w == nil || w.LandedFrom != from || w.ColonyTiles != 19 || w.JourneyBeats != 18 {
			t.Fatalf("wrong landing for parent %d: %v", from, w)
		}
	}
}

func TestProjectionAnnouncesGroupSizeWithoutChangingTheFlight(t *testing.T) {
	l := &Loop{front: &world.Front{}, board: &terrain{}}
	d := world.Change{
		SeedWindow: organism.SeedWindow{MinimumTiles: 37, ColonyTiles: 190, MovingHearts: 10, JourneyBeats: 18},
		Migration:  organism.Flight{From: 8, To: 99, Remaining: 6},
	}
	req, err := l.proposal(d, false)
	if err != nil {
		t.Fatal(err)
	}
	var event voidv1.Outbreak
	if err := proto.Unmarshal(req.Patch.Appearance, &event); err != nil {
		t.Fatal(err)
	}
	if w := event.SeedWindow; w == nil || w.MovingHearts != 10 || w.ColonyTiles != 190 || event.GetMigration().GetToTile() != 99 {
		t.Fatalf("wrong group forecast: %v", &event)
	}
}

func TestProjectionCarriesTheActualMoveAndTransfer(t *testing.T) {
	l := &Loop{front: &world.Front{}, board: &terrain{}}
	d := world.Change{Area: 3, Hearts: 2, Cells: []organism.Tissue{
		{
			ID: 1, Source: 1, Core: 1, HP: 42, Capacity: 144,
			Development: organism.Development{Level: 1, LevelProgress: 35, NextLevelTiles: 75, NextLevelBeats: 18},
			MovedFrom:   3, AidFrom: 2, RemoteAid: true,
		},
		{ID: 2, Source: 2, Core: 2, HP: 80, Capacity: 144, Budding: true},
		{ID: 3, Source: 2, HP: 3},
	}}
	l.visible.apply(d)
	req, err := l.proposal(d, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(req.Approaches) != 0 || !req.Rules[0].Anchor || req.Rules[2].Anchor {
		t.Fatal("moving an organ must swap its access rule without claiming either site")
	}
	tissue := func(i int) *voidv1.Tissue {
		c := new(voidv1.Tissue)
		if err := proto.Unmarshal(req.Patch.Cells[i].Appearance, c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	c := tissue(0)
	if c.Level != 1 || c.LevelProgress != 35 || c.NextLevelTiles != 75 || c.MovedFrom != 3 ||
		!c.Aided || c.AidFrom != 2 || !c.RemoteAid || c.NextLevelBeats != 18 || !tissue(1).Budding {
		t.Fatalf("lost development or supply metadata: %v", c)
	}
	if c := tissue(2); c.Source != 2 || c.LocalSource != 0 || c.Core != 0 || c.Aided || c.MovedFrom != 0 {
		t.Fatalf("retired site retained an organ or a second owner: %v", c)
	}
}

type restartPlanet struct {
	read   *planetv1.ReadOccupationResponse
	commit *planetv1.ApplyOccupationRequest
}

func (p *restartPlanet) ReadOccupation(context.Context, *connect.Request[planetv1.ReadOccupationRequest]) (*connect.Response[planetv1.ReadOccupationResponse], error) {
	return connect.NewResponse(p.read), nil
}

func (p *restartPlanet) ApplyOccupation(_ context.Context, req *connect.Request[planetv1.ApplyOccupationRequest]) (*connect.Response[planetv1.ApplyOccupationResponse], error) {
	p.commit = req.Msg
	p.read.Batch = req.Msg.Batch
	return connect.NewResponse(&planetv1.ApplyOccupationResponse{Accepted: true, Opening: p.read.Opening}), nil
}

func TestPausedRestartPublishesLocalTerritoryOnlyOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	ground, err := embedded.Shipped("earth-2")
	if err != nil {
		t.Fatal(err)
	}
	f, err := world.New(world.Board{World: true, Epoch: 1, Ground: ground, Read: func(id uint32) world.TileSnapshot {
		return world.TileSnapshot{ID: id}
	}}, organism.OutbreakRules())
	if err != nil {
		t.Fatal(err)
	}
	opening := world.MapVersion{Epoch: 1, Seq: 2}
	settings := organism.DefaultSettings()
	if err = f.Control(opening, world.Order{Action: "start", Origin: 137445, Fronts: 1, Controls: &settings}); err != nil {
		t.Fatal(err)
	}
	for range organism.OpeningBeats + organism.CounterBeats + 1 {
		f.Beat(6)
	}
	settings.Paused = true
	if err = f.Tune(opening, settings); err != nil {
		t.Fatal(err)
	}
	s := f.Save()
	var id, local uint32
	for i := range s.Live.Cells {
		c := &s.Live.Cells[i]
		if c.Core == 0 && c.Source != 0 && c.Source != 137445 {
			id, local, c.Sponsor = c.ID, c.Source, 137445
			break
		}
	}
	if id == 0 {
		t.Fatal("missing tissue fixture")
	}
	checkpoint, err := world.Encode(&s)
	if err != nil {
		t.Fatal(err)
	}
	version := &planetv1.MapVersion{Epoch: 1, Seq: 2}
	host := &restartPlanet{read: &planetv1.ReadOccupationResponse{
		Version: version, Opening: version, World: true, Board: "earth-2", Batch: "old", Active: true,
		Checkpoint: checkpoint, Full: true, Cursor: 1, Terrain: make([]uint32, ground.Tiles()+1),
	}}
	l := New(host, embedded.Shipped, nil)
	if err = l.Pulse(t.Context()); err != nil {
		t.Fatal(err)
	}
	if host.commit == nil || !host.commit.Persist || !host.commit.Patch.Paused ||
		len(host.commit.Patch.Cells) != len(s.Live.Hearts)+1 || len(host.commit.Approaches) != 0 {
		t.Fatal("expected only hearts and the formerly sponsored tile during paused restart")
	}
	var outbreak voidv1.Outbreak
	if err := proto.Unmarshal(host.commit.Patch.Appearance, &outbreak); err != nil {
		t.Fatal(err)
	}
	if w := outbreak.SeedWindow; w == nil || !w.Suspended || w.MinimumTiles != 37 || w.ColonyTiles != 37 || w.JourneyBeats != 18 {
		t.Fatalf("lost the colony reward or travel duration during recovery: %v", w)
	}
	var body voidv1.Tissue
	for _, c := range host.commit.Patch.Cells {
		if c.TileId == id {
			if err = proto.Unmarshal(c.Appearance, &body); err != nil {
				t.Fatal(err)
			}
		}
	}
	if body.Source != local || body.LocalSource != 0 {
		t.Fatalf("restored the sponsor instead of the local source %d: %v", local, &body)
	}
	saved, err := world.Decode(host.commit.Checkpoint)
	if err != nil || saved.Live.Beat != s.Live.Beat {
		t.Fatalf("paused world advanced or could not reload: %v", err)
	}
	for _, c := range saved.Live.Cells {
		if c.Sponsor != 0 {
			t.Fatal("retained sponsorship after upgrade")
		}
	}
	host.commit = nil
	if err = l.Pulse(t.Context()); err != nil || host.commit != nil {
		t.Fatalf("repeated the repair of a paused world: %v", err)
	}

	t.Run("a resumed pulse samples pending locations without charging twice", func(t *testing.T) {
		saved.Live.Settings.Paused = false
		data, err := world.Encode(&saved)
		if err != nil {
			t.Fatal(err)
		}
		host.read.Batch, host.read.Checkpoint = "resumed", data
		host.read.Paid, host.read.PaidTiles = 5, []uint32{123, 123, 123, 123, 123}
		host.read.PaidStrikes = 2
		if err := l.Pulse(t.Context()); err != nil {
			t.Fatal(err)
		}
		if host.commit == nil || host.commit.ConsumePaid != 5 || host.commit.ConsumePaidStrikes != 2 {
			t.Fatal("the location sample changed paid click accounting")
		}
		next, err := world.Decode(host.commit.Checkpoint)
		if err != nil || next.Live == nil || next.Live.Motion == nil || next.Live.Beat != saved.Live.Beat+1 {
			t.Fatalf("expected one active pulse after resuming: %v", err)
		}
		trail := next.Live.Motion.Recent
		if loc := trail[saved.Live.Beat%len(trail)]; loc != [3]uint32{0, 123, 123} {
			t.Fatalf("missing anonymous sample or invented hit: %v", loc)
		}
	})
}

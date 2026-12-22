package lab_test

import (
	"testing"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
)

// Cut a narrow strip through the two playable scenarios using only legal
// taps on the real terrain. No edit to the tissue or the players' banks.
func sever(t *testing.T, m *lab.Match) []uint32 {
	t.Helper()
	var cut []uint32
	for {
		var next uint32
		for _, tile := range m.Area.Tiles {
			if tile.X >= -.55 && tile.X <= .55 && m.Void.Exposed(tile.ID) {
				next = tile.ID
				break
			}
		}
		if next == 0 {
			break
		}
		for range organism.Armor {
			if !m.Strike(next) {
				t.Fatalf("could not sever %d", next)
			}
		}
		cut = append(cut, next)
	}
	if len(cut) < 3 || m.You.Strikes != len(cut)*organism.Armor {
		t.Fatalf("unprotected artery, %d strikes for %d cells", m.You.Strikes, len(cut))
	}
	return cut
}

func beat(m *lab.Match) {
	for range lab.TicksPerBeat {
		m.Advance()
	}
}

func TestArterySeversSupplyButBothHeartsLive(t *testing.T) {
	m := match(t, lab.Artery, 0, 0, 17)
	beat(m)
	if len(m.Void.Transfers) == 0 {
		t.Fatal("the artery never supplied the exhausted heart")
	}
	sever(t, m)
	if len(m.Frame().Transfers) != 0 {
		t.Fatal("still showing a pulse through cut tissue")
	}
	for range 4 {
		beat(m)
		if len(m.Void.Hearts) != 2 || len(m.Void.Transfers) != 0 {
			t.Fatal("no independent circulation")
		}
		for _, c := range m.Void.Cells {
			if c.Isolated > 0 {
				t.Fatal("a living heart's half is dying")
			}
		}
	}
}

func TestCordFightsBackOnTheSameRoute(t *testing.T) {
	m := match(t, lab.Embryo, 0, 0, 19)
	gap := sever(t, m)
	beat(m)
	var dying bool
	for _, c := range m.Void.Cells {
		dying = dying || c.Isolated > 0
	}
	if !dying {
		t.Fatal("the embryo was never cut off")
	}
	var regrown int
	for _, id := range gap {
		if c := m.Void.Cells[id]; c != nil {
			if c.HP != organism.Armor {
				t.Fatal("fragile regrowth")
			}
			regrown++
		}
	}
	if regrown < 2 {
		t.Fatalf("the direct bridge was only %d tile wide", regrown)
	}
	beat(m)
	for _, c := range m.Void.Cells {
		if c.Isolated > 0 {
			t.Fatal("fragment did not reattach")
		}
	}
}

func TestQuietEmbryoHatchesAndCanBeDestroyed(t *testing.T) {
	m := match(t, lab.Embryo, 10, 0, 31)
	var bud uint32
	for id, c := range m.Void.Cells {
		if c.Investment > 0 {
			bud = id
		}
	}
	for i := 0; i < 30 && m.Void.Hearts[bud] == nil; i++ {
		beat(m)
	}
	if m.Void.Hearts[bud] == nil || m.Void.Cells[bud].Investment != 0 {
		t.Fatal("an unopposed pregnancy never finished")
	}
	if len(m.Void.Hearts) != 2 {
		t.Fatal("unexpected number of new hearts")
	}

	m = match(t, lab.Embryo, 10, 0, 31)
	var path []uint32
	for _, near := range m.Area.Neighbours(bud) {
		for _, edge := range m.Area.Neighbours(near) {
			if m.Void.Exposed(edge) {
				path = []uint32{edge, near, bud}
				break
			}
		}
	}
	for _, target := range path {
		for range organism.Armor {
			if !m.Strike(target) {
				t.Fatalf("unreachable egg via %d", target)
			}
		}
	}
	if m.Void.Cells[bud] != nil {
		t.Fatal("the targeted egg survived its final blow")
	}
	for range 16 {
		beat(m)
	}
	if m.Void.Hearts[bud] != nil || len(m.Void.Hearts) != 1 {
		t.Fatal("a cancelled birth finished anyway")
	}
}

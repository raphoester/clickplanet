package lab_test

import (
	"slices"
	"testing"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

func crossing(t *testing.T, players int) *lab.Match {
	t.Helper()
	a, err := world()
	if err != nil {
		t.Fatal(err)
	}
	m, err := lab.New(a, lab.Options{Scenario: lab.Channel, Others: players, Seed: 17, Tactics: lab.Mixed}, organism.OutbreakRules())
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestChannelIntercept(t *testing.T) {
	m := crossing(t, 12)
	links := m.Frame().Filaments
	const width = organism.MaxFilaments
	if len(links) != width || m.Void.SeaEnergy() != width*organism.Armor || m.Occupied()["gb"] != 0 {
		t.Fatal("expected 24 paid tips and an untouched far shore", links)
	}
	for _, l := range links {
		if l.Remaining != organism.TravelBeats || !m.Void.Exposed(l.From) || m.Strike(l.To) {
			t.Fatal("only the starting coast can be hit during the crossing", l)
		}
	}
	// Cut the original map bridge first. Its position has no privilege.
	calais := links[0]
	const dover = 80445
	if calais.From != 80338 || calais.To != dover {
		t.Fatal("missing Calais to Dover route", calais)
	}
	for i := range organism.Armor {
		if !m.Strike(calais.From) || (i < organism.Armor-1 && len(m.Void.Filaments()) != width) {
			t.Fatal("the exposed shore did not have ordinary armour")
		}
	}
	if len(m.Void.Filaments()) != width-1 || m.Tokens != lab.Bank-organism.Armor || m.Credits["fr"] != 1 {
		t.Fatal("one interception should remove one bud and liberate one real tile")
	}
	for range organism.TravelBeats {
		beat(m)
	}
	live := m.Void.Filaments()
	if m.Void.Cells[dover] != nil || len(live) != width-1 || m.Void.SeaEnergy() != 0 {
		t.Fatal("paid landing survived interception or cancelled another tip", live)
	}
	for _, l := range live {
		c := m.Void.Cells[l.To]
		if l.Remaining != 0 || !m.Void.Exposed(l.From) || !m.Void.Exposed(l.To) || c.HP != organism.Armor ||
			c.Isolated != 0 || m.Void.Hearts[c.Source] == nil || m.Void.Hearts[l.To] != nil {
			t.Fatal("invalid landing", l, c)
		}
	}
	for range organism.Armor {
		if !m.Strike(live[0].To) {
			t.Fatal("could not sever from the English side")
		}
	}
	if len(m.Void.Filaments()) != width-2 || m.Credits["gb"] != 1 || m.Void.Cells[live[0].From] == nil {
		t.Fatal("a cut on the far shore changed the near shore")
	}
	beat(m)
	if m.Void.Cells[live[1].To].Isolated != 0 {
		t.Fatal("neighbour lost supply after a single cut")
	}
}

func TestChannelNeedsCoordinationAndFightsToReconnect(t *testing.T) {
	for _, intercept := range []bool{false, true} {
		m := crossing(t, 12)
		// Keep the original coordinated-cut drill near its old 100% income.
		if err := m.Void.Tune(organism.Settings{Strength: 38, Automatic: true}); err != nil {
			t.Fatal(err)
		}
		for range organism.TravelBeats {
			beat(m)
		}
		links := m.Void.Filaments()
		for i, l := range links {
			if i == lab.Bank/organism.Armor && (len(m.Void.Filaments()) != 4 || m.Strike(l.From)) {
				t.Fatal("one bank should leave four links")
			}
			for range organism.Armor {
				if m.Tokens >= 1 {
					if !m.Strike(l.From) {
						t.Fatal("physical strike failed")
					}
				} else if _, ok := m.Attack(l.From); !ok {
					t.Fatal("second player's strike failed")
				}
			}
		}
		if len(m.Void.Filaments()) != 0 || m.You.Strikes != 60 || m.Players.Strikes != 72 {
			t.Fatal("bank accounting", m.You, m.Players)
		}
		beat(m)
		tip := links[0].To
		if m.Void.Cells[tip].Isolated == 0 || len(m.Void.Filaments()) != 0 {
			t.Fatal("no grace after the last cut")
		}
		attempts := 0
		for i := 1; i <= organism.Necrosis; i++ {
			beat(m)
			for _, l := range m.Void.Filaments() {
				if l.Remaining == 0 {
					continue
				}
				attempts++
				if intercept {
					for range organism.Armor {
						if _, ok := m.Attack(l.From); !ok {
							t.Fatal("rescue anchor was not attackable", l)
						}
					}
				}
			}
			if i < organism.Necrosis && m.Void.Cells[tip] == nil {
				t.Fatalf("died at beat %d", i)
			}
		}
		if attempts == 0 {
			t.Fatal("no rescue attempted")
		}
		if intercept {
			if m.Occupied()["gb"] != 0 || m.Credits["gb"] != 0 || len(m.Void.Hearts) == 0 {
				t.Fatal("decay destroyed the parent or gave strike credit", m.Occupied(), m.Credits)
			}
		} else if c := m.Void.Cells[tip]; c == nil || c.Isolated != 0 || m.Void.Hearts[c.Source] == nil {
			t.Fatal("paid rescue did not restore supply")
		}
	}
}

func TestChannelARealDaughterSurvives(t *testing.T) {
	if testing.Short() {
		t.Skip("full gestation")
	}
	m := crossing(t, 12)
	british := cpcolls.NewSet[uint32]()
	for _, tile := range m.Area.Tiles {
		if tile.Flag == "gb" {
			british.Add(tile.ID)
		}
	}
	var child uint32
	gestating := false
	for range 1200 {
		beat(m)
		for id, c := range m.Void.Cells {
			if british.Contains(id) && c.Investment > 0 {
				gestating = true
			}
		}
		for _, id := range m.Void.Centres() {
			if british.Contains(id) {
				child = id
				break
			}
		}
		if child != 0 {
			break
		}
	}
	if child == 0 || !gestating {
		t.Fatal("no natural gestation on the far bank")
	}
	for _, l := range m.Void.Filaments() {
		if british.Contains(l.From) == british.Contains(l.To) {
			continue
		}
		from := l.From
		if british.Contains(from) {
			from = l.To
		}
		for range organism.Armor {
			if _, ok := m.Attack(from); !ok {
				t.Fatal("could not sever supply to independent heart", l)
			}
		}
	}
	// Keep new strands from hiding an accidental dependence on France.
	s := organism.DefaultSettings()
	s.Contain = true
	if err := m.Void.Tune(s); err != nil {
		t.Fatal(err)
	}
	for range organism.Necrosis + 2 {
		beat(m)
	}
	if m.Void.Hearts[child] == nil || m.Void.Cells[child].Isolated != 0 ||
		slices.ContainsFunc(m.Void.Filaments(), func(l organism.Filament) bool { return british.Contains(l.From) != british.Contains(l.To) }) {
		t.Fatal("a born heart depended on its parent")
	}
}

package lab_test

import (
	"math"
	"reflect"
	"sync"
	"testing"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/terrain"
)

var world = sync.OnceValues(terrain.Europe)

func match(t *testing.T, name lab.Scenario, n, p int, seed uint64) *lab.Match {
	t.Helper()
	a, err := world()
	if err != nil {
		t.Fatal(err)
	}
	m, err := lab.New(a, lab.Options{Scenario: name, Others: n, Effort: p, Seed: seed, Tactics: lab.Mixed}, organism.DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestNoFreeHitOrDoubleAward(t *testing.T) {
	m := match(t, lab.Contact, 0, 0, 12)
	if m.Strike(0) || m.Strike(m.Area.Centre) || m.Tokens != lab.Bank {
		t.Fatal("an invalid target spent clicks")
	}
	id := m.Void.Front()[0]
	before := m.Occupied()
	for range organism.Armor {
		if !m.Strike(id) {
			t.Fatal("rejected strike")
		}
	}
	if m.Strike(id) || m.You.Saved != 1 || m.Tokens != lab.Bank-organism.Armor {
		t.Fatal("double liberation or click on a bare tile")
	}
	after := m.Occupied()
	for flag, held := range before {
		if after[flag]+m.Credits[flag] != held {
			t.Fatal("wrong owner on return")
		}
	}
	m.Tokens = 0
	if m.Strike(m.Void.Front()[0]) {
		t.Fatal("empty bank still clicked")
	}
	for range 10 {
		m.Advance()
	}
	if math.Abs(m.Tokens-1) > .00001 || !m.Strike(m.Void.Front()[0]) {
		t.Fatal("could not use the recharged click")
	}
}

func TestRepeatableMatches(t *testing.T) {
	for _, name := range []lab.Scenario{lab.Contact, lab.Embryo, lab.Artery, lab.Campaign} {
		a, b := match(t, name, 12, 40, 52), match(t, name, 12, 40, 52)
		for range 240 {
			a.Advance()
			b.Advance()
		}
		if !reflect.DeepEqual(a.Frame(), b.Frame()) {
			t.Fatalf("non-reproducible %s", name)
		}
		if a.Players.Clicks == 0 || a.Players.Strikes == 0 || a.Players.Strikes >= a.Players.Clicks {
			t.Fatal("wrong activity")
		}
	}
}

func TestFirstContactCanBeRushedWithOneBank(t *testing.T) {
	// A newcomer playing solo can spend two seconds finding the next
	// lobe and tap twice per second. A busy map calls for a fast rush.
	for _, pace := range []struct{ others, aimTicks, tapTicks int }{{0, 8, 2}, {0, 0, 1}, {10, 0, 1}, {25, 0, 1}} {
		m := match(t, lab.Contact, pace.others, 20, 42)
		var target uint32
		for m.Active() && m.You.Strikes < lab.Bank && m.Ticks < 60*4 {
			front := m.Void.Front()
			if len(front) > 0 && len(m.Void.Hearts) > 0 {
				if !m.Void.Exposed(target) {
					target = front[0]
					for _, tile := range front {
						a, b := m.Void.Cells[tile], m.Void.Cells[target]
						if (a.Core != 0 && b.Core == 0) || (a.Core == b.Core && a.HP < b.HP) {
							target = tile
						}
					}
					if m.You.Strikes > 0 {
						for range pace.aimTicks {
							m.Advance()
						}
					}
				}
				// A regrown lobe can cover the centre while the player
				// aims. The stale tap must leave the bank intact.
				before := m.Tokens
				if open, hit := m.Void.Exposed(target), m.Strike(target); open != hit || (!hit && m.Tokens != before) {
					t.Fatalf("incorrect charge at %+v, open %v, hit %v", pace, open, hit)
				}
			}
			for range pace.tapTicks {
				m.Advance()
			}
		}
		if m.Active() || m.Players.Kills != 1 || m.You.Strikes < organism.Armor || len(m.Occupied()) != 0 {
			t.Fatalf("first contact at %+v: %+v, %d remaining", pace, m.Players, len(m.Void.Cells))
		}
	}
}

func TestTypicalGroupCanContainAnInvasion(t *testing.T) {
	if testing.Short() {
		t.Skip("eight-minute battles")
	}
	for _, tc := range []struct{ effort, low, high int }{{20, 60, 220}, {40, -40, 40}, {60, -507, -60}} {
		total := 0
		const runs = 4
		for i := range runs {
			m := match(t, lab.Campaign, 12, tc.effort, 42+uint64(i))
			for range 8 * 60 * 4 {
				m.Advance()
			}
			total += len(m.Void.Cells) - m.Started
		}
		if total < tc.low*runs || total > tc.high*runs {
			t.Fatalf("%d%% effort moved the front by %d tiles per game, want %d to %d", tc.effort, total/runs, tc.low, tc.high)
		}
	}
}

func TestCompareTacticsOnTheSameSchedule(t *testing.T) {
	area, err := world()
	if err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []lab.Pattern{lab.Steady, lab.Sessions, lab.Rally} {
		var before lab.Counts
		for i, style := range []lab.Tactics{lab.Scattered, lab.Mixed, lab.Focused} {
			opts := lab.Options{Scenario: lab.Campaign, Others: 12, Effort: 20, Seed: 74, Tactics: style, Pattern: pattern}
			m, err := lab.New(area, opts, organism.DefaultRules())
			if err != nil {
				t.Fatal(err)
			}
			for range 120 * 4 {
				m.Advance()
			}
			if i > 0 && (m.Players.Clicks != before.Clicks || m.Players.Strikes != before.Strikes) {
				t.Fatalf("a change of targets changed the %s schedule: %+v vs %+v", pattern, m.Players, before)
			}
			before = m.Players
		}
	}
}

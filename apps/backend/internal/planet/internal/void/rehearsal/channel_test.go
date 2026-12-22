package rehearsal

import (
	"errors"
	"testing"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
)

func TestSharedChannel(t *testing.T) {
	r := New(board)
	p := group()
	p.Scenario, p.Effort = lab.Channel, 0
	// At the old maximum this drill has a single volley. Stronger runs
	// can already be funding the next crossing when the first one lands.
	s := apply(t, r, "prepare", p, &organism.Settings{Strength: 75, Automatic: true})
	if s.Phase != "combat" || !s.Rules.Paused || s.PendingFilaments != organism.MaxFilaments || s.LiveFilaments != 0 {
		t.Fatal("bad starting snapshot", s)
	}
	key := s.Invitation
	front, err := r.Front(key, "first", 0)
	if err != nil || len(front.Tissue.Filaments) != s.PendingFilaments || !front.Paused {
		t.Fatal(err, front.Tissue.Filaments)
	}
	p.Scenario = lab.Outbreak
	if _, err := r.Control(Order{Revision: s.Revision, Action: "players", Players: p}); !errors.Is(err, ErrOrder) {
		t.Fatal("changed the starting point mid-game", err)
	}
	apply(t, r, "resume", nil, nil)
	for range organism.TravelBeats * lab.TicksPerBeat {
		r.tick()
	}
	s = r.Read()
	if s.LiveFilaments != organism.MaxFilaments || s.PendingFilaments != 0 {
		t.Fatal("bad landing report", s)
	}
	// The first player can empty a full bank but cannot sever everything.
	// Check the second player's view and receipts before another beat.
	for i, l := range front.Tissue.Filaments {
		player, number := "first", i*organism.Armor
		if number >= lab.Bank {
			player = "second"
			number -= lab.Bank
		}
		if i == lab.Bank/organism.Armor {
			f, err := r.Front(key, player, 0)
			if err != nil || len(f.Tissue.Filaments) != 4 || f.Balance != lab.Bank*10 {
				t.Fatal("shared front or wallet", err)
			}
		}
		born := r.match.Void.Cells[l.From].Born
		for k := 1; k <= organism.Armor; k++ {
			f, hit, err := r.Strike(player, Shot{Invitation: key, Board: front.Board, Tile: l.From, Born: born, Number: number + k})
			if err != nil || !hit.Hit || hit.Liberated != (k == organism.Armor) || f.Balance != 10*(lab.Bank-number-k) {
				t.Fatal(player, number, k, hit, err)
			}
		}
	}
	s = r.Read()
	if s.LiveFilaments != 0 || s.HumanStrikes != 72 || s.Joined != 2 || s.Counts.Saved != 24 {
		t.Fatal(s)
	}
	for range lab.TicksPerBeat * 2 {
		r.tick()
	}
	if r.Read().PendingFilaments == 0 {
		t.Fatal("no rescue on operator panel")
	}
	s = apply(t, r, "stop", nil, nil)
	if s.LiveFilaments+s.PendingFilaments != 0 {
		t.Fatal("stale links after stop")
	}
}

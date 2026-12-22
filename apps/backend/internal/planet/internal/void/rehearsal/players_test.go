package rehearsal

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
)

func invited(t *testing.T) (*Room, string) {
	t.Helper()
	r := New(board)
	p := group()
	p.Others = 0
	s := apply(t, r, "prepare", p, nil)
	if !s.Rules.Paused || s.Invitation == "" || s.Invitation == s.Revision {
		t.Fatal("not staged", s)
	}
	return r, s.Invitation
}

func expose(t *testing.T, r *Room, key string) Shot {
	t.Helper()
	apply(t, r, "resume", nil, nil)
	for range organism.OpeningBeats * lab.TicksPerBeat {
		r.tick()
	}
	v, err := r.Front(key, "anna", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Tissue.Cells {
		if c.Open {
			return Shot{Invitation: key, Board: v.Board, Tile: c.ID, Born: c.Born, Number: 1}
		}
	}
	t.Fatal("no exposed cell")
	return Shot{}
}

func TestPlayersShareOneFrontButNeverABank(t *testing.T) {
	r, key := invited(t)
	if _, err := r.Front(key, "", 0); !errors.Is(err, ErrSession) {
		t.Fatal(err)
	}
	if _, err := r.Front(r.Read().Revision, "anna", 0); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
	staged, err := r.Front(key, "anna", 0)
	if err != nil || !staged.Paused || staged.Ticks != 0 || len(staged.Tissue.Cells) != 1 || staged.Balance != 600 {
		t.Fatal(staged, err)
	}
	if v, err := r.Front(key, "anna", staged.Version); err != nil || len(v.Tissue.Cells) > 0 || v.Balance != 600 {
		t.Fatal("duplicate payload")
	}
	if v, hit, err := r.Strike("anna", Shot{Invitation: key, Board: staged.Board, Tile: staged.Tissue.Cells[0].ID, Number: 1}); err != nil || hit.Hit || v.Balance != 600 {
		t.Fatal("spent during pause")
	}
	target := expose(t, r, key)
	old := target
	old.Born--
	if v, hit, err := r.Strike("anna", old); err != nil || hit.Hit || v.Balance != 600 {
		t.Fatal("paid a stale target")
	}
	other := target
	other.Board = "other"
	if _, hit, err := r.Strike("anna", other); err != nil || hit.Hit {
		t.Fatal("struck the wrong board")
	}
	first, hit, err := r.Strike("anna", target)
	if err != nil || !hit.Hit || first.You.Strikes != 1 || first.Balance != 590 {
		t.Fatal("first strike", err)
	}
	if v, hit, err := r.Strike("anna", target); err != nil || hit.Hit || v.Balance != 590 {
		t.Fatal("retry spent twice")
	}
	bob, hit, err := r.Strike("bob", target)
	if err != nil || !hit.Hit || hit.Liberated || bob.Balance != 590 || bob.You.Strikes != 1 {
		t.Fatal("second account", err)
	}
	target.Number++
	last, hit, err := r.Strike("anna", target)
	if err != nil || !hit.Liberated || last.You.Saved != 1 || last.Balance != 580 {
		t.Fatal("joint liberation failed")
	}
	if s := r.Read(); s.Area != organism.OpeningSize-1 || s.Joined != 2 || s.HumanStrikes != 3 || s.Counts.Strikes != 3 || s.Counts.Saved != 1 {
		t.Fatal("admin read differs", s)
	}
	for range lab.TicksPerBeat {
		r.tick()
	}
	if r.Read().Power != organism.Smooth(0, 2, organism.Period, 5*time.Second) {
		t.Fatal("double activity", r.Read().Power)
	}
	state := apply(t, r, "pause", nil, nil)
	for range 24 {
		r.tick()
	}
	again, err := r.Front(key, "bob", 0)
	if err != nil || !again.Paused || again.Balance != 596 || again.You.Saved != 0 || again.You.Strikes != 1 || state.Elapsed != r.Read().Elapsed {
		t.Fatal("paused reload or cross-account credit", err)
	}
	end := apply(t, r, "stop", nil, nil)
	if end.Invitation != "" || r.audience.players != nil {
		t.Fatal("operator stopped but test accounts persisted")
	}
	if final, err := r.Front(key, "anna", 0); err != nil || final.Phase != "stopped" || len(final.Tissue.Cells) > 0 {
		t.Fatal("missed terminal frame", err)
	}
	apply(t, r, "start", group(), nil)
	if _, _, err := r.Strike("anna", target); !errors.Is(err, ErrClosed) {
		t.Fatal("old ticket works on the next event")
	}
}

func TestConcurrentRetriesCannotOutspendOrOutliveTheBank(t *testing.T) {
	r, key := invited(t)
	target := expose(t, r, key)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { _, _, _ = r.Strike("anna", target) })
	}
	wg.Wait()
	if r.Read().HumanStrikes != 1 {
		t.Fatal("racing requests were billed twice")
	}
	for i := 2; i <= 61; i++ {
		v, err := r.Front(key, "anna", 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range v.Tissue.Cells {
			if c.Open {
				target.Tile, target.Born = c.ID, c.Born
				break
			}
		}
		target.Number = i
		reply, hit, err := r.Strike("anna", target)
		if err != nil || (i <= 60) != hit.Hit || reply.Balance != max(0, 600-10*i) {
			t.Fatalf("strike %d: %+v %d %v", i, hit, reply.Balance, err)
		}
	}
	for range 10 {
		r.tick()
	}
	fresh, _ := r.Front(key, "anna", 0)
	if fresh.Balance != 10 || fresh.You.Strikes != 60 {
		t.Fatal("regeneration")
	}
}

func TestInvitationCapacityAndLifetime(t *testing.T) {
	r, key := invited(t)
	for i := range maxPlayers {
		if _, err := r.Front(key, fmt.Sprint(i), 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Front(key, "another", 0); !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	if _, err := r.Front(key, "0", 0); err != nil {
		t.Fatal("refused rejoining player")
	}
	s := apply(t, r, "stop", nil, nil)
	next := apply(t, r, "prepare", group(), nil)
	if next.Invitation == key || next.Joined != 0 || next.Revision == s.Revision {
		t.Fatal(next)
	}
	if _, err := r.Front(key, "0", 0); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
}

func TestLiveThresholdIsAnnouncedOnTheQualifyingHit(t *testing.T) {
	r, key := invited(t)
	expose(t, r, key)
	r.tick()
	before := r.Read()
	var last PlayerView
	threshold := (before.Area + 9) / 10
	for i := range threshold {
		var target Shot
		for _, id := range r.match.Void.Front() {
			if c := r.match.Void.Cells[id]; c.Core == 0 {
				target = Shot{Invitation: key, Board: "earth-2", Tile: id, Born: c.Born}
				break
			}
		}
		for j := range organism.Armor {
			n := i*organism.Armor + j
			target.Number = n%lab.Bank + 1
			frame, hit, err := r.Strike(fmt.Sprintf("player-%d", n/lab.Bank), target)
			if err != nil || !hit.Hit {
				t.Fatalf("strike %d: %v", n, err)
			}
			if n < threshold*organism.Armor-1 && frame.Response != organism.Steady {
				t.Fatal("early response", n)
			}
			last = frame
		}
	}
	after := r.Read()
	if last.Response != organism.Defending || after.Rules.Response != last.Response || after.Elapsed != before.Elapsed || after.Revision != before.Revision {
		t.Fatal("response waited for a beat or invalidated an operator")
	}
	if change := after.Changes[len(after.Changes)-1]; change.Action != "defend" || change.Elapsed != before.Elapsed || change.Area != before.Area-threshold {
		t.Fatal(change)
	}
	if after.Rules.Effective != 140 || after.Rules.Defences != 1 {
		t.Fatal("incorrect early income boost", after.Rules)
	}
	for range lab.TicksPerBeat {
		r.tick()
	}
	if len(r.Read().Changes) != len(after.Changes) {
		t.Fatal("announced twice")
	}
}

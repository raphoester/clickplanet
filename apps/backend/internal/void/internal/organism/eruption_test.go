package organism

import (
	"errors"
	"reflect"
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

func eruption(t *testing.T, f *field) *Invasion {
	t.Helper()
	v, err := EruptLocal(f, DefaultRules(), at(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func openCombat(t *testing.T) *Invasion {
	t.Helper()
	v := eruption(t, hexes())
	for range OpeningBeats {
		v.Step(0)
	}
	return v
}

func TestRestoreDiscardsLegacyHeartHPAndExhaustedHearts(t *testing.T) {
	v := openCombat(t)
	s := v.Checkpoint()
	dead, alive := s.Hearts[0].Tile, s.Hearts[1].Tile
	s.Hearts[0].Reserve, s.Hearts[1].Reserve = 0, 1
	for i, c := range s.Cells {
		if c.ID == dead || c.ID == alive {
			s.Cells[i].HP = Armor
		}
	}
	restored, err := Restore(v.ground, at(18, 18), s)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Hearts[dead] != nil || restored.Cells[dead] != nil || restored.Cells[alive].HP != 0 || restored.Tissue(alive).HP != 1 {
		t.Fatal("legacy HP changed the remaining energy")
	}
	if !restored.Enclose(alive).Killed {
		t.Fatal("legacy HP absorbed a lethal hit")
	}
	restored.Step(200)
	if restored.Hearts[alive] != nil || restored.Hearts[dead] != nil {
		t.Fatal("an exhausted heart received income")
	}
}

func TestOneConnectedWaveWithoutSpendingOrFeeding(t *testing.T) {
	f := hexes()
	quiet, loud := eruption(t, f), eruption(t, f)
	expected := []int{1, 7, 21, 46, 81, 127, 183, 248, 324, 410, 507}
	for beat, count := range expected {
		if len(quiet.Cells) != count || quiet.Regulation().Remaining != OpeningBeats-beat || !reflect.DeepEqual(loud.Cells, quiet.Cells) {
			t.Fatalf("wave at %d: %d / %d, want %d", beat, len(quiet.Cells), len(loud.Cells), count)
		}
		seen := cpcolls.NewSet(at(0, 0))
		queue := []uint32{at(0, 0)}
		for i := 0; i < len(queue); i++ {
			for _, n := range f.Neighbours(queue[i]) {
				if !seen.Contains(n) && quiet.Cells[n] != nil {
					seen.Add(n)
					queue = append(queue, n)
				}
			}
		}
		if len(queue) != count {
			t.Fatal("the wave jumped a gap")
		}
		if beat == OpeningBeats {
			break
		}
		for id := range quiet.Cells {
			if quiet.Exposed(id) || quiet.Strike(id).Hit {
				t.Fatal("chargeable target during eruption")
			}
		}
		quiet.Step(0)
		loud.Step(500)
	}
	for _, v := range []*Invasion{quiet, loud} {
		r := v.Regulation()
		if r.Origin != at(0, 0) || r.Opening != localSize || r.Change != 0 || r.GrowthLeft != 60 || r.Response != "" || len(v.Front()) == 0 {
			t.Fatal("opening counts as a player response", r)
		}
		if len(v.Hearts) != 6 {
			t.Fatal("missing subsidiary chamber", len(v.Hearts))
		}
		for _, h := range v.Hearts {
			if !h.Mature || h.Reserve != h.emergency() {
				t.Fatal("invalid opening chamber", h)
			}
		}
	}
	for range 200 {
		quiet.Step(0)
	}
	if len(quiet.Cells) != localSize || quiet.Power != 0 {
		t.Fatal("automatic expansion continued without clicks")
	}
}

func TestEruptionOnlyUsesReachableUnprotectedSites(t *testing.T) {
	f := hexes()
	f.blocked.Add(at(0, 2))
	if _, err := EruptLocal(f, DefaultRules(), at(0, 0)); !errors.Is(err, ErrFootprint) {
		t.Fatal(err)
	}
	f = hexes()
	f.blocked.Add(at(0, 5))
	v := eruption(t, f)
	const reduced = localSize - 8
	late := v.event.wave.order[reduced:]
	f.blocked.Add(late...)
	for range OpeningBeats {
		v.Step(0)
	}
	if v.Cells[late[0]] != nil || v.Cells[at(0, 5)] != nil || v.Regulation().Opening != reduced {
		t.Fatal("late claim lost or attack redirected", v.Regulation())
	}
	if v.Regulation().GrowthLeft != reduced*maxRise/100 {
		t.Fatal("the rolling allowance ignores the actual footprint")
	}
	// If all six neighbours become locked the seed must never jump the wall.
	f = hexes()
	v = eruption(t, f)
	f.blocked.Add(f.Neighbours(at(0, 0))...)
	for range OpeningBeats {
		v.Step(0)
	}
	if len(v.Cells) != 1 || v.Erupting() || !v.Exposed(at(0, 0)) {
		t.Fatal("the first ring cannot be crossed")
	}
}

func TestOutbreakControlPauseAndImmediateContainment(t *testing.T) {
	v := eruption(t, hexes())
	s := DefaultSettings()
	for _, invalid := range []int{-10, 0, MinStrength - 1, MaxStrength + 1} {
		if !errors.Is(v.Tune(Settings{Strength: invalid}), ErrSettings) || v.Regulation().Settings != s {
			t.Fatal("invalid tuning applied", invalid)
		}
	}
	if !errors.Is(launch(t, at(0, 0)).Tune(s), ErrSettings) {
		t.Fatal("unexpected legacy tuning")
	}
	s.Paused = true
	if err := v.Tune(s); err != nil {
		t.Fatal(err)
	}
	for range 60 {
		v.Step(0)
	}
	if v.Beat != 0 || len(v.Cells) != 1 {
		t.Fatal("pause advanced the opening clock")
	}
	s.Paused = false
	s.Strength = 200
	s.Contain = true
	if err := v.Tune(s); err != nil {
		t.Fatal(err)
	}
	for range OpeningBeats + 40 {
		v.Step(1000)
	}
	if v.Regulation().Effective != 200 || len(v.Cells) != localSize {
		t.Fatal("containment failed", v.Regulation())
	}
	target := v.Front()[0]
	s.Paused = true
	if err := v.Tune(s); err != nil {
		t.Fatal(err)
	}
	if v.Strike(target).Hit {
		t.Fatal("paid while paused")
	}
	s.Paused, s.Contain = false, false
	if err := v.Tune(s); err != nil {
		t.Fatal(err)
	}
	v.Step(1000)
	if len(v.Cells) <= localSize || len(v.Cells) > localSize+18 {
		t.Fatal("resume double-spent time", len(v.Cells))
	}
}

func TestEarlyChamberLossBoostsIncomeTemporarily(t *testing.T) {
	v := openCombat(t)
	// Model an inter-beat kill, with only one lost tile. The response is
	// caused by the lost organ, not by the surface delta.
	root := v.Centres()[0]
	v.release(root)
	v.Step(100)
	r := v.Regulation()
	if r.Response != Defending || r.Hold != responseBeats || r.Defences != 1 || r.Effective != 140 || v.Cells[root] != nil {
		t.Fatal(r)
	}
	second := v.Centres()[0]
	h := v.Hearts[second]
	for _, id := range v.ground.Neighbours(second) {
		v.release(id)
	}
	reserve := h.Reserve
	if !v.Exposed(second) || !v.Strike(second).Hit || h.Reserve != reserve-1 {
		t.Fatal("defending heart did not spend one energy on a hit", h)
	}
	for range responseBeats {
		v.Step(10)
	}
	if v.Regulation().Response != Steady || v.Regulation().Cooldown != restBeats {
		t.Fatal("response stacked or expired late", v.Regulation())
	}
}

func TestResponseThresholdsAndManualOverride(t *testing.T) {
	for _, test := range []struct {
		change int
		want   Response
	}{
		{-50, Steady}, {-51, Defending}, {30, Steady}, {31, Braking}, {-300, Steady},
	} {
		v := openCombat(t)
		v.Beat++
		v.beginBeat(localSize + test.change)
		if got := v.Regulation().Response; got != test.want {
			t.Fatalf("delta %d gave %q", test.change, got)
		}
		if test.want == Braking && v.canOccupy() {
			t.Fatal("a brake allowed growth")
		}
		if err := v.Tune(Settings{Strength: 180}); err != nil {
			t.Fatal(err)
		}
		if r := v.Regulation(); r.Effective != 180 || r.Response != Steady || r.Hold != 0 {
			t.Fatal(r)
		}
		if err := v.Tune(DefaultSettings()); err != nil {
			t.Fatal(err)
		}
		v.beginBeat(localSize - 55)
		if test.want != "" && v.Regulation().Response != "" {
			t.Fatal("switching auto twice bypassed cooldown")
		}
	}
}

func TestGrowthPassesTwiceTheOpeningWhileRespectingEveryWindow(t *testing.T) {
	for _, automatic := range []bool{false, true} {
		v := openCombat(t)
		settings := Settings{Strength: 200, Automatic: automatic}
		if err := v.Tune(settings); err != nil {
			t.Fatal(err)
		}
		const beats = 360
		sizes := make([]int, 1, beats+1)
		sizes[0] = len(v.Cells)
		for range beats {
			v.Step(2000)
			for _, size := range sizes[max(0, len(sizes)-WindowBeats):] {
				if len(v.Cells) > size+localSize*maxRise/100 {
					t.Fatal("sliding growth budget exceeded", len(v.Cells), size)
				}
			}
			sizes = append(sizes, len(v.Cells))
		}
		if len(v.Cells) <= 2*localSize || (v.Regulation().Brakes > 0) != automatic {
			t.Fatalf("unexpected growth with auto=%v: %d tiles, %d brakes", automatic, len(v.Cells), v.Regulation().Brakes)
		}
	}
}

func TestTuningAnEarlyDefenceDoesNotRefillTheHeart(t *testing.T) {
	v := openCombat(t)
	v.release(v.Centres()[0])
	v.Step(80)
	if r := v.Regulation(); r.Response != Defending {
		t.Fatal("unexpected defence", r)
	}
	id := v.Centres()[0]
	h := v.Hearts[id]
	for _, near := range v.ground.Neighbours(id) {
		v.release(near)
	}
	if !v.Strike(id).Hit {
		t.Fatal("hit denied")
	}
	reserve := h.Reserve
	for _, strength := range []int{50, 200, 200, 100, 200} {
		s := DefaultSettings()
		s.Strength = strength
		if err := v.Tune(s); err != nil {
			t.Fatal(err)
		}
		if h.Reserve != reserve || v.Regulation().Hold != responseBeats {
			t.Fatal("tuning changed life or expiry", h, v.Regulation())
		}
	}
	if err := v.Tune(Settings{Strength: 150}); err != nil {
		t.Fatal(err)
	}
	if r := v.Regulation(); r.Response != Steady || r.Effective != 150 || h.Reserve != reserve {
		t.Fatal("manual mode changed life or retained the boost", r)
	}
}

func TestReadoutUsesTheLevelThirtySecondsAgo(t *testing.T) {
	v := openCombat(t)
	if err := v.Tune(Settings{Strength: 200}); err != nil {
		t.Fatal(err)
	}
	areas := make([]int, 1, 2*WindowBeats+2)
	areas[0] = len(v.Cells)
	for range 2*WindowBeats + 1 {
		v.Step(1000)
		areas = append(areas, len(v.Cells))
		want := areas[max(0, len(areas)-1-WindowBeats)]
		r := v.Regulation()
		if r.Reference != want || r.Change != len(v.Cells)-want {
			t.Fatal(len(areas), r.Reference, r.Change, want)
		}
	}
}

func TestEarlyHeartLossBoostsIncomeWithoutBlockingHits(t *testing.T) {
	v := openCombat(t)
	roots := v.Centres()
	for _, id := range roots[:2] {
		for _, n := range v.ground.Neighbours(id) {
			v.release(n)
		}
	}
	h := v.Hearts[roots[0]]
	for range h.Reserve - 1 {
		if !v.Strike(roots[0]).Hit {
			t.Fatal("exposed chamber not struck")
		}
	}
	if v.Regulation().Response != Steady {
		t.Fatal("responded before the killing blow")
	}
	if !v.Strike(roots[0]).Killed {
		t.Fatal("chamber survived")
	}
	remaining := v.Hearts[roots[1]]
	reserve := remaining.Reserve
	if !v.Strike(roots[1]).Hit || remaining.Reserve != reserve-1 || v.Regulation().Response != Defending {
		t.Fatal("following blow should cost one energy", remaining)
	}
	for range responseBeats - 1 {
		v.Step(0)
	}
	if v.Regulation().Hold != 1 {
		t.Fatal("did not count the first partial beat")
	}
	v.Step(0)
	if r := v.Regulation(); r.Response != Steady || r.Cooldown != restBeats {
		t.Fatal(r)
	}
}

func TestBrakeIsVisibleOnTheFirstBeatToCrossTheThreshold(t *testing.T) {
	v := openCombat(t)
	for range WindowBeats {
		v.Step(200)
		r := v.Regulation()
		if r.Change*100 >= brakeAt*r.Opening {
			if r.Response != Braking || r.Hold != responseBeats || r.GrowthLeft != 0 || r.Brakes != 1 {
				t.Fatal("late brake", r)
			}
			return
		}
	}
	t.Fatal("never reached the threshold")
}

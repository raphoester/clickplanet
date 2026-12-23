package organism

import (
	"errors"
	"reflect"
	"testing"
)

func twoShores(t *testing.T) (*field, *Invasion) {
	t.Helper()
	g := hexes()
	for id, neighbors := range hexes().links {
		for _, n := range neighbors {
			g.links[id+4000] = append(g.links[id+4000], n+4000)
		}
	}
	v, err := Erupt(g, OutbreakRules(), at(0, 0), at(0, 0)+4000)
	if err != nil {
		t.Fatal(err)
	}
	return g, v
}

func TestTwoColoniesAndCounterattack(t *testing.T) {
	g, v := twoShores(t)
	if err := v.Tune(Settings{Strength: 200}); err != nil {
		t.Fatal(err)
	}
	expected := []int{1, 7, 16, 36, 65, 107, 189, 296, 434, 602, 800}
	for beat := 0; beat <= OpeningBeats+CounterBeats; beat++ {
		r := v.Regulation()
		if r.Remaining != max(0, OpeningBeats-beat) || r.SporeIn != max(0, SporeBeat-beat) || (v.Cells[r.Spore] != nil) != (beat >= SporeBeat) {
			t.Fatal("wrong flight timing", beat, r)
		}
		if beat < len(expected)-1 {
			if len(v.Cells) != expected[beat] || v.Strike(r.Origin).Hit || v.Enclose(r.Origin).Hit {
				t.Fatal("unprotected or mistimed wave", beat, len(v.Cells))
			}
		} else if r.Counter != OpeningBeats+CounterBeats-beat || len(v.Cells) != OpeningSize || len(v.Hearts) != 12 || len(v.Filaments()) != 0 {
			t.Fatal("counterattack", beat, r, len(v.Cells), len(v.Hearts))
		}
		if beat == OpeningBeats {
			area, hearts := 0, 0
			for id := range v.Cells {
				if id > 4000 {
					area++
				}
			}
			for id, h := range v.Hearts {
				if id > 4000 {
					hearts++
				}
				if !h.Mature || h.Reserve != OpeningEnergy {
					t.Fatal("weak founding heart", id, h)
				}
			}
			if area != ColonySize || hearts != openingHearts {
				t.Fatal("unbalanced colonies", area, hearts)
			}
		}
		saved, err := Restore(g, 8000, v.Checkpoint())
		if err != nil {
			t.Fatal("restore", beat, err)
		}
		if beat == 2 || beat == 14 {
			if err = saved.Tune(Settings{Strength: 200, Paused: true}); err != nil {
				t.Fatal(err)
			}
			saved.Step(500)
			// Paid clicks continue to train the activity estimate during a pause.
			v.Observe(500)
			if saved.Beat != beat {
				t.Fatal("paused timer", beat)
			}
			if err = saved.Tune(r.Settings); err != nil {
				t.Fatal(err)
			}
		}
		v.Step(1000)
		saved.Step(1000)
		if !reflect.DeepEqual(saved.View(), v.View()) {
			t.Fatal("restored wave diverged", beat)
		}
	}
	if len(v.Cells) <= OpeningSize || len(v.Cells) > OpeningSize+60 {
		t.Fatal("unexpected growth after counterattack", len(v.Cells))
	}
}

func TestSingleWorldColonySurvivesRestartWithoutSpawningASpore(t *testing.T) {
	g := hexes()
	v, err := EruptSingle(g, OutbreakRules(), at(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	broken := v.Checkpoint()
	broken.Single = false
	if _, err := Restore(g, 8000, broken); !errors.Is(err, ErrCheckpoint) {
		t.Fatal("single world wave was accepted as the old drill", err)
	}
	for beat := 0; beat <= OpeningBeats+CounterBeats; beat++ {
		v, err = Restore(g, 8000, v.Checkpoint())
		if err != nil {
			t.Fatal("restore", beat, err)
		}
		r := v.Regulation()
		if r.Spore != 0 || r.SporeIn != 0 || r.Remaining != max(0, OpeningBeats-beat) {
			t.Fatal("unexpected landing or timer", beat, r)
		}
		if beat >= OpeningBeats && (r.Counter != OpeningBeats+CounterBeats-beat || len(v.Cells) != ColonySize || len(v.Hearts) != openingHearts) {
			t.Fatal("single front during counterattack", beat, r, len(v.Cells), len(v.Hearts))
		}
		if beat == OpeningBeats {
			for _, h := range v.Hearts {
				if !h.Mature || h.Reserve != OpeningEnergy {
					t.Fatal("unexpected energy", h)
				}
			}
		}
		v.Step(1000)
	}
	if len(v.Cells) <= ColonySize || len(v.Cells) > ColonySize+48 {
		t.Fatal("unexpected growth after single counterattack", len(v.Cells))
	}
}

func TestLateProtectionStopsTheOnlySpore(t *testing.T) {
	g, v := twoShores(t)
	s := v.Checkpoint()
	s.SecondOrder[1] = s.Order[1]
	if _, err := Restore(g, 8000, s); !errors.Is(err, ErrCheckpoint) {
		t.Fatal("overlapping plans accepted", err)
	}
	for range SporeBeat - 1 {
		v.Step(0)
	}
	spore := v.Regulation().Spore
	g.blocked.Add(spore)
	v.Step(0)
	g.blocked.Delete(spore)
	restored, err := Restore(g, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	for range OpeningBeats - SporeBeat {
		restored.Step(0)
	}
	if len(restored.Cells) != ColonySize || restored.Cells[spore] != nil || len(restored.Hearts) != openingHearts {
		t.Fatal("blocked spore was rerouted or retried")
	}
	edge := restored.Front()[0]
	if !restored.Strike(edge).Hit || restored.Regulation().Counter != CounterBeats {
		t.Fatal("counterattack should accept damage")
	}
}

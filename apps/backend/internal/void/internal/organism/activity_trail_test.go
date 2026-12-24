package organism

import (
	"errors"
	"testing"
)

type twoDestinations struct{ migrationField }

// Separate shores of the second plain, both legally within range.
func (g twoDestinations) LandingSites(_, _ uint32, _ bool) []uint32 {
	return []uint32{at(-9, 0) + nextLand, at(9, 0) + nextLand}
}

func (g twoDestinations) Proximity(a, b uint32) float64 {
	if a == b {
		return 1
	}
	return 0
}

func TestQuietLandingPrefersTheUnplayedSiteAndForgetsStaleTraffic(t *testing.T) {
	v, field := flightFixture(t)
	m := v.motion
	m.ground = twoDestinations{field}
	hot, quiet := at(-9, 0)+nextLand, at(9, 0)+nextLand
	parent := v.Hearts[at(0, 0)]
	v.Power = 3
	v.ObserveSites([]uint32{hot, hot, hot}, 8000)
	if m.pressure(hot, nearLanding) != 1 || m.pressure(quiet, nearLanding) != 0 || v.Power != 3 {
		t.Fatal("sampling counted a burst as several pulses or granted income")
	}
	v.planFlight(parent)
	if m.Flight.To != quiet {
		t.Fatalf("chose an active shore over the empty one: %+v", m.Flight)
	}
	// A defender can still deny the quiet landing.
	m.Flight = Flight{}
	field.blocked.Add(quiet)
	v.planFlight(parent)
	if m.Flight.To != hot {
		t.Fatalf("flight bypassed the shield at the quiet site: %+v", m.Flight)
	}
	m.Flight = Flight{}
	for range activityBeats {
		v.Beat++
		v.advanceMigration()
	}
	if m.pressure(hot, nearLanding) != 0 {
		t.Fatal("traffic never expired")
	}
}

func TestActivityTrailSurvivesACommitWithoutRetainingInvalidIDs(t *testing.T) {
	v, g := flightFixture(t)
	v.ObserveSites([]uint32{9000}, 8000)
	if v.motion.recent != (activityTrail{}) {
		t.Fatal("accepted off-world click")
	}
	v.ObserveSites([]uint32{at(0, 0) + nextLand}, 8000)
	v.interrupt(at(-9, 0))
	save := v.Checkpoint()
	got, err := Restore(g, 8000, save)
	if err != nil {
		t.Fatal(err)
	}
	if got.motion.recent != v.motion.recent || got.motion.pressure(at(0, 0), nearBattle) != 1 || got.motion.pressure(at(0, 0)+nextLand, nearBattle) != 1 {
		t.Fatal("lost the strike or the ordinary activity across a restart")
	}
	save.Motion.Recent[0][1] = 9000
	if _, err := Restore(g, 8000, save); !errors.Is(err, ErrCheckpoint) {
		t.Fatal("restored a heat sample outside the board")
	}
}

type sampledShores struct {
	migrationField
	seeds    []uint32
	overseas []bool
}

func (s *sampledShores) LandingSites(_, seed uint32, overseas bool) []uint32 {
	s.seeds = append(s.seeds, seed)
	s.overseas = append(s.overseas, overseas)
	if len(s.seeds) == 1 {
		return []uint32{at(-9, 0) + nextLand}
	}
	return []uint32{at(9, 0) + nextLand}
}

func TestFlightSearchResamplesOnlyWhenBlockedWithinTheSameRange(t *testing.T) {
	v, field := flightFixture(t)
	s := &sampledShores{migrationField: field}
	m := v.motion
	m.ground = s
	m.Attempts = 2
	parent := v.Hearts[at(0, 0)]
	field.blocked.Add(at(-9, 0) + nextLand)
	v.planFlight(parent)
	if len(s.seeds) != 2 || s.seeds[0] == s.seeds[1] || !s.overseas[0] || !s.overseas[1] ||
		m.Attempts != 3 || m.Flight.To != at(9, 0)+nextLand {
		t.Fatalf("changed range or skipped a legal landing: %+v %+v", s, m.Flight)
	}

	// No legal shore. Bound the work and leave the parent's reserve alone.
	s.seeds, s.overseas = nil, nil
	m.Flight = Flight{}
	field.blocked.Add(at(9, 0) + nextLand)
	v.planFlight(parent)
	if len(s.seeds) != 3 || m.Attempts != 4 || m.Wait != retryRest || m.Flight.From != 0 || parent.Reserve != matureCapacity {
		t.Fatalf("expected one failed search with three samples: %+v %+v", s, m.Flight)
	}
}

func TestBusyRegionStillHasAGrowthDirection(t *testing.T) {
	v, _ := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	for i := range v.motion.recent {
		v.motion.recent[i][0] = f.To
	}
	if !v.aim(v.motion.colonies[f.To], f.To) {
		t.Fatal("activity alone stopped a legal shoot")
	}
}

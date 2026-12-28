package organism

import "time"

const (
	trendBeats    = int(5 * time.Minute / Period)
	trendSamples  = trendBeats / WindowBeats
	recoveryBeats = int(2 * time.Minute / Period)
)

// Each 30-second boundary records cumulative counters. Eleven boundaries
// cover five minutes, including the opening population. No tile history,
// player identities or wall clock are needed to resume the same window.
type census struct {
	Area, Hearts, Fronts  int
	Deaths, Paid, Strikes int
}

type trendWindow struct {
	Samples                [trendSamples + 1]census
	Count, Cursor, Partial int
	Deaths, Paid, Strikes  int
	Recovery, Cooldown     int
}

type Trend struct {
	Beats, Births, Deaths                        int
	InitialArea, FinalArea                       int
	InitialFronts, FinalFronts                   int
	Paid, PaidStrikes                            int
	Declining                                    bool
	RecoveryPoints, RecoveryBeats, CooldownBeats int
}

func (t *trendWindow) valid() bool {
	if t.Count < 0 || t.Count > len(t.Samples) || t.Cursor < 0 || t.Cursor >= len(t.Samples) ||
		t.Count < len(t.Samples) && t.Cursor != t.Count || t.Partial < 0 || t.Partial >= WindowBeats ||
		t.Recovery < 0 || t.Recovery > recoveryBeats || t.Cooldown < t.Recovery || t.Cooldown > trendBeats {
		return false
	}
	last := census{}
	for i := t.Count; i > 0; i-- {
		s := t.back(i - 1)
		if s.Area < s.Hearts || s.Hearts < 0 || s.Fronts < 0 || s.Fronts > s.Hearts/3 ||
			s.Deaths < last.Deaths || s.Hearts+s.Deaths < last.Hearts+last.Deaths ||
			s.Strikes < last.Strikes || s.Paid-last.Paid < s.Strikes-last.Strikes {
			return false
		}
		last = s
	}
	return t.Deaths >= last.Deaths && t.Strikes >= last.Strikes && t.Paid-last.Paid >= t.Strikes-last.Strikes
}

func (t *trendWindow) back(n int) census {
	return t.Samples[(t.Cursor+len(t.Samples)-1-n)%len(t.Samples)]
}

func (t *trendWindow) report() Trend {
	if t.Count < 2 {
		return Trend{}
	}
	start, end := t.back(t.Count-1), t.back(0)
	lost := start.Hearts - end.Hearts
	deaths := end.Deaths - start.Deaths
	// A relocation changes the address but never the population. Count
	// simultaneous kills and births even on a flat population curve.
	return Trend{
		Beats: (t.Count - 1) * WindowBeats, Deaths: deaths, Births: deaths - lost,
		InitialArea: start.Area, FinalArea: end.Area,
		InitialFronts: start.Fronts, FinalFronts: end.Fronts,
		Paid: end.Paid - start.Paid, PaidStrikes: end.Strikes - start.Strikes,
		Declining: t.Count == len(t.Samples) && lost >= 3 && 5*lost >= start.Hearts &&
			(end.Fronts < start.Fronts || 100*end.Area <= 85*start.Area),
		RecoveryBeats: t.Recovery, CooldownBeats: t.Cooldown,
	}
}

func (v *Invasion) WorldTrend() Trend {
	if v.event == nil {
		return Trend{}
	}
	r := v.event.trend.report()
	r.RecoveryPoints = v.event.recoveryPoints()
	return r
}

// Only the world host knows which accepted hits were direct, paid strikes.
// The practice room and the offline encounters keep their own click model.
func (v *Invasion) WorldStep(paid, strikes int) {
	v.Step(paid)
	e := v.event
	if e == nil || !e.outbreak() || e.wave != nil || e.settings.Paused || len(v.Cells) == 0 {
		return
	}
	t := &e.trend
	if t.Count > 0 {
		t.Recovery = max(0, t.Recovery-1)
		t.Cooldown = max(0, t.Cooldown-1)
		t.Paid += paid
		t.Strikes += strikes
		t.Partial++
		if t.Partial < WindowBeats {
			return
		}
	}
	// A colony with two or fewer hearts is one breach away from being
	// alone. Count by landing, including descendants of a dead founder.
	fronts := 0
	hearts := make(map[uint32]int)
	for _, h := range v.Hearts {
		hearts[h.Home]++
		if h.Home != 0 && hearts[h.Home] == 3 {
			fronts++
		}
	}
	t.Samples[t.Cursor] = census{
		Area: len(v.Cells), Hearts: len(v.Hearts), Fronts: fronts,
		Deaths: t.Deaths, Paid: t.Paid, Strikes: t.Strikes,
	}
	t.Cursor = (t.Cursor + 1) % len(t.Samples)
	t.Count = min(t.Count+1, len(t.Samples))
	t.Partial = 0
	e.reviewLosses()
}

func (e *event) reviewLosses() {
	t := &e.trend
	r := t.report()
	if !r.Declining || !e.settings.Automatic || e.settings.Contain || e.settings.Strength == MaxStrength {
		t.Recovery = 0
		return
	}
	now, previous := t.back(0), t.back(1)
	// A successful rally should win. Check the last interval as well
	// as the longer average so a fresh push needn't wait five minutes.
	// Give players the benefit of one indivisible click at the boundary.
	if now.Hearts < 2 || now.Paid == previous.Paid || 100*(r.PaidStrikes+1) >= 35*r.Paid ||
		100*(now.Strikes-previous.Strikes+1) >= 35*(now.Paid-previous.Paid) {
		t.Recovery = 0
		return
	}
	if t.Cooldown == 0 && e.response == Steady {
		t.Recovery, t.Cooldown = recoveryBeats, trendBeats
	}
}

func (e *event) recoveryPoints() int {
	if e.trend.Recovery == 0 || e.response != Steady || !e.settings.Automatic || e.settings.Contain || e.settings.Paused {
		return 0
	}
	base := e.settings.Strength
	return e.support.adjust(min(MaxStrength, base+min(25, base/4))) - e.strength()
}

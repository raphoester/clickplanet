package organism

import "testing"

// Two births and eight losses, four fronts down to three. Territory is
// flat, as can happen when other fronts keep expanding in the meantime.
func retreat() event {
	e := event{settings: Settings{Automatic: true, Strength: 175}}
	w := &e.trend
	w.Count = len(w.Samples)
	for i := range w.Samples {
		w.Samples[i] = census{Area: 2000, Hearts: 20, Fronts: 4, Paid: 100 * i, Strikes: 30 * i}
	}
	last := &w.Samples[trendSamples]
	last.Hearts, last.Deaths, last.Fronts = 14, 8, 3
	w.Paid, w.Strikes, w.Deaths = last.Paid, last.Strikes, last.Deaths
	return e
}

func TestTrendProtectsOnlyARealRetreatBelowRallyShare(t *testing.T) {
	e := retreat()
	e.reviewLosses()
	r := e.trend.report()
	if !e.trend.valid() || r.Births != 2 || r.Deaths != 8 || r.Beats != 200 || !r.Declining ||
		r.RecoveryBeats != 80 || r.CooldownBeats != 200 || e.recoveryPoints() != 25 || e.strength() != 175 {
		t.Fatalf("unexpected recovery %+v", r)
	}
	e.trend.Recovery--
	e.reviewLosses()
	if e.trend.Recovery != 79 {
		t.Fatal("repeated review extended the boost")
	}
	e.trend.Recovery = 0
	e.reviewLosses()
	if e.trend.Recovery != 0 {
		t.Fatal("restarted inside cooldown")
	}
	for _, step := range []struct {
		name   string
		change func(*event, *census)
		want   int
	}{
		{"territory loss", func(_ *event, c *census) { c.Fronts, c.Area = 4, 1700 }, 25},
		{"isolated kills", func(_ *event, c *census) { c.Fronts = 4 }, 0},
		{"offset by births", func(_ *event, c *census) { c.Hearts = 20 }, 0},
		{"less than a fifth", func(_ *event, c *census) { c.Hearts = 17 }, 0},
		{"no last stand", func(_ *event, c *census) { c.Hearts, c.Fronts, c.Deaths = 1, 0, 19 }, 0},
		{"no activity", func(_ *event, c *census) { c.Paid, c.Strikes = 900, 270 }, 0},
		{"last interval rally", func(_ *event, c *census) { c.Strikes = 305 }, 0},
		{"one click short", func(_ *event, c *census) { c.Strikes = 304 }, 0},
		{"long rally", func(e *event, c *census) { e.trend.Samples[9].Strikes, c.Strikes = 320, 350 }, 0},
		{"manual", func(e *event, _ *census) { e.settings.Automatic = false }, 0},
		{"contain", func(e *event, _ *census) { e.settings.Contain = true }, 0},
		{"emergency", func(e *event, _ *census) { e.response = Defending }, 0},
		{"brake", func(e *event, _ *census) { e.response = Braking }, 0},
		{"headroom", func(e *event, _ *census) { e.settings.Strength = 290 }, 10},
		{"low setting", func(e *event, _ *census) { e.settings.Strength = 40 }, 10},
	} {
		t.Run(step.name, func(t *testing.T) {
			v := retreat()
			step.change(&v, &v.trend.Samples[trendSamples])
			v.reviewLosses()
			if got := v.recoveryPoints(); got != step.want {
				t.Fatalf("got %d points, want %d", got, step.want)
			}
		})
	}
}

func TestTrendSurvivesRestartAndRotatesWhileRunning(t *testing.T) {
	v, ground := flightFixture(t)
	v.motion.Wait = migrationRest
	v.WorldStep(1, 0)
	for range trendBeats - 1 {
		v.WorldStep(4, 1)
	}
	if r := v.WorldTrend(); r.Beats != trendBeats-WindowBeats || r.Declining {
		t.Fatalf("incomplete window: %+v", r)
	}
	v.event.settings.Paused = true
	before := v.event.trend
	v.WorldStep(7, 3)
	if v.event.trend != before {
		t.Fatal("pause advanced the window")
	}
	v.event.settings.Paused = false
	save := v.Checkpoint()
	restored, err := Restore(ground, 8000, save)
	if err != nil {
		t.Fatal(err)
	}
	restored.WorldStep(4, 1)
	if r := restored.WorldTrend(); r.Beats != trendBeats || r.Paid != 800 || r.PaidStrikes != 200 {
		t.Fatalf("lost a partial sample: %+v", r)
	}
	for range WindowBeats {
		restored.WorldStep(2, 0)
	}
	if r := restored.WorldTrend(); r.Paid != 760 || r.PaidStrikes != 180 || !restored.event.trend.valid() {
		t.Fatalf("failed to evict the oldest interval: %+v", r)
	}
	save.Trend.Strikes = save.Trend.Paid + 1
	if _, err := Restore(ground, 8000, save); err == nil {
		t.Fatal("accepted impossible paid click counts")
	}
	save.Trend = trendWindow{}
	if _, err := Restore(ground, 8000, save); err != nil {
		t.Fatal("rejected pre-trend save", err)
	}
}

func TestTrendRecoveryOnlyFeedsQuietHearts(t *testing.T) {
	v, _ := divisionFixture(t)
	e := retreat()
	v.event.trend = e.trend
	v.event.settings = e.settings
	v.Power = 20
	groups, _ := v.partition()
	groups[0].freshHit = true
	groups[1].guarding = true
	groups[2].heart.Wounded = v.Beat
	v.feed(groups)
	before := []float64{groups[0].income, groups[1].income, groups[2].income, groups[3].income}
	v.event.reviewLosses()
	v.feed(groups)
	for i := range 3 {
		if groups[i].income != before[i] {
			t.Fatalf("increased defence on heart %d", i)
		}
	}
	if groups[3].income <= before[3] {
		t.Fatal("quiet heart received no support")
	}
	v.event.trend.Samples[trendSamples].Strikes = 308
	v.event.reviewLosses()
	if v.event.trend.Recovery != 0 {
		t.Fatal("rally did not cancel existing boost")
	}
	v.event.trend.Recovery = 80
	if err := v.Tune(Settings{Strength: 125, Automatic: true}); err != nil || v.event.trend.Recovery != 0 {
		t.Fatal("operator power change did not take precedence")
	}
}

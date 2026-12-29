package sequencer_test

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/detect"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/sequencer"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type harness struct {
	watchdog *sequencer.Watchdog
	clock    *cptime.FixedClock
}

func newHarness(rules sequencer.Rules, config sequencer.Config) *harness {
	h := &harness{clock: cptime.NewFixedClock(time.Date(2026, 9, 11, 12, 0, 0, 0, time.UTC))}
	h.watchdog = sequencer.New(config, func() sequencer.Rules { return rules }, h.clock)
	return h
}

func (h *harness) click(tile uint32) (detect.Verdict, detect.Evidence) {
	return h.clickAt(tile, detect.Point{})
}

func (h *harness) clickAt(tile uint32, position detect.Point) (detect.Verdict, detect.Evidence) {
	verdict, evidence := h.watchdog.Watch(detect.Click{
		Scope:    "caller",
		Tile:     tile,
		Position: position,
		Country:  "FR",
		At:       h.clock.Now(),
	})

	h.clock.Advance(time.Second)

	return verdict, evidence
}

func (h *harness) walk(first uint32, stride uint32, count int) (detect.Verdict, detect.Evidence) {
	var (
		verdict  detect.Verdict
		evidence detect.Evidence
	)

	for i := range count {
		verdict, evidence = h.click(first + uint32(i)*stride)
	}

	return verdict, evidence
}

func short() (sequencer.Rules, sequencer.Config) {
	return sequencer.Rules{
		MinSteps:     10,
		MinShare:     0.75,
		CertainSteps: 40,
		CertainShare: 0.95,
	}, sequencer.Config{TrackWindow: time.Hour}
}

func TestWalkingOffBoardIDsForLongEnoughIsCertain(t *testing.T) {
	h := newHarness(short())

	verdict, evidence := h.walk(1000, 1, 60)

	require.Equal(t, detect.Certain, verdict)
	assert.Equal(t, "stride", evidence.Rule)
	assert.Contains(t, evidence.Fields, detect.Field{Key: "stride", Value: int64(1)})
}

func TestAShortWalkIsOnlySuspect(t *testing.T) {
	h := newHarness(short())

	verdict, _ := h.walk(2000, 1, 15)

	assert.Equal(t, detect.Suspect, verdict, "fifteen tidy clicks is not yet a machine")
}

func TestAnyConstantStrideIsAWalk(t *testing.T) {
	h := newHarness(short())

	verdict, evidence := h.walk(3000, 7, 60)

	require.Equal(t, detect.Certain, verdict)
	assert.Contains(t, evidence.Fields, detect.Field{Key: "stride", Value: int64(7)})
}

func TestWalkingBackwardsCountsToo(t *testing.T) {
	h := newHarness(short())

	for i := range 60 {
		h.click(uint32(9000 - i))
	}

	verdict, evidence := h.click(8940)

	require.Equal(t, detect.Certain, verdict)
	assert.Contains(t, evidence.Fields, detect.Field{Key: "stride", Value: int64(-1)})
}

func TestOnlyTurnsWithinTheRepeatedStrideCount(t *testing.T) {
	h := newHarness(short())
	point := func(angle float64) detect.Point {
		return detect.Point{X: math.Cos(angle), Y: math.Sin(angle)}
	}
	h.clickAt(42, point(0.5))
	for i := range uint32(39) {
		h.clickAt(1000+i*7, point(float64(i)*0.01))
	}
	verdict, evidence := h.clickAt(1000+39*7, point(0.39))
	assert.Equal(t, detect.Suspect, verdict)
	assert.Contains(t, evidence.Fields, detect.Field{Key: "breaks", Value: 0})

	saved, err := h.watchdog.Save()
	require.NoError(t, err)
	restarted := newHarness(short())
	restarted.clock.Advance(h.clock.Now().Sub(restarted.clock.Now()))
	require.NoError(t, restarted.watchdog.Load(saved))

	verdict, evidence = restarted.clickAt(1000+40*7, point(0))
	assert.Equal(t, detect.Certain, verdict)
	assert.Contains(t, evidence.Fields, detect.Field{Key: "breaks", Value: 1})
}

func TestOneBreakInTheRunDoesNotSaveIt(t *testing.T) {
	h := newHarness(short())

	h.walk(4000, 1, 30)
	h.click(50000)
	verdict, _ := h.walk(50001, 1, 30)

	assert.Equal(t, detect.Certain, verdict)
}

func TestAHandWanderingIsClear(t *testing.T) {
	h := newHarness(short())

	steps := []int{3, -1, 12, 2, -7, 1, 40, -3, 5, 1, -22, 8, 2, 17, -4, 1, 9, -13, 6, 2}

	tile := uint32(5000)
	var verdict detect.Verdict
	for range 4 {
		for _, step := range steps {
			tile = uint32(int(tile) + step)
			verdict, _ = h.click(tile)
		}
	}

	assert.Equal(t, detect.Clear, verdict)
}

func TestLeaningOnOneTileIsNotAWalk(t *testing.T) {
	h := newHarness(short())

	var verdict detect.Verdict
	for range 60 {
		verdict, _ = h.click(6000)
	}

	assert.Equal(t, detect.Clear, verdict, "a caller sitting on one tile is the throttle's problem")
}

func TestFightingOverTwoTilesIsNotAWalk(t *testing.T) {
	h := newHarness(short())

	var verdict detect.Verdict
	for i := range 60 {
		verdict, _ = h.click(uint32(7000 + i%2))
	}

	assert.Equal(t, detect.Clear, verdict)
}

func TestStepsAgeOutOfTheWindow(t *testing.T) {
	rules, config := short()
	config.TrackWindow = time.Minute

	h := newHarness(rules, config)

	require.Equal(t, detect.Certain, func() detect.Verdict { v, _ := h.walk(8000, 1, 60); return v }())

	h.clock.Advance(10 * time.Minute)

	verdict, _ := h.click(8100)
	assert.Equal(t, detect.Clear, verdict, "a walk from an hour ago is not a walk now")
}

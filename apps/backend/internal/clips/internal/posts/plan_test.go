package posts_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/posts"
)

var (
	both   = []posts.Platform{posts.TikTok, posts.YouTube}
	tiktok = []posts.Platform{posts.TikTok}

	plan = posts.Plan{Platforms: both}
	// As the job runs: TikTok for a run's best clip alone.
	asap = posts.Plan{Platforms: both, BestOnly: tiktok}
)

func TestAPlatformThatTakesTheBestOnlyIsAskedForARunsFirstClipAlone(t *testing.T) {
	assert.Equal(t, both, asap.PlatformsOf(1, posts.GlobeReplay))
	assert.Equal(t, []posts.Platform{posts.YouTube}, asap.PlatformsOf(2, posts.GlobeReplay))
	assert.Equal(t, both, plan.PlatformsOf(2, posts.GlobeReplay), "with none that takes the best alone, every clip asks for every platform")
}

func TestACarouselGoesToTikTokAloneAndSoToARunsFirstClipAlone(t *testing.T) {
	assert.Equal(t, tiktok, asap.PlatformsOf(1, posts.Carousel))
	assert.Empty(t, asap.PlatformsOf(2, posts.Carousel))
	assert.Empty(t, posts.Plan{Platforms: []posts.Platform{posts.YouTube}}.PlatformsOf(1, posts.Carousel))
}

func TestACarouselsPostIsOnTikTokAloneAndOnNoPlatformPastTheFirstPlace(t *testing.T) {
	assert.Equal(t, tiktok, asap.Post(fightCarousel(t), 1, 2, posts.LoadedDice(0)).TakeSnapshot().Platforms)
	assert.Empty(t, asap.Post(fightCarousel(t), 2, 2, posts.LoadedDice(0)).TakeSnapshot().Platforms)
}

var tops = posts.LabSlot{At: 1, Experiment: carousel}

func TestACarouselKeepsTheLabsSlotAtTheFirstPickWhenTheCalendarTakesATikTokPostNow(t *testing.T) {
	calendar := &posts.ScriptedPlanner{Now: now}

	slot, err := asap.LabSlot(t.Context(), tops, calendar)

	require.NoError(t, err)
	assert.Equal(t, tops, slot)
	assert.Equal(t, [][]posts.Platform{tiktok}, calendar.Asked)
}

func TestACarouselTikTokWouldNotPostNowLeavesItsPickToTheControl(t *testing.T) {
	calendar := &posts.ScriptedPlanner{Held: true}

	slot, err := asap.LabSlot(t.Context(), tops, calendar)

	require.NoError(t, err)
	assert.False(t, slot.On(), "out of TikTok's hours, or its day posted")
}

func TestACarouselAtAPickTikTokNeverTakesIsTheControlsWithNoCalendarAsked(t *testing.T) {
	calendar := &posts.ScriptedPlanner{Now: now}

	second, err := asap.LabSlot(t.Context(), posts.LabSlot{At: 2, Experiment: carousel}, calendar)
	require.NoError(t, err)
	assert.False(t, second.On())

	youtube, err := posts.Plan{Platforms: []posts.Platform{posts.YouTube}}.LabSlot(t.Context(), tops, calendar)
	require.NoError(t, err)
	assert.False(t, youtube.On(), "a run on YouTube alone")

	assert.Empty(t, calendar.Asked)
}

func TestAClipOfTheGlobeKeepsItsSlotWithNoCalendarAsked(t *testing.T) {
	calendar := &posts.ScriptedPlanner{Held: true}
	report := posts.LabSlot{At: 2, Experiment: posts.Experiment{Name: "war-report", Brief: "One thread.", Format: posts.GlobeReplay, Narrated: true}}

	slot, err := asap.LabSlot(t.Context(), report, calendar)

	require.NoError(t, err)
	assert.Equal(t, report, slot)
	assert.Empty(t, calendar.Asked)
}

func TestACalendarThatCannotBeReadForACarouselFailsTheSlot(t *testing.T) {
	unreachable := errors.New("ssh failed to ask PlanPost")

	_, err := asap.LabSlot(t.Context(), tops, &posts.ScriptedPlanner{Failed: unreachable})

	require.ErrorIs(t, err, unreachable)
}

func TestARunMakesAsManyClipsAsThePlatformWithTheMostRoomTakesAndNoMoreThanPerRun(t *testing.T) {
	assert.Equal(t, 2, plan.Clips(2, map[posts.Platform]int{posts.TikTok: 10, posts.YouTube: 8}))
	assert.Equal(t, 1, plan.Clips(2, map[posts.Platform]int{posts.TikTok: 0, posts.YouTube: 1}))
	assert.Equal(t, 0, plan.Clips(2, map[posts.Platform]int{posts.TikTok: 0, posts.YouTube: 0}))
	assert.Equal(t, 0, plan.Clips(2, nil))
}

func TestAPlatformThatTakesTheBestOnlyMakesOneClipARun(t *testing.T) {
	assert.Equal(t, 1, asap.Clips(2, map[posts.Platform]int{posts.TikTok: 3, posts.YouTube: 0}))
	assert.Equal(t, 2, asap.Clips(2, map[posts.Platform]int{posts.TikTok: 3, posts.YouTube: 12}))
	assert.Equal(t, 0, asap.Clips(2, map[posts.Platform]int{posts.TikTok: 0, posts.YouTube: 0}))
}

func TestARunOnTikTokAloneCountsTikTokAlone(t *testing.T) {
	alone := posts.Plan{Platforms: tiktok}

	assert.Equal(t, 0, alone.Clips(2, map[posts.Platform]int{posts.TikTok: 0, posts.YouTube: 12}))
	assert.Equal(t, 2, alone.Clips(2, map[posts.Platform]int{posts.TikTok: 3}))
}

func TestAPostIsItsClipOnThePlatformsOfItsPlaceUntilItsSlotSaysOtherwise(t *testing.T) {
	post := asap.Post(clip(t, 2, "SECOND"), 2, 2, posts.LoadedDice(0))

	assert.Equal(t, []posts.Platform{posts.YouTube}, post.TakeSnapshot().Platforms)
	assert.Equal(t, [2]int{2, 2}, [2]int{post.TakeSnapshot().RunPosition, post.TakeSnapshot().RunSize})

	at := time.Date(2026, 10, 24, 12, 58, 0, 0, time.UTC)
	placed := post.At(posts.Slot{At: at, Platforms: []posts.Platform{posts.YouTube}})
	assert.Equal(t, at, placed.TakeSnapshot().At)
	assert.True(t, post.TakeSnapshot().At.IsZero(), "a slot makes a new post")
}

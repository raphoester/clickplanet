package bench_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration/usecases/bench_usecase"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
)

var (
	until = time.Date(2026, 11, 20, 8, 24, 0, 0, time.UTC)
	found = posts.Findings{
		Until: until,
		Fronts: []posts.Front{{
			Phases:    []posts.FrontPhase{{Leader: "fr", Took: 5000}},
			Countries: []posts.FrontCountry{{Code: "tr", Continent: "Middle East", HoldersStart: map[string]int{"tr": 2000}, Takers: map[string]int{"fr": 5000}}},
			Flags: []posts.FrontFlag{
				{Code: "fr", Continent: "Europe", Took: 5000, Lost: 3000, TookFrom: map[string]int{"tr": 5000}},
				{Code: "tr", Continent: "Middle East", Took: 3000, Lost: 5000, TookFrom: map[string]int{"fr": 3000}},
			},
		}},
		Seasonal: []posts.Seasonal{{Title: "PALAU WINS DAY 18", Key: posts.StoryKey{Flag: "pw", Continent: "the world", Angle: posts.DayWon, Round: "0.18"}}},
	}
	invasion = posts.Story{
		Front: 1, Kind: posts.Battle, Attacker: "fr", Rival: "tr", TakenFrom: []string{"tr"}, Countries: []string{"tr"},
		Headline: "FRANCE INVADES TURKEY", Teasers: []string{"TURKEY UNDER ATTACK"}, Call: "DEFEND TURKEY", Look: posts.Dive,
	}
	correspondent = narration.Tone{Name: "correspondent", Brief: "# War correspondent"}
	deadpan       = narration.Tone{Name: "deadpan", Brief: "# Deadpan"}
)

type written posts.Findings

func (w written) Findings(context.Context) (posts.Findings, error) {
	return posts.Findings(w), nil
}

type editor struct {
	stories []posts.Story
	offers  []posts.Offer
}

func (e *editor) Edit(_ context.Context, offer posts.Offer) (posts.Edition, posts.Spend, error) {
	e.offers = append(e.offers, offer)
	return posts.Edition{Stories: e.stories, Why: "the war"}, posts.Spend{Model: "gpt-6-luna", USD: 0.002}, nil
}

type writer struct {
	requests []narration.Request
	models   []narration.Model
	refuse   narration.ToneName
}

var errRefused = errors.New("the model refused")

func (w *writer) Write(_ context.Context, model narration.Model, request narration.Request) (narration.Script, posts.Spend, error) {
	w.requests = append(w.requests, request)
	w.models = append(w.models, model)
	if request.Tone.Name == w.refuse {
		return narration.Script{}, posts.Spend{Model: string(model), USD: 0.01}, errRefused
	}
	return narration.Script{Script: posts.Script{Title: "DAY 9", Lines: []string{string(request.Tone.Name)}, Phases: []int{1}}}, posts.Spend{Model: string(model), USD: 0.05}, nil
}

func facts(posts.Findings, posts.Story) (string, error) {
	return `{"front":{"front":1}}`, nil
}

func TestEachStoryTheEditorChoseIsWrittenInEachToneByEachModel(t *testing.T) {
	model := &editor{stories: []posts.Story{invasion}}
	scripts := &writer{refuse: "deadpan"}
	round := bench_usecase.Round{Stories: 2, Tones: []narration.Tone{correspondent, deadpan}, Models: []narration.Model{narration.Terra, narration.Luna}, Day: 9}

	bench, err := bench_usecase.New(written(found), model, facts, scripts, round).Execute(t.Context())

	require.NoError(t, err)
	require.Len(t, model.offers, 1)
	assert.Equal(t, 2, model.offers[0].Slots(), "no day won takes a slot: the editor fills them all")
	assert.Equal(t, until, model.offers[0].Now, "the moment the findings measured, not the bench's")
	require.Len(t, bench.Stories, 1)
	assert.Equal(t, "FRANCE INVADES TURKEY", bench.Stories[0].Headline)
	require.Len(t, bench.Entries, 4)
	assert.Equal(t, []narration.Model{narration.Terra, narration.Luna, narration.Terra, narration.Luna}, scripts.models)
	assert.Equal(t, narration.Request{Story: bench.Stories[0], Facts: `{"front":{"front":1}}`, Tone: correspondent, Day: 9, Phases: found.Fronts[0].Phases}, scripts.requests[0])
	assert.Equal(t, narration.Entry{
		Story: 1, Tone: "correspondent", Model: narration.Terra,
		Script: narration.Script{Script: posts.Script{Title: "DAY 9", Lines: []string{"correspondent"}, Phases: []int{1}}},
		Spend:  posts.Spend{Model: "gpt-6.1-terra", USD: 0.05},
	}, bench.Entries[0])
	assert.Equal(t, "the model refused", bench.Entries[2].Failed, "one refusal leaves the others to compare")
	assert.Empty(t, bench.Entries[2].ValidationWarning)
	assert.InDelta(t, 0.002+0.05+0.05+0.01+0.01, bench.USD(), 1e-9)
	assert.Equal(t, "the war", bench.Editorial.Why)
}

func TestTheBenchKeepsAScriptThatMissesTheFrontsLastPhaseWithAWarning(t *testing.T) {
	twoPhases := found
	front := found.Fronts[0]
	front.Phases = []posts.FrontPhase{{Leader: "fr", Took: 5000}, {Leader: "tr", Took: 3000}}
	twoPhases.Fronts = []posts.Front{front}
	model := &editor{stories: []posts.Story{invasion}}
	round := bench_usecase.Round{Stories: 1, Tones: []narration.Tone{deadpan}, Models: []narration.Model{narration.Terra}}

	bench, err := bench_usecase.New(written(twoPhases), model, facts, &writer{}, round).Execute(t.Context())

	require.NoError(t, err)
	require.Len(t, bench.Entries, 1)
	entry := bench.Entries[0]
	assert.Empty(t, entry.Failed)
	assert.Contains(t, entry.ValidationWarning, "the 2 phases are not all told")
	assert.Equal(t, posts.Script{Title: "DAY 9", Lines: []string{"deadpan"}, Phases: []int{1}}, entry.Script.Script)
	assert.InDelta(t, 0.052, bench.USD(), 1e-9)
}

func TestABenchWithNoPhasesAsksNoWriter(t *testing.T) {
	older := found
	front := older.Fronts[0]
	front.Phases = nil
	older.Fronts = []posts.Front{front}
	model := &editor{stories: []posts.Story{invasion}}
	scripts := &writer{}
	round := bench_usecase.Round{Stories: 1, Tones: []narration.Tone{deadpan}, Models: []narration.Model{narration.Terra}}

	_, err := bench_usecase.New(written(older), model, facts, scripts, round).Execute(t.Context())

	require.ErrorIs(t, err, narration.ErrNoPhases)
	assert.Empty(t, scripts.requests)
}

func TestTheBenchExplainsWhyNoStoryReachedTheWriter(t *testing.T) {
	story := invasion
	story.Line = "Germany took 2,700 tiles from France. France took 2,200 from Germany."
	scripts := &writer{}
	bench, err := bench_usecase.New(written(found), &editor{stories: []posts.Story{story}}, facts, scripts, bench_usecase.Round{Stories: 1}).Execute(t.Context())
	require.NoError(t, err)
	require.Len(t, bench.Skipped, 1)
	assert.Contains(t, bench.Skipped[0], "over 60 letters")
	assert.Empty(t, scripts.requests)
}

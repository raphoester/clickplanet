package display_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/clips"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/display"
)

func summaryOf(t *testing.T, editorial clips.Editorial) string {
	t.Helper()

	return summaryOfChoice(t, clips.Choice{Editorial: editorial})
}

func summaryOfChoice(t *testing.T, choice clips.Choice) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "summary.md")
	require.NoError(t, display.Editorial(path, choice))
	written, err := os.ReadFile(path) //nolint:gosec // the file the test wrote.
	if os.IsNotExist(err) {
		return ""
	}
	require.NoError(t, err)
	return string(written)
}

var spend = clips.Spend{Model: "gpt-6-luna", InputTokens: 3000, OutputTokens: 400, USD: 0.0005}

func TestTheSummarySaysTheModelChoseTheRunAndWhatItCost(t *testing.T) {
	spend := spend
	spend.CacheWriteTokens = 1800

	summary := summaryOf(t, clips.Editorial{Asked: true, Why: "Brazil is fresher.", Spend: spend})

	assert.Equal(t, "**Editor: the model.** Brazil is fresher. `gpt-6-luna`: 4800 tokens in (1800 written to the cache, "+
		"0 read from it), 400 out, about $0.0005.\n\n", summary)
}

func TestTheSummarySaysWhyTheEditorGaveNoAnswer(t *testing.T) {
	summary := summaryOf(t, clips.Editorial{Asked: true, Failed: "the model refused (general_harms)", Spend: spend})

	assert.Contains(t, summary, "**Editor unavailable. Only seasonal clips can run.** the model refused (general_harms). `gpt-6-luna`")
}

func TestTheSummarySaysWhenNothingWasAsked(t *testing.T) {
	assert.Equal(t, "**Editor: the model**, with nothing to decide: no call.\n\n", summaryOf(t, clips.Editorial{}))
}

func TestNoSummaryFileIsNoSummary(t *testing.T) {
	require.NoError(t, display.Editorial("", clips.Choice{Editorial: clips.Editorial{Asked: true, Spend: spend}}))
}

func TestTheSummarySaysWhatTheLabsExperimentGot(t *testing.T) {
	slot := clips.LabSlot{At: 1, Experiment: clips.Experiment{Name: "far-invasion"}}

	told := summaryOfChoice(t, clips.Choice{Lab: slot, LabTold: true})
	fellBack := summaryOfChoice(t, clips.Choice{Lab: slot})

	assert.Contains(t, told, "**Lab:** `far-invasion` at pick 1.\n\n")
	assert.Contains(t, fellBack, "**Lab:** `far-invasion` drawn at pick 1, with no story that holds: the control's.")
	assert.NotContains(t, summaryOf(t, clips.Editorial{}), "Lab")
}

func TestTheSummarySaysWhatTheWarReportsWriterWroteOrWhyItGaveNoVoice(t *testing.T) {
	luna := clips.Spend{Model: "gpt-6-luna", InputTokens: 2500, OutputTokens: 900, USD: 0.014}
	slot := clips.LabSlot{At: 2, Experiment: clips.Experiment{Name: "war-report-phased", Narrated: true}}

	voiced := summaryOfChoice(t, clips.Choice{Lab: slot, LabTold: true, Narration: clips.Editorial{Asked: true, Why: "Palau's reign, day by day.", Spend: luna}})
	unvoiced := summaryOfChoice(t, clips.Choice{Lab: slot, Narration: clips.Editorial{Asked: true, Failed: "the model refused (general_harms)", Spend: luna}})

	assert.Contains(t, voiced, "**Writer:** Palau's reign, day by day. `gpt-6-luna`: 2500 tokens in (0 written to the cache, 0 read from it), 900 out, about $0.0140.\n\n")
	assert.Contains(t, unvoiced, "**Writer: no voice, and the lab's pick is the control's.** the model refused (general_harms). `gpt-6-luna`")
	assert.NotContains(t, summaryOfChoice(t, clips.Choice{Lab: slot, LabTold: true}), "Writer", "far invasion has no writer")
}

func TestATrialOfThePromptAlonePrintsItAndNoChoice(t *testing.T) {
	var out bytes.Buffer

	require.NoError(t, display.Trial(&out, clips.Trial{Instructions: "be an editor", Prompt: "the run"}, true))

	assert.Contains(t, out.String(), "be an editor\n=== the run ===\nthe run\n")
	assert.Contains(t, out.String(), "The prompt is 19 characters, about 4 tokens.")
	assert.NotContains(t, out.String(), "**Editor")
}

func TestATrialPrintsEachStoryChosenAsTheGeneratorTakesItAndEachSkippedWithWhy(t *testing.T) {
	var out bytes.Buffer
	trial := clips.Trial{
		Instructions: "be an editor", Prompt: "the run",
		Offer: clips.Offer{Findings: clips.Findings{Seasonal: []clips.Seasonal{{Title: "PALAU WINS DAY 18"}}}},
		Choice: clips.Choice{
			Chosen: []clips.Chosen{
				{Pick: 1, Story: clips.Story{Seasonal: 1}},
				{Pick: 2, Story: clips.Story{Front: 3, Kind: "battle", Attacker: "fr", Rival: "tr", Countries: []string{"tr"}, Headline: "FRANCE VS TURKEY"}},
			},
			Skipped:   []clips.Skipped{{Story: clips.Story{Front: 9}, Why: "no front 9 of 3"}},
			Editorial: clips.Editorial{Asked: true, Why: "the war", Spend: spend},
		},
	}

	require.NoError(t, display.Trial(&out, trial, false))

	assert.Contains(t, out.String(), "**Editor: the model.** the war.")
	assert.Contains(t, out.String(), "skipped front 9: no front 9 of 3\n")
	assert.Contains(t, out.String(), "#1 PALAU WINS DAY 18\n  --story '{\"seasonal\":1}'\n")
	assert.Regexp(t, `#2 FRANCE VS TURKEY\n  --story '\{"front": ?3, ?"kind": ?"battle"`, out.String())
}

func TestOnlyFailuresEmitStaticActionsWarnings(t *testing.T) {
	var out bytes.Buffer
	display.ModelWarnings(&out, clips.Choice{})
	assert.Empty(t, out.String())
	display.ModelWarnings(&out, clips.Choice{
		Editorial: clips.Editorial{Failed: "private details"},
		Narration: clips.Editorial{Failed: "private details"},
	})
	assert.Contains(t, out.String(), "::warning title=Clips editor unavailable::")
	assert.Contains(t, out.String(), "::warning title=Clips narration unavailable::")
	assert.NotContains(t, out.String(), "private details")
}

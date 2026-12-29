package display

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/clips"
)

// How the editor's call went, added to the summary file: what it cost and its reason, or why no answer was had, and
// what the lab's experiment got. Nothing with no file named: choose's standard output is the picks, and its log says it
// too.
func Editorial(summaryFile string, choice clips.Choice) error {
	if summaryFile == "" {
		return nil
	}
	file, err := os.OpenFile(summaryFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // the file the operator of the job named.
	if err != nil {
		return fmt.Errorf("failed to open the summary: %w", err)
	}
	defer func() { _ = file.Close() }()

	if _, err := io.WriteString(file, editorialOf(choice.Editorial)+labOf(choice)+narrationOf(choice.Narration)); err != nil {
		return fmt.Errorf("failed to write the summary: %w", err)
	}
	return nil
}

// An annotation makes a degraded run visible without blocking the seasonal clips or contaminating the picks on stdout.
// The provider's message and all generated text stay out of workflow commands.
func ModelWarnings(out io.Writer, choice clips.Choice) {
	if choice.Editorial.Failed != "" {
		_, _ = fmt.Fprintln(out, "::warning title=Clips editor unavailable::Only seasonal clips can run. Check the provider key, credit balance and job summary.")
	}
	if choice.Narration.Failed != "" {
		_, _ = fmt.Fprintln(out, "::warning title=Clips narration unavailable::The war report lost its voice. Check the job summary.")
	}
}

func editorialOf(editorial clips.Editorial) string {
	var page strings.Builder
	switch {
	case editorial.Failed != "":
		fmt.Fprintf(&page, "**Editor unavailable. Only seasonal clips can run.** %s.", oneLine(editorial.Failed))
	case editorial.Asked:
		page.WriteString("**Editor: the model.**")
		if editorial.Why != "" {
			fmt.Fprintf(&page, " %s.", oneLine(editorial.Why))
		}
	default:
		page.WriteString("**Editor: the model**, with nothing to decide: no call.")
	}
	if editorial.Asked {
		page.WriteString(spendOf(editorial.Spend))
	}
	page.WriteString("\n\n")
	return page.String()
}

func spendOf(spend clips.Spend) string {
	return fmt.Sprintf(" `%s`: %d tokens in (%d written to the cache, %d read from it), %d out, about $%.4f.",
		spend.Model, spend.InputTokens+spend.CacheWriteTokens+spend.CacheReadTokens, spend.CacheWriteTokens,
		spend.CacheReadTokens, spend.OutputTokens, spend.USD)
}

// The war report's writer's line of the summary; none when the lab told no story with a voice.
func narrationOf(narration clips.Editorial) string {
	var page strings.Builder
	switch {
	case narration.Failed != "":
		fmt.Fprintf(&page, "**Writer: no voice, and the lab's pick is the control's.** %s.", oneLine(narration.Failed))
	case narration.Asked:
		fmt.Fprintf(&page, "**Writer:** %s.", oneLine(narration.Why))
	default:
		return ""
	}
	if narration.Asked {
		page.WriteString(spendOf(narration.Spend))
	}
	page.WriteString("\n\n")
	return page.String()
}

// The lab's line of the summary; none for a run of the control alone.
func labOf(choice clips.Choice) string {
	switch {
	case !choice.Lab.On():
		return ""
	case choice.LabTold:
		return fmt.Sprintf("**Lab:** `%s` at pick %d.\n\n", choice.Lab.Experiment.Name, choice.Lab.At)
	default:
		return fmt.Sprintf("**Lab:** `%s` drawn at pick %d, with no story that holds: the control's.\n\n", choice.Lab.Experiment.Name, choice.Lab.At)
	}
}

// The editor tried on findings: the prompt, and unless only that was asked for, what it chose, as the generator's
// --story takes each story, and what it cost.
func Trial(out io.Writer, trial clips.Trial, promptOnly bool) error {
	var page strings.Builder
	page.WriteString("=== instructions (cached) ===\n" + trial.Instructions + "\n=== the run ===\n" + trial.Prompt + "\n\n")
	// A rough estimate for English and JSON. A dry run never calls the model.
	chars := len(trial.Instructions) + len(trial.Prompt)
	fmt.Fprintf(&page, "The prompt is %d characters, about %d tokens.\n", chars, chars/4)
	if !trial.Offer.Open() {
		page.WriteString("Nothing for the model to decide: the run would ask nobody.\n")
	}
	if promptOnly {
		_, err := io.WriteString(out, page.String())
		return wrapped(err)
	}

	page.WriteString(editorialOf(trial.Choice.Editorial) + labOf(trial.Choice) + narrationOf(trial.Choice.Narration))
	for i := range trial.Choice.Skipped {
		skipped := &trial.Choice.Skipped[i]
		fmt.Fprintf(&page, "skipped %s: %s\n", skipped.Story.Names(), oneLine(skipped.Why))
	}
	for i := range trial.Choice.Chosen {
		chosen := &trial.Choice.Chosen[i]
		story, err := clips.StoryJSON(chosen.Story)
		if err != nil {
			return wrapped(err)
		}
		title := chosen.Story.Headline
		if chosen.Story.Seasonal > 0 {
			title = trial.Offer.Findings.Seasonal[chosen.Story.Seasonal-1].Title
		}
		fmt.Fprintf(&page, "#%d %s\n  --story '%s'\n", chosen.Pick, title, story)
	}
	_, err := io.WriteString(out, page.String())
	return wrapped(err)
}

func wrapped(err error) error {
	if err != nil {
		return fmt.Errorf("failed to write the trial: %w", err)
	}
	return nil
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(strings.TrimSuffix(strings.TrimSpace(text), ".")), " ")
}

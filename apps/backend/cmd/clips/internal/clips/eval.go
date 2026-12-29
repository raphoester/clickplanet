package clips

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/experiments"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/generator_output"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/usecases/choose_clips_usecase"
)

// Evaluation keeps the actual picks for review. Only the ones the model supplied count towards ValidPicks.
type Evaluation struct {
	Provider   string            `json:"provider"`
	Model      WriterModel       `json:"model"`
	At         time.Time         `json:"at"`
	Expected   bool              `json:"expected"`
	ValidPicks int               `json:"validPicks"`
	Picks      []json.RawMessage `json:"picks"`
	Skipped    []string          `json:"skipped"`
	Experiment string            `json:"experiment,omitempty"`
	LabTold    bool              `json:"labTold"`
	Editor     evaluatedCall     `json:"editor"`
	Narrator   evaluatedCall     `json:"narrator"`
	USD        float64           `json:"usd"`
	LatencyMS  int64             `json:"latencyMs"`
	Failure    string            `json:"failure,omitempty"`
}

type evaluatedCall struct {
	Asked bool    `json:"asked"`
	Model string  `json:"model,omitempty"`
	USD   float64 `json:"usd"`
	Error string  `json:"error,omitempty"`
}

func callOf(call posts.Editorial) evaluatedCall {
	return evaluatedCall{Asked: call.Asked, Model: call.Spend.Model, USD: call.Spend.USD, Error: call.Failed}
}

func (e Evaluation) Failed() bool {
	return e.Failure != ""
}

// Evaluate freezes the run at the end of the replay. Only model calls leave this process, even with SSH configured.
// An invalid input stops the round before any spend. A failed model leaves the others their turn.
func Evaluate(ctx context.Context, findings, history string, config Config, models []WriterModel) ([]Evaluation, error) {
	if len(models) == 0 {
		return nil, errors.New("no models to evaluate")
	}
	found, err := generator_output.FindingsFile(findings).Findings(ctx)
	if err != nil {
		return nil, fmt.Errorf("cannot evaluate the findings: %w", err)
	}
	// The findings reader maps an absent protobuf timestamp to the Unix epoch.
	if !found.Until.After(time.Unix(0, 0)) {
		return nil, errors.New("evaluation needs findings with an end time (until)")
	}
	told, err := evaluationHistory(history)
	if err != nil {
		return nil, err
	}
	var lab posts.LabSlot
	if config.Experiment != "" {
		experiment, err := experiments.Named(config.Experiment)
		if err != nil {
			return nil, fmt.Errorf("cannot evaluate the experiment: %w", err)
		}
		lab = posts.LabSlot{At: 1, Experiment: experiment}
	}
	config = config.withDefaults()
	offer := found.Offer(config.PerRun, told, found.Until, lab)
	if config.Experiment != "" && (!offer.Open() || !offer.Lab.On()) {
		return nil, errors.New("no model slot for the requested experiment in these findings")
	}
	results := make([]Evaluation, 0, len(models))
	for _, model := range models {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("evaluation stopped: %w", err)
		}
		results = append(results, evaluateModel(ctx, config, model, offer, told))
	}
	return results, nil
}

func evaluationHistory(file string) ([]posts.Telling, error) {
	if file == "" {
		return nil, nil
	}
	input, err := os.Open(file) //nolint:gosec // the operator's saved history, read only.
	if err != nil {
		return nil, fmt.Errorf("cannot open the evaluation history: %w", err)
	}
	defer func() { _ = input.Close() }()
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()
	var told []posts.Telling
	if err := decoder.Decode(&told); err != nil {
		return nil, fmt.Errorf("cannot read the evaluation history: %w", err)
	}
	if told == nil || !errors.Is(decoder.Decode(new(any)), io.EOF) {
		return nil, errors.New("evaluation history must be one array of posts")
	}
	for i := range told {
		if told[i].At.IsZero() {
			return nil, fmt.Errorf("evaluation history post %d has no time (at)", i+1)
		}
	}
	return told, nil
}

func evaluateModel(ctx context.Context, config Config, model WriterModel, offer posts.Offer, told []posts.Telling) Evaluation {
	result := Evaluation{
		Provider: providerOf(model), Model: model, At: offer.Now, Expected: offer.Open(), Experiment: config.Experiment,
		Picks: []json.RawMessage{}, Skipped: []string{},
	}
	editor, narrator, err := config.writersOf(model)
	if err != nil {
		result.Failure = err.Error()
		return result
	}
	started := time.Now()
	choice := choose_clips_usecase.EditNarrated(ctx, editor, narrator, offer.Findings, offer.Count, told, offer.Now, offer.Lab)
	result.LatencyMS = time.Since(started).Milliseconds()
	result.Editor, result.Narrator = callOf(choice.Editorial), callOf(choice.Narration)
	result.USD = result.Editor.USD + result.Narrator.USD
	result.LabTold = choice.LabTold
	for i := range choice.Skipped {
		skipped := &choice.Skipped[i]
		result.Skipped = append(result.Skipped, skipped.Story.Names()+": "+skipped.Why)
	}
	for i := range choice.Chosen {
		story := &choice.Chosen[i].Story
		pick, err := StoryJSON(*story)
		if err != nil {
			result.Failure = err.Error()
			return result
		}
		result.Picks = append(result.Picks, pick)
		if story.Seasonal == 0 {
			result.ValidPicks++
		}
	}
	switch {
	case result.Editor.Error != "":
		result.Failure = "editor failed"
	case result.Narrator.Error != "":
		result.Failure = "narrator failed"
	case result.Expected && result.ValidPicks == 0:
		result.Failure = "no model pick passed the checks"
	case result.Experiment != "" && !result.LabTold:
		result.Failure = "the requested experiment was lost"
	}
	return result
}

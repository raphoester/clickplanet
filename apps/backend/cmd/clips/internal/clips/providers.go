package clips

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration/claude_writer"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration/tones"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/openai"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/claude_editor"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/editor_prompt"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/usecases/choose_clips_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

// The command wires only OpenAI. Restoring Claude requires selecting it in the composition root
// and injecting its configuration. The presence of a key never changes the selected model.
type AI struct {
	Provider  string
	OpenAI    cpopenai.Config
	Anthropic cpanthropic.Config
}

func (a AI) defaultModel() (WriterModel, error) {
	switch a.Provider {
	case "", "openai":
		return Luna, nil
	case "anthropic":
		return narration.Sonnet, nil
	default:
		return "", fmt.Errorf("unknown clips provider %q", a.Provider)
	}
}

func providerOf(model WriterModel) string {
	switch model {
	case Luna, Terra:
		return "openai"
	case narration.Haiku, narration.Sonnet, narration.Opus:
		return "anthropic"
	default:
		return ""
	}
}

// Keep Claude's original inputs when explicitly reactivated. A mixed bench always shares anonymous facts.
func playersFor(model WriterModel, writers ...WriterModel) editor_prompt.Players {
	if providerOf(model) != "anthropic" {
		return editor_prompt.NumbersOnly
	}
	for _, writer := range writers {
		if providerOf(writer) != "anthropic" {
			return editor_prompt.NumbersOnly
		}
	}
	return editor_prompt.NumbersAndNames
}

type pair struct {
	editor choose_clips_usecase.Editor
	writer narration.Writer
}

func (a AI) pairFor(model WriterModel) (pair, error) {
	switch providerOf(model) {
	case "openai":
		client, err := openai.NewClient(a.OpenAI, model)
		if err != nil {
			return pair{}, fmt.Errorf("cannot start OpenAI: %w", err)
		}
		return pair{editor: client, writer: client}, nil
	case "anthropic":
		client, err := cpanthropic.NewClient(a.Anthropic)
		if err != nil {
			return pair{}, fmt.Errorf("cannot start Anthropic: %w", err)
		}
		return pair{editor: claude_editor.New(client, claude_editor.DefaultModel), writer: claude_writer.New(client)}, nil
	default:
		return pair{}, fmt.Errorf("%w: %q", narration.ErrUnknownModel, model)
	}
}

// A missing key leaves the seasonal stories in place. A quiet run doesn't need a key.
type unkeyed struct{}

func (unkeyed) Edit(context.Context, posts.Offer) (posts.Edition, posts.Spend, error) {
	return posts.Edition{}, posts.Spend{}, cpopenai.ErrNoKey
}

func (a AI) writersOf(model narration.Model) (choose_clips_usecase.Editor, narration.Narrator, error) {
	chosen, err := a.pairFor(model)
	switch {
	case errors.Is(err, cpopenai.ErrNoKey):
		return unkeyed{}, narration.Narrator{}, nil
	case errors.Is(err, cpanthropic.ErrNoKey):
		chosen = pair{editor: claude_editor.Unkeyed{}, writer: claude_writer.Unkeyed{}}
	case err != nil:
		return nil, narration.Narrator{}, err
	}
	tone, err := tones.Named(string(narration.ReportTone))
	if err != nil {
		return nil, narration.Narrator{}, fmt.Errorf("failed to read the war report's tone: %w", err)
	}
	return chosen.editor, narration.NewNarrator(chosen.writer, playersFor(model).FactsOf, tone[0], model), nil
}

// Validate every model before sending the first request. Aliases cannot run the same model twice.
func ModelsOf(names []string) ([]WriterModel, error) {
	if len(names) == 0 {
		return []WriterModel{Luna}, nil
	}
	models := make([]WriterModel, 0, len(names))
	for _, name := range names {
		model, err := narration.ModelOf(name)
		if err != nil {
			return nil, fmt.Errorf("cannot select a model: %w", err)
		}
		if slices.Contains(models, model) {
			return nil, fmt.Errorf("repeated model %q", name)
		}
		models = append(models, model)
	}
	return models, nil
}

type benchWriters map[WriterModel]narration.Writer

func (b benchWriters) Write(ctx context.Context, model WriterModel, request narration.Request) (narration.Script, posts.Spend, error) {
	writer, ok := b[model]
	if !ok {
		return narration.Script{}, posts.Spend{}, fmt.Errorf("%w: %q", narration.ErrUnknownModel, model)
	}
	return writer.Write(ctx, model, request) //nolint:wrapcheck // the adapter identifies the failure.
}

func (a AI) benchWriters(editorModel WriterModel, models []WriterModel) (choose_clips_usecase.Editor, narration.Writer, error) {
	chosen, err := a.pairFor(editorModel)
	if err != nil {
		return nil, nil, err
	}
	writers := make(benchWriters, len(models))
	for _, model := range models {
		if providerOf(model) == providerOf(editorModel) {
			writers[model] = chosen.writer
			continue
		}
		other, err := a.pairFor(model)
		if err != nil {
			return nil, nil, err
		}
		writers[model] = other.writer
	}
	return chosen.editor, writers, nil
}

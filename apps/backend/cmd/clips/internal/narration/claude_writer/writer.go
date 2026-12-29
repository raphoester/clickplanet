// Package claude_writer asks a Claude model to write what a war report's voice says (docs/video-lab.md, "The war
// report's bench").
package claude_writer

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration/script_prompt"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

// What every tone keeps, sent first and cached; the tone's brief follows it.
//
//go:embed instructions.md
var Instructions string

// What a war report in phases adds, after the tone.
//
//go:embed phases.md
var Phases string

const (
	// Room for its thinking, which counts, and a script of 80 words.
	maxTokens = 8000
	// A writer is one call a script: one that does not answer in 2 minutes leaves its script out.
	timeout = 2 * time.Minute
	retries = 1
)

var (
	ErrRefused  = errors.New("the model refused")
	ErrNoAnswer = script_prompt.ErrNoAnswer
)

var requestOptions = []option.RequestOption{option.WithRequestTimeout(timeout), option.WithMaxRetries(retries)}

type Writer struct {
	client *anthropic.Client
}

var _ narration.Writer = (*Writer)(nil)

func New(client *anthropic.Client) *Writer {
	return &Writer{client: client}
}

// A script of the story, in its tone, by the model, and what the call cost. A model refused, cut short or not read is
// an error with the cost kept.
func (w *Writer) Write(ctx context.Context, model narration.Model, request narration.Request) (narration.Script, posts.Spend, error) {
	prompt, err := script_prompt.PromptOf(request)
	if err != nil {
		return narration.Script{}, posts.Spend{}, fmt.Errorf("cannot build the narration prompt: %w", err)
	}

	message, err := w.client.Beta.Messages.New(ctx, ParamsOf(model, request, prompt), requestOptions...)
	if err != nil {
		return narration.Script{}, posts.Spend{Model: string(model)}, fmt.Errorf("the model could not be asked: %w", cpanthropic.Redacted(err))
	}
	spend := SpendOf(model, message.Usage)

	switch message.StopReason {
	case anthropic.BetaStopReasonEndTurn:
	case anthropic.BetaStopReasonRefusal:
		return narration.Script{}, spend, fmt.Errorf("%w (%s)", ErrRefused, cmpOr(string(message.StopDetails.Category), "no category"))
	default:
		return narration.Script{}, spend, fmt.Errorf("%w: it stopped on %s", ErrNoAnswer, message.StopReason)
	}
	script, err := scriptOf(message.Content)
	return script, spend, err
}

// The request as sent: the instructions cached, the tone after them and a report in phases' rules after it, the effort
// high on every model so the models compare on their writing alone, and on Sonnet and Opus a refusal served again by
// the fallback Anthropic chooses.
func ParamsOf(model narration.Model, request narration.Request, prompt string) anthropic.BetaMessageNewParams {
	system := []anthropic.BetaTextBlockParam{
		{Text: Instructions, CacheControl: anthropic.NewBetaCacheControlEphemeralParam()},
		{Text: request.Tone.Brief},
		{Text: Phases},
	}
	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: maxTokens,
		System:    system,
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(prompt))},
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortHigh,
			Format: anthropic.BetaJSONOutputFormatParam{Schema: script_prompt.Schema},
		},
	}
	if model != narration.Haiku {
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		params.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}
	return params
}

// The answer is the one text block; thinking blocks come before it and are left. A report in phases' lines each name
// their phase, kept beside the line.
func scriptOf(content []anthropic.BetaContentBlockUnion) (narration.Script, error) {
	for i := range content {
		text, ok := content[i].AsAny().(anthropic.BetaTextBlock)
		if !ok {
			continue
		}
		return script_prompt.Parse(text.Text) //nolint:wrapcheck // the parser names the error.
	}
	return narration.Script{}, fmt.Errorf("%w: no text", ErrNoAnswer)
}

// Dollars a million tokens in and out, as Anthropic lists them (2026-11). A cache write is 1.25 times the input, a
// read 0.1 times; Haiku's prompt over 100K tokens is billed 5 times both, which a script never reaches.
var rates = map[narration.Model][2]float64{
	narration.Haiku:  {0.10, 0.50},
	narration.Sonnet: {2, 10},
	narration.Opus:   {4, 20},
}

func SpendOf(model narration.Model, usage anthropic.BetaUsage) posts.Spend {
	rate := rates[model]
	in, out := rate[0], rate[1]
	usd := (float64(usage.InputTokens)*in + float64(usage.CacheCreationInputTokens)*in*1.25 +
		float64(usage.CacheReadInputTokens)*in*0.1 + float64(usage.OutputTokens)*out) / 1_000_000
	return posts.Spend{
		Model: string(model), InputTokens: usage.InputTokens, CacheWriteTokens: usage.CacheCreationInputTokens,
		CacheReadTokens: usage.CacheReadInputTokens, OutputTokens: usage.OutputTokens, USD: usd,
	}
}

func cmpOr(value, otherwise string) string {
	if value == "" {
		return otherwise
	}
	return value
}

// Package claude_editor asks a Claude model to make a run's stories from the findings, and to headline them.
package claude_editor

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/editor_prompt"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/usecases/choose_clips_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

// What makes a story worth telling and a headline good: the prose the owner tunes, sent first and cached.
//
//go:embed instructions.md
var Instructions string

const (
	// The cheapest model, at $0.10 and $0.50 a million tokens in and out while a prompt stays at 100K or fewer.
	DefaultModel = "claude-haiku-5-5"

	// Its thinking counts: with the lab's story a run used 8,000 and more; 16,000 is about 80 s, inside the timeout.
	maxTokens = 16000
	// One call a run, in a job of 10 minutes: a model that does not answer in 2 leaves the run quiet.
	timeout = 2 * time.Minute
	retries = 1
)

type Editor struct {
	client *anthropic.Client
	model  string
}

var _ choose_clips_usecase.Editor = (*Editor)(nil)

func New(client *anthropic.Client, model string) *Editor {
	return &Editor{client: client, model: model}
}

var (
	ErrRefused  = errors.New("the model refused")
	ErrNoAnswer = editor_prompt.ErrNoAnswer
)

var requestOptions = []option.RequestOption{option.WithRequestTimeout(timeout), option.WithMaxRetries(retries)}

func (e *Editor) Edit(ctx context.Context, offer posts.Offer) (posts.Edition, posts.Spend, error) {
	prompt, err := editor_prompt.NumbersAndNames.PromptOf(offer)
	if err != nil {
		return posts.Edition{}, posts.Spend{}, fmt.Errorf("cannot build the editorial prompt: %w", err)
	}

	message, err := e.client.Messages.New(ctx, e.paramsOf(prompt, offer), requestOptions...)
	if err != nil {
		// Sent, and billed as nothing that can be known here.
		return posts.Edition{}, posts.Spend{Model: e.model}, fmt.Errorf("the model could not be asked: %w", cpanthropic.Redacted(err))
	}
	spend := spendOf(e.model, message.Usage)

	switch message.StopReason {
	case anthropic.StopReasonRefusal:
		// Haiku has no fallback of its own on the server: a refusal is the end of it.
		return posts.Edition{}, spend, fmt.Errorf("%w (%s)", ErrRefused, cmpOr(string(message.StopDetails.Category), "no category"))
	case anthropic.StopReasonEndTurn:
	default:
		return posts.Edition{}, spend, fmt.Errorf("%w: it stopped on %s", ErrNoAnswer, message.StopReason)
	}

	edition, err := editionOf(message.Content)
	return edition, spend, err
}

func (e *Editor) paramsOf(prompt string, offer posts.Offer) anthropic.MessageNewParams {
	return anthropic.MessageNewParams{
		Model:     e.model,
		MaxTokens: maxTokens,
		System:    []anthropic.TextBlockParam{{Text: Instructions, CacheControl: anthropic.NewCacheControlEphemeralParam()}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortMedium,
			Format: anthropic.JSONOutputFormatParam{Schema: editor_prompt.Schema(offer)},
		},
	}
}

// Count asks Claude for the prompt size. The command's dry run estimates it locally.
func (e *Editor) Count(ctx context.Context, offer posts.Offer) (int64, error) {
	prompt, err := editor_prompt.NumbersAndNames.PromptOf(offer)
	if err != nil {
		return 0, fmt.Errorf("cannot build the editorial prompt: %w", err)
	}
	params := e.paramsOf(prompt, offer)
	counted, err := e.client.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{
		Model:        params.Model,
		System:       anthropic.MessageCountTokensParamsSystemUnion{OfTextBlockArray: params.System},
		Messages:     params.Messages,
		OutputConfig: params.OutputConfig,
	}, requestOptions...)
	if err != nil {
		return 0, fmt.Errorf("the prompt could not be counted: %w", cpanthropic.Redacted(err))
	}
	return counted.InputTokens, nil
}

// The answer is the one text block; thinking blocks come before it and are left.
func editionOf(content []anthropic.ContentBlockUnion) (posts.Edition, error) {
	for i := range content {
		text, ok := content[i].AsAny().(anthropic.TextBlock)
		if !ok {
			continue
		}
		return editor_prompt.Parse(text.Text) //nolint:wrapcheck // the parser names the error.
	}
	return posts.Edition{}, fmt.Errorf("%w: no text", ErrNoAnswer)
}

func cmpOr(value, otherwise string) string {
	if value == "" {
		return otherwise
	}
	return value
}

// Dollars a million tokens. A prompt over longPrompt tokens, cache included, is billed longRate times both.
const (
	inputRate   = 0.10
	outputRate  = 0.50
	longPrompt  = 100_000
	longRate    = 5
	cacheWrites = 1.25
	cacheReads  = 0.1
)

func spendOf(model string, usage anthropic.Usage) posts.Spend {
	return SpendOf(model, usage.InputTokens, usage.CacheCreationInputTokens, usage.CacheReadInputTokens, usage.OutputTokens)
}

// The cost of a call to Claude Haiku 5.5, from its usage. Another model is priced as it, which only a test would ask.
func SpendOf(model string, input, cacheWrite, cacheRead, output int64) posts.Spend {
	in, out := inputRate, outputRate
	if input+cacheWrite+cacheRead > longPrompt {
		in, out = in*longRate, out*longRate
	}
	usd := (float64(input)*in + float64(cacheWrite)*in*cacheWrites + float64(cacheRead)*in*cacheReads +
		float64(output)*out) / 1_000_000
	return posts.Spend{
		Model: model, InputTokens: input, CacheWriteTokens: cacheWrite, CacheReadTokens: cacheRead, OutputTokens: output, USD: usd,
	}
}

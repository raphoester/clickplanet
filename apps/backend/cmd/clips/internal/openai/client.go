// Package openai supplies the clips editor and the war report writer over the Responses API.
package openai

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

var (
	ErrNoAnswer = cpopenai.ErrNoAnswer
	ErrRefused  = errors.New("OpenAI refused the request")
)

type Client struct {
	api    *cpopenai.Client
	editor narration.Model
}

func NewClient(config cpopenai.Config, editor narration.Model) (*Client, error) {
	if editor != narration.Luna && editor != narration.Terra {
		return nil, fmt.Errorf("%w: %q", narration.ErrUnknownModel, editor)
	}
	api, err := cpopenai.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("cannot start the OpenAI client: %w", err)
	}
	return &Client{api: api, editor: editor}, nil
}

// One attempt per prompt. Failed and refused answers still count towards the reported spend.
func (c *Client) generate(ctx context.Context, model narration.Model, instructions, prompt string, schema map[string]any, maxTokens int64) (string, posts.Spend, error) {
	result, err := c.api.Generate(ctx, cpopenai.Request{
		Model: string(model), Instructions: instructions, Content: []cpopenai.Block{{Text: prompt}},
		Effort: "medium", Schema: schema, MaxTokens: maxTokens, Timeout: 2 * time.Minute,
	})
	spend := spendOf(model, result.Usage)
	if err != nil {
		return "", spend, fmt.Errorf("the model could not be asked: %w", err)
	}
	switch result.StopReason {
	case "end_turn":
		return result.Text, spend, nil
	case "refusal", "content_filter":
		return "", spend, ErrRefused
	default:
		return "", spend, ErrNoAnswer
	}
}

// Standard rates and the default 30-minute cache lifetime.
// https://developers.openai.com/api/docs/models/gpt-6.1-terra
func spendOf(model narration.Model, u cpopenai.Usage) posts.Spend {
	usd := u.Dollars()
	if model == narration.Terra {
		in, out := 1.0, 5.0
		if u.Input+u.CacheWrite+u.CacheRead > 272_000 {
			in, out = in*2, out*1.5
		}
		usd = ((float64(u.Input)+float64(u.CacheWrite)*1.25+float64(u.CacheRead)*0.05)*in + float64(u.Output)*out) / 1_000_000
	}
	return posts.Spend{
		Model: string(model), InputTokens: u.Input, CacheWriteTokens: u.CacheWrite, CacheReadTokens: u.CacheRead,
		OutputTokens: u.Output, USD: usd,
	}
}

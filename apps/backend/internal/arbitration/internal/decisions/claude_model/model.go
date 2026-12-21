package claude_model

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

type Model struct {
	client *anthropic.Client
}

func New(client *anthropic.Client) *Model {
	return &Model{client: client}
}

type Unkeyed struct{}

func (Unkeyed) Ask(context.Context, decisions.Settings, decisions.Question) (decisions.Reply, error) {
	return decisions.Reply{}, cpanthropic.ErrNoKey
}

func (m *Model) Ask(ctx context.Context, settings decisions.Settings, asked decisions.Question) (decisions.Reply, error) {
	params, err := paramsOf(settings, asked)
	if err != nil {
		return decisions.Reply{}, err
	}
	message, err := m.client.Messages.New(ctx, params,
		option.WithRequestTimeout(settings.Timeout), option.WithMaxRetries(settings.Retries))
	if err != nil {
		var failed *anthropic.Error
		if errors.As(err, &failed) && permanent(failed.StatusCode) {
			return decisions.Reply{}, fmt.Errorf("%w: %w", decisions.ErrInvalidRequest, cpanthropic.Redacted(err))
		}
		return decisions.Reply{}, fmt.Errorf("%w: %w", decisions.ErrUnavailable, cpanthropic.Redacted(err))
	}
	reply := decisions.Reply{
		Raw: message.RawJSON(), StopReason: string(message.StopReason), Category: string(message.StopDetails.Category),
		Usage: decisions.Usage{
			Input: message.Usage.InputTokens, CacheWrite: message.Usage.CacheCreationInputTokens,
			CacheRead: message.Usage.CacheReadInputTokens, Output: message.Usage.OutputTokens,
		},
	}
	for i := range message.Content {
		if text, ok := message.Content[i].AsAny().(anthropic.TextBlock); ok {
			reply.Text, reply.Texted = text.Text, true
			break
		}
	}
	return reply, nil
}

func permanent(status int) bool {
	return status >= 400 && status < 500 &&
		status != http.StatusRequestTimeout && status != http.StatusConflict && status != http.StatusTooManyRequests
}

func paramsOf(settings decisions.Settings, asked decisions.Question) (anthropic.MessageNewParams, error) {
	var schema map[string]any
	if err := json.Unmarshal([]byte(asked.Schema), &schema); err != nil {
		return anthropic.MessageNewParams{}, fmt.Errorf("%w: %w", decisions.ErrBadSchema, err)
	}
	system := make([]anthropic.TextBlockParam, 0, len(asked.Instructions))
	for _, instruction := range asked.Instructions {
		block := anthropic.TextBlockParam{Text: instruction.Text}
		if instruction.Cached {
			block.CacheControl = anthropic.NewCacheControlEphemeralParam()
		}
		system = append(system, block)
	}
	blocks := make([]anthropic.ContentBlockParamUnion, 0, len(asked.Content.GetBlocks()))
	for _, block := range asked.Content.GetBlocks() {
		switch kind := block.GetKind().(type) {
		case *arbitrationv1.Block_Text:
			blocks = append(blocks, anthropic.NewTextBlock(kind.Text))
		case *arbitrationv1.Block_Picture:
			blocks = append(blocks, anthropic.NewImageBlockBase64(
				kind.Picture.GetMediaType(), base64.StdEncoding.EncodeToString(kind.Picture.GetData())))
		case *arbitrationv1.Block_PictureLink:
			blocks = append(blocks, anthropic.NewImageBlock(anthropic.URLImageSourceParam{URL: kind.PictureLink.GetUrl()}))
		case nil:
			return anthropic.MessageNewParams{}, fmt.Errorf("%w: a block of no kind", decisions.ErrNoContent)
		}
	}
	return anthropic.MessageNewParams{
		Model:     settings.Model,
		MaxTokens: settings.MaxTokens,
		System:    system,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(blocks...)},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffort(settings.Effort),
			Format: anthropic.JSONOutputFormatParam{Schema: schema},
		},
	}, nil
}

package openai_model

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

type Model struct {
	client *cpopenai.Client
}

func New(client *cpopenai.Client) *Model {
	return &Model{client: client}
}

type Unkeyed struct{}

func (Unkeyed) Ask(context.Context, decisions.Settings, decisions.Question) (decisions.Reply, error) {
	return decisions.Reply{}, cpopenai.ErrNoKey
}

func (m *Model) Ask(ctx context.Context, settings decisions.Settings, asked decisions.Question) (decisions.Reply, error) {
	params, err := paramsOf(settings, asked)
	if err != nil {
		return decisions.Reply{}, err
	}
	response, err := m.client.Generate(ctx, params)
	if err != nil {
		if errors.Is(err, cpopenai.ErrInvalidRequest) {
			return decisions.Reply{}, fmt.Errorf("%w: %w", decisions.ErrInvalidRequest, err)
		}
		return decisions.Reply{}, fmt.Errorf("%w: %w", decisions.ErrUnavailable, err)
	}
	return decisions.Reply{
		Raw: response.Raw, StopReason: response.StopReason, Usage: decisions.Usage(response.Usage),
		Text: response.Text, Texted: response.Text != "",
	}, nil
}

func paramsOf(settings decisions.Settings, asked decisions.Question) (cpopenai.Request, error) {
	var schema map[string]any
	if err := json.Unmarshal([]byte(asked.Schema), &schema); err != nil || schema == nil {
		return cpopenai.Request{}, decisions.ErrBadSchema
	}
	instructions := make([]string, 0, len(asked.Instructions))
	for _, instruction := range asked.Instructions {
		instructions = append(instructions, instruction.Text)
	}
	// The instructions form one prefix. Never extend a cache boundary into unmarked text.
	cache := len(asked.Instructions) > 0 && asked.Instructions[len(asked.Instructions)-1].Cached
	blocks := make([]cpopenai.Block, 0, len(asked.Content.GetBlocks()))
	for _, block := range asked.Content.GetBlocks() {
		switch kind := block.GetKind().(type) {
		case *arbitrationv1.Block_Text:
			blocks = append(blocks, cpopenai.Block{Text: kind.Text})
		case *arbitrationv1.Block_Picture:
			if kind.Picture.GetMediaType() == "" || len(kind.Picture.GetData()) == 0 {
				return cpopenai.Request{}, fmt.Errorf("%w: a picture without type or data", decisions.ErrNoContent)
			}
			data := base64.StdEncoding.EncodeToString(kind.Picture.GetData())
			blocks = append(blocks, cpopenai.Block{ImageURL: "data:" + kind.Picture.GetMediaType() + ";base64," + data})
		case *arbitrationv1.Block_PictureLink:
			if kind.PictureLink.GetUrl() == "" {
				return cpopenai.Request{}, fmt.Errorf("%w: a picture without a URL", decisions.ErrNoContent)
			}
			blocks = append(blocks, cpopenai.Block{ImageURL: kind.PictureLink.GetUrl()})
		case nil:
			return cpopenai.Request{}, fmt.Errorf("%w: a block of no kind", decisions.ErrNoContent)
		}
	}
	return cpopenai.Request{
		Model: settings.Model, Effort: settings.Effort, MaxTokens: settings.MaxTokens,
		Timeout: settings.Timeout, Retries: settings.Retries, Schema: schema,
		Instructions: strings.Join(instructions, "\n\n"), CacheInstructions: cache, Content: blocks,
	}, nil
}

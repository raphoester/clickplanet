package openai

import (
	"context"
	"fmt"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration/script_prompt"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/editor_prompt"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/usecases/choose_clips_usecase"
)

var (
	_ choose_clips_usecase.Editor = (*Client)(nil)
	_ narration.Writer            = (*Client)(nil)
)

func (c *Client) Edit(ctx context.Context, offer posts.Offer) (posts.Edition, posts.Spend, error) {
	prompt, err := editor_prompt.NumbersOnly.PromptOf(offer)
	if err != nil {
		return posts.Edition{}, posts.Spend{}, fmt.Errorf("cannot build the editorial prompt: %w", err)
	}
	answer, spend, err := c.generate(ctx, c.editor, editor_prompt.Instructions, prompt, editor_prompt.ResponsesSchema(offer), 16000)
	if err != nil {
		return posts.Edition{}, spend, err
	}
	edition, err := editor_prompt.Parse(answer)
	if err != nil {
		return posts.Edition{}, spend, ErrNoAnswer
	}
	return edition, spend, nil
}

func (c *Client) Write(ctx context.Context, model narration.Model, request narration.Request) (narration.Script, posts.Spend, error) {
	if model != narration.Luna && model != narration.Terra {
		return narration.Script{}, posts.Spend{}, fmt.Errorf("%w: %q is not an OpenAI writer", narration.ErrUnknownModel, model)
	}
	prompt, err := script_prompt.PromptOf(request)
	if err != nil {
		return narration.Script{}, posts.Spend{}, fmt.Errorf("cannot build the narration prompt: %w", err)
	}
	instructions := strings.Join([]string{script_prompt.Instructions, request.Tone.Brief, script_prompt.Phases}, "\n\n")
	answer, spend, err := c.generate(ctx, model, instructions, prompt, script_prompt.Schema, 8000)
	if err != nil {
		return narration.Script{}, spend, err
	}
	script, err := script_prompt.Parse(answer)
	if err != nil {
		return narration.Script{}, spend, ErrNoAnswer
	}
	return script, spend, nil
}

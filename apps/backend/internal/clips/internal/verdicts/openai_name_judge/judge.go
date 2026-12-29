// Package openai_name_judge asks OpenAI which player names the game's posts may show.
package openai_name_judge

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/verdicts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

// What the platforms forbid in a name, sent first.
//
//go:embed instructions.md
var Instructions string

const (
	DefaultModel = cpopenai.DefaultModel

	// The names of one call: a run's first cast names every player of 72 hours.
	batch = 100
	// Room for its thinking and a line a name.
	maxTokens = 16000
	// The job waits on the cast over ssh.
	timeout = 2 * time.Minute
	retries = 1
)

var (
	ErrRefused  = errors.New("the model refused to judge the names")
	ErrNoAnswer = errors.New("the model gave no answer the judge can read")
)

type Judge struct {
	client *cpopenai.Client
	model  string
}

func New(client *cpopenai.Client, model string) *Judge {
	return &Judge{client: client, model: model}
}

// With no key: nothing is sent, and no name is shown.
type Unkeyed struct{}

func (Unkeyed) Judge(context.Context, []string) ([]verdicts.Judgement, error) {
	return nil, fmt.Errorf("%w: %w", verdicts.ErrNoJudge, cpopenai.ErrNoKey)
}

func (j *Judge) Judge(ctx context.Context, names []string) ([]verdicts.Judgement, error) {
	var judged []verdicts.Judgement
	for start := 0; start < len(names); start += batch {
		some, err := j.judgeBatch(ctx, names[start:min(start+batch, len(names))])
		if err != nil {
			return nil, err
		}
		judged = append(judged, some...)
	}
	return judged, nil
}

func (j *Judge) judgeBatch(ctx context.Context, names []string) ([]verdicts.Judgement, error) {
	prompt, err := promptOf(names)
	if err != nil {
		return nil, err
	}
	message, err := j.client.Generate(ctx, cpopenai.Request{
		Model: j.model, Instructions: Instructions, Effort: "medium",
		Content: []cpopenai.Block{{Text: prompt}}, Schema: answerSchema,
		MaxTokens: maxTokens, Timeout: timeout, Retries: retries,
	})
	if err != nil {
		return nil, fmt.Errorf("the model could not be asked: %w", err)
	}

	switch message.StopReason {
	case "refusal", "content_filter":
		return nil, ErrRefused
	case "end_turn":
		return judgementsOf(names, message.Text)
	default:
		return nil, fmt.Errorf("%w: it stopped on %s", ErrNoAnswer, message.StopReason)
	}
}

type numbered struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
}

// The names as JSON, each with its number from 1: a name may hold any character.
func promptOf(names []string) (string, error) {
	listed := make([]numbered, 0, len(names))
	for i, name := range names {
		listed = append(listed, numbered{Number: i + 1, Name: name})
	}
	encoded, err := json.Marshal(listed)
	if err != nil {
		return "", fmt.Errorf("failed to write the names: %w", err)
	}
	return "The names to judge:\n" + string(encoded), nil
}

// What the model answers, as the schema of its structured output holds it to.
type answer struct {
	Names []struct {
		Number int    `json:"number"`
		Shown  bool   `json:"shown"`
		Reason string `json:"reason"`
	} `json:"names"`
}

var answerSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []string{"names"},
	"properties": map[string]any{
		"names": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"number", "shown", "reason"},
				"properties": map[string]any{
					"number": map[string]any{"type": "integer"},
					"shown":  map[string]any{"type": "boolean"},
					"reason": map[string]any{"type": "string"},
				},
			},
		},
	},
}

// An unknown number counts for nothing, a repeated number counts once, and a name left out stays hidden.
func judgementsOf(names []string, text string) ([]verdicts.Judgement, error) {
	var answered answer
	if err := json.Unmarshal([]byte(text), &answered); err != nil || answered.Names == nil {
		return nil, ErrNoAnswer
	}
	seen := cpcolls.NewSet[int]()
	var judged []verdicts.Judgement
	for _, line := range answered.Names {
		if line.Number < 1 || line.Number > len(names) || seen.Contains(line.Number) {
			continue
		}
		seen.Add(line.Number)
		judged = append(judged, verdicts.Judgement{Name: names[line.Number-1], Shown: line.Shown, Reason: line.Reason})
	}
	return judged, nil
}

// Package script_prompt builds and reads the war report shared by the writers.
package script_prompt

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/narration"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
)

// What every tone keeps, sent first and cached; the tone's brief follows it.
//
//go:embed instructions.md
var Instructions string

// What a war report in phases adds, after the tone.
//
//go:embed phases.md
var Phases string

var ErrNoAnswer = errors.New("the model gave no answer that can be read")

type prompt struct {
	Story    story           `json:"story"`
	Facts    json.RawMessage `json:"facts"`
	Day      int             `json:"day"`
	Episodes []string        `json:"episodes"`
}

type story struct {
	Kind      string   `json:"kind,omitempty"`
	Attacker  string   `json:"attacker,omitempty"`
	Rival     string   `json:"rival,omitempty"`
	TakenFrom []string `json:"takenFrom,omitempty"`
	Countries []string `json:"countries,omitempty"`
	Continent string   `json:"continent,omitempty"`
	Since     string   `json:"since,omitempty"`
	Headline  string   `json:"headline"`
	Line      string   `json:"line,omitempty"`
}

// What the model is sent, after its instructions and its tone.
func PromptOf(request narration.Request) (string, error) {
	if !json.Valid([]byte(request.Facts)) {
		return "", fmt.Errorf("%w: the story's facts are not JSON", ErrNoAnswer)
	}
	if len(request.Phases) == 0 {
		return "", narration.ErrNoPhases
	}
	told := request.Story
	written := prompt{
		Story: story{
			Kind: string(told.Kind), Attacker: told.Attacker, Rival: told.Rival, TakenFrom: told.TakenFrom,
			Countries: told.Countries, Continent: told.Continent, Headline: told.Headline, Line: told.Line,
		},
		Facts: json.RawMessage(request.Facts), Day: request.Day, Episodes: request.Episodes,
	}
	if !told.Since.IsZero() {
		written.Story.Since = told.Since.UTC().Format(time.RFC3339)
	}
	if written.Episodes == nil {
		written.Episodes = []string{}
	}
	text, err := json.Marshal(written)
	if err != nil {
		return "", fmt.Errorf("failed to write the prompt: %w", err)
	}
	phases, err := json.Marshal(phasesOf(request.Phases))
	if err != nil {
		return "", fmt.Errorf("failed to write the phases: %w", err)
	}
	return "The story to tell, as JSON:\n\n" + string(text) + "\n\nThe phases, in time, as JSON:\n\n" + string(phases), nil
}

type phase struct {
	Phase      int            `json:"phase"`
	From       string         `json:"from"`
	To         string         `json:"to"`
	Leader     string         `json:"leader"`
	Took       int            `json:"took"`
	TookFrom   map[string]int `json:"tookFrom"`
	Countries  map[string]int `json:"countries"`
	Lost       int            `json:"lost"`
	OthersTook map[string]int `json:"othersTook"`
}

func phasesOf(phases []posts.FrontPhase) []phase {
	written := make([]phase, 0, len(phases))
	for i, told := range phases {
		written = append(written, phase{
			Phase: i + 1, From: told.Since.UTC().Format("15:04 UTC"), To: told.Until.UTC().Format("15:04 UTC"), Leader: told.Leader,
			Took: told.Took, TookFrom: told.TookFrom, Countries: told.Countries, Lost: told.Lost, OthersTook: told.OthersTook,
		})
	}
	return written
}

type answer struct {
	Why   string `json:"why"`
	Title string `json:"title"`
	Lines []struct {
		Phase int    `json:"phase"`
		Text  string `json:"text"`
	} `json:"lines"`
}

var Schema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []string{"why", "title", "lines"},
	"properties": map[string]any{
		"why":   map[string]any{"type": "string"},
		"title": map[string]any{"type": "string"},
		"lines": map[string]any{"type": "array", "items": map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"phase", "text"},
			"properties": map[string]any{
				"phase": map[string]any{"type": "integer"},
				"text":  map[string]any{"type": "string"},
			},
		}},
	},
}

func Parse(text string) (narration.Script, error) {
	var answered answer
	if err := json.Unmarshal([]byte(text), &answered); err != nil {
		return narration.Script{}, fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	script := narration.Script{Script: posts.Script{Title: strings.TrimSpace(answered.Title)}, Why: strings.TrimSpace(answered.Why)}
	for _, line := range answered.Lines {
		if said := strings.Join(strings.Fields(line.Text), " "); said != "" {
			script.Lines = append(script.Lines, said)
			script.Phases = append(script.Phases, line.Phase)
		}
	}
	if len(script.Lines) == 0 {
		return narration.Script{}, fmt.Errorf("%w: no line", ErrNoAnswer)
	}
	return script, nil
}

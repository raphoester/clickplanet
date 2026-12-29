package editor_prompt

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
)

// What makes a story worth telling and a headline good: the prose the owner tunes, sent first and cached.
//
//go:embed instructions.md
var Instructions string

var ErrNoAnswer = errors.New("the model gave no answer the run can read")

// What the model answers, as the schema of its structured output holds it to.
type answer struct {
	Why     string          `json:"why"`
	Stories []answeredStory `json:"stories"`
	// Written to the lab's brief: one at most, and none when the run asks for none.
	Lab []answeredStory `json:"lab"`
}

type answeredStory struct {
	Front     int      `json:"front"`
	Tour      int      `json:"tour"`
	Place     int      `json:"place"`
	Saga      int      `json:"saga"`
	Since     string   `json:"since"`
	Kind      string   `json:"kind"`
	Attacker  string   `json:"attacker"`
	Rival     string   `json:"rival"`
	TakenFrom []string `json:"takenFrom"`
	Countries []string `json:"countries"`
	Continent string   `json:"continent"`
	Team      string   `json:"team"`
	Headline  string   `json:"headline"`
	Teasers   []string `json:"teasers"`
	Line      string   `json:"line"`
	Call      string   `json:"call"`
	CallFlags []string `json:"callFlags"`
	Anthem    string   `json:"anthem"`
	Look      string   `json:"look"`
	Fighters  []int    `json:"fighters"`
	// A lab story's alone.
	Hook     string         `json:"hook"`
	Language string         `json:"language"`
	List     string         `json:"list"`
	Ranks    []answeredRank `json:"ranks"`
}

type answeredRank struct {
	Code string `json:"code"`
	Line string `json:"line"`
}

var storyFields = []string{
	"front", "tour", "place", "saga", "since", "kind", "attacker", "rival", "takenFrom", "countries", "continent", "team", "headline", "teasers",
	"line", "call", "callFlags", "anthem", "look", "fighters",
}

// A lab story is a story with its hook and its language.
func storySchema(lab *posts.Experiment, constrained bool) map[string]any {
	required, properties := slices.Clone(storyFields), maps.Clone(storyProperties)
	if lab != nil {
		required = append(required, "hook", "language")
		properties["hook"] = map[string]any{"type": "string"}
		properties["language"] = map[string]any{"type": "string"}
	}
	if constrained {
		properties["callFlags"] = map[string]any{"type": "array", "items": map[string]any{"$ref": "#/$defs/flag"}}
		properties["anthem"] = map[string]any{"$ref": "#/$defs/anthem"}
		properties["headline"] = words(1, 60)
		properties["call"] = words(1, 30)
		properties["line"] = words(0, 60)
		properties["teasers"] = map[string]any{"type": "array", "minItems": 1, "maxItems": 3, "items": words(1, 86)}
		if lab != nil {
			properties["hook"] = words(0, 60)
			if lab.Narrated {
				// The voice supplies the opening and the entire commentary.
				for _, field := range []string{"hook", "line"} {
					properties[field] = map[string]any{"type": "string", "enum": []string{""}}
				}
			}
		}
	}
	return map[string]any{"type": "object", "additionalProperties": false, "required": required, "properties": properties}
}

func words(shortest, longest int) map[string]any {
	return map[string]any{"type": "string", "minLength": shortest, "maxLength": longest}
}

var carouselSchema = map[string]any{
	"type": "object", "additionalProperties": false, "required": []string{"list", "hook", "ranks"},
	"properties": map[string]any{
		"list": map[string]any{"type": "string", "enum": listNames()},
		"hook": map[string]any{"type": "string"},
		"ranks": map[string]any{"type": "array", "items": map[string]any{
			"type": "object", "additionalProperties": false, "required": []string{"code", "line"},
			"properties": map[string]any{"code": map[string]any{"type": "string"}, "line": map[string]any{"type": "string"}},
		}},
	},
}

func listNames() []string {
	names := make([]string, 0, len(posts.ListNames))
	for _, name := range posts.ListNames {
		names = append(names, string(name))
	}
	return names
}

func Schema(offer posts.Offer) map[string]any {
	return schema(offer, false)
}

// Responses can enforce the renderer's character budgets while generating each field.
// Claude keeps its original schema. The same domain checks apply to both replies.
func ResponsesSchema(offer posts.Offer) map[string]any {
	// A country name is valid prose but cannot be drawn as a flag. Share each
	// vocabulary between the control and the lab to stay within the schema budget.
	flags := slices.AppendSeq(slices.Collect(maps.Keys(offer.Findings.Names)), maps.Values(offer.Findings.Continents))
	anthems := append([]string{""}, offer.Findings.Anthems...)
	slices.Sort(flags)
	slices.Sort(anthems)
	flags = slices.DeleteFunc(slices.Compact(flags), func(code string) bool { return code == "" })
	anthems = slices.Compact(anthems)
	body := schema(offer, true)
	body["$defs"] = map[string]any{"flag": codes(flags), "anthem": codes(anthems)}
	return body
}

// Responses permits 1,000 enum values in total. Leave room for both sets and the fixed enums.
// Findings.Check remains authoritative even when a large catalog has to use strings.
func codes(values []string) map[string]any {
	field := map[string]any{"type": "string"}
	if len(values) > 0 && len(values) <= 480 {
		field["enum"] = values
	}
	return field
}

func schema(offer posts.Offer, constrained bool) map[string]any {
	lab := storySchema(&offer.Lab.Experiment, constrained)
	if offer.Lab.On() && offer.Lab.Experiment.Format == posts.Carousel {
		lab = carouselSchema
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"why", "stories", "lab"},
		"properties": map[string]any{
			"why":     map[string]any{"type": "string"},
			"stories": map[string]any{"type": "array", "items": storySchema(nil, constrained)},
			"lab":     map[string]any{"type": "array", "items": lab},
		},
	}
}

var storyProperties = map[string]any{
	"front":     map[string]any{"type": "integer"},
	"tour":      map[string]any{"type": "integer"},
	"place":     map[string]any{"type": "integer"},
	"saga":      map[string]any{"type": "integer"},
	"since":     map[string]any{"type": "string"},
	"kind":      map[string]any{"type": "string", "enum": []string{"attack", "invasion", "comeback", "kickout", "rout", "battle", ""}},
	"attacker":  map[string]any{"type": "string"},
	"rival":     map[string]any{"type": "string"},
	"takenFrom": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	"countries": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	"continent": map[string]any{"type": "string"},
	"team":      map[string]any{"type": "string"},
	"headline":  map[string]any{"type": "string"},
	"teasers":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	"line":      map[string]any{"type": "string"},
	"call":      map[string]any{"type": "string"},
	"callFlags": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	"anthem":    map[string]any{"type": "string"},
	"look":      map[string]any{"type": "string", "enum": []string{"flags", "dive", ""}},
	"fighters":  map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
}

func Parse(text string) (posts.Edition, error) {
	var answered answer
	if err := json.Unmarshal([]byte(text), &answered); err != nil {
		return posts.Edition{}, fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	if answered.Stories == nil {
		return posts.Edition{}, fmt.Errorf("%w: no stories array", ErrNoAnswer)
	}
	edition := posts.Edition{Why: strings.TrimSpace(answered.Why)}
	for _, story := range answered.Stories {
		edition.Stories = append(edition.Stories, story.story())
	}
	for _, story := range answered.Lab {
		edition.Lab = append(edition.Lab, story.story())
	}
	return edition, nil
}

func (s answeredStory) story() posts.Story {
	// None is nil, as the model's [] was before the lab.
	var fighters []posts.FighterNumber
	if len(s.Fighters) > 0 {
		fighters = make([]posts.FighterNumber, 0, len(s.Fighters))
	}
	for _, number := range s.Fighters {
		fighters = append(fighters, posts.FighterNumber(number))
	}
	var ranks []posts.Rank
	if len(s.Ranks) > 0 {
		ranks = make([]posts.Rank, 0, len(s.Ranks))
	}
	for _, rank := range s.Ranks {
		ranks = append(ranks, posts.Rank{Code: rank.Code, Line: rank.Line})
	}
	// A time that is none is no time of a saga: the check refuses it.
	since, _ := time.Parse(time.RFC3339, s.Since)
	return posts.Story{
		Front: s.Front, Tour: s.Tour, Place: s.Place, Saga: s.Saga, Since: since, Kind: posts.Kind(s.Kind),
		Attacker: s.Attacker, Rival: s.Rival, TakenFrom: s.TakenFrom, Countries: s.Countries,
		Continent: s.Continent, Team: s.Team, Headline: s.Headline, Teasers: s.Teasers,
		Line: s.Line, Call: s.Call, CallFlags: s.CallFlags, Anthem: s.Anthem, Look: posts.Look(s.Look),
		Fighters: fighters, Hook: s.Hook, Language: s.Language, List: posts.ListName(s.List), Ranks: ranks,
	}
}

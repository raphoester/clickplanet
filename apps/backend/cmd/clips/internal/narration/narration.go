// Package narration is what a narrated clip's voice says (docs/video-lab.md, "The war report's bench"): a script
// written to a tone by a model, from one story of a run, and how it is measured before anyone listens to it.
package narration

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
)

// The name of a tone, as its brief's file is named: "correspondent".
type ToneName string

// How a script sounds: a brief the writer gets beside its instructions.
type Tone struct {
	Name  ToneName
	Brief string
}

// A model that writes scripts.
type Model string

const (
	Haiku  Model = "claude-haiku-5-5"
	Sonnet Model = "claude-sonnet-5-5"
	Opus   Model = "claude-opus-5-5"
	Luna   Model = "gpt-6-luna"
	Terra  Model = "gpt-6.1-terra"
)

// The tone chosen after round 2 of the bench.
const ReportTone ToneName = "storyteller"

var ErrUnknownModel = errors.New("no such writer")

// Only models with known costs can be selected on the command line.
func ModelOf(name string) (Model, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "luna", string(Luna):
		return Luna, nil
	case "terra", string(Terra):
		return Terra, nil
	default:
		return "", fmt.Errorf("%w: %q is not luna or terra", ErrUnknownModel, name)
	}
}

// What a writer is asked: one story the editor chose, what it was told of it, the tone, the season's day (0 when
// unknown), and the scripts of the episodes before it, oldest first, so the series goes on from where it was.
type Request struct {
	Story    posts.Story
	Facts    string
	Tone     Tone
	Day      int
	Episodes []string
	// The front's phases, in time, each told in a line or two.
	Phases []posts.FrontPhase
}

// What the voice says, a sentence a line in the order said, and the post's title, as the writer wrote them.
type Script struct {
	posts.Script
	// The writer's own note on its angle, never said.
	Why string
}

// Adam's pace at 1.15 times Kokoro's, his short breaths in: about 200 words a minute, measured 2026-11-23.
const wordsASecond = 3.3

func (s Script) Said() string {
	return strings.Join(s.Lines, " ")
}

func (s Script) Words() int {
	return len(strings.Fields(s.Said()))
}

// How long the voice takes to say it, at a narrator's pace.
func (s Script) Seconds() float64 {
	return float64(s.Words()) / wordsASecond
}

// The turns that give a machine away, as they are found in it, and the signs a voice reads badly. The bench shows
// them and refuses nothing: whether a script sounds like a person is the owner's ear to say.
func (s Script) Tells() []string {
	said := strings.ToLower(s.Said())
	var found []string
	for _, tell := range machineTurns {
		if strings.Contains(said, tell) {
			found = append(found, tell)
		}
	}
	if strings.ContainsAny(said, "—–") {
		found = append(found, "a dash")
	}
	if strings.ContainsFunc(said, unicode.IsDigit) {
		found = append(found, "a digit")
	}
	if strings.Count(said, "!") > 1 {
		found = append(found, "exclamation marks")
	}
	if strings.Contains(said, "*") {
		found = append(found, "a star")
	}
	return found
}

// Lower case, as they are said. The writer's instructions name them too.
var machineTurns = slices.Sorted(slices.Values([]string{
	"turn of events", "little did", "buckle up", "let that sink in", "it's not just", "it is not just",
	"here's the thing", "only time will tell", "the stage is set", "in a world where", "epic", "showdown",
	"unfold", "testament", "tapestry", "delve", "embark", "against all odds", "game-changer", "game changer",
	"make no mistake", "the question remains", "one thing is clear", "stay tuned", "folks", "honestly",
	"history repeats itself",
}))

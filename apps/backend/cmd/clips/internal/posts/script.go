package posts

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// What a war report's voice says (docs/video-lab.md), a sentence a line in the order said, and the post's title, which
// the caption opens with in place of a teaser.
type Script struct {
	Title string
	Lines []string
	// A war report in phases': the phase of its front each line tells, from 1, one a line; none for one told whole.
	Phases []int
}

// A line of a war report in phases, and the phase of its front it tells, from 1.
type PhasedLine struct {
	Phase int
	Text  string
}

// The voice says about 3.3 words a second from 0.4 s in, and the clip ends 2.9 s after its last word, 30 s at most.
const scriptWords = 80

var ErrInvalidScript = errors.New("the script cannot be voiced")

// The title in capitals and short enough for YouTube's with the brand, each line on one line, and no more words than
// a clip of 30 s says.
func ScriptOf(title string, lines []string) (Script, error) {
	script := Script{Title: headlineOf(oneLine(title))}
	if script.Title == "" || utf8.RuneCountInString(script.Title) > teaserRunes {
		return Script{}, fmt.Errorf("%w: the title %q is empty or over %d letters", ErrInvalidScript, script.Title, teaserRunes)
	}
	for _, line := range lines {
		if said := oneLine(line); said != "" {
			script.Lines = append(script.Lines, said)
		}
	}
	if len(script.Lines) == 0 {
		return Script{}, fmt.Errorf("%w: it says nothing", ErrInvalidScript)
	}
	if words := len(strings.Fields(strings.Join(script.Lines, " "))); words > scriptWords {
		return Script{}, fmt.Errorf("%w: %d words are past the %d a clip of 30 s says", ErrInvalidScript, words, scriptWords)
	}
	return script, nil
}

// A script told phase by phase: every phase of the front told, in order, each line naming the one it tells.
// phases: how many the front has.
func PhasedScriptOf(title string, lines []PhasedLine, phases int) (Script, error) {
	said := make([]PhasedLine, 0, len(lines))
	for _, line := range lines {
		if oneLine(line.Text) != "" {
			said = append(said, line)
		}
	}
	texts := make([]string, 0, len(said))
	told := make([]int, 0, len(said))
	for i, line := range said {
		if line.Phase < 1 || line.Phase > phases {
			return Script{}, fmt.Errorf("%w: line %d tells phase %d, of %d", ErrInvalidScript, i+1, line.Phase, phases)
		}
		if i > 0 && line.Phase != told[i-1] && line.Phase != told[i-1]+1 {
			return Script{}, fmt.Errorf("%w: line %d tells phase %d after phase %d: every phase is told, in order", ErrInvalidScript, i+1, line.Phase, told[i-1])
		}
		texts = append(texts, line.Text)
		told = append(told, line.Phase)
	}
	if len(told) == 0 || told[0] != 1 || told[len(told)-1] != phases {
		return Script{}, fmt.Errorf("%w: the %d phases are not all told", ErrInvalidScript, phases)
	}
	script, err := ScriptOf(title, texts)
	if err != nil {
		return Script{}, err
	}
	script.Phases = told
	return script, nil
}

func (s Script) Voiced() bool {
	return len(s.Lines) > 0
}

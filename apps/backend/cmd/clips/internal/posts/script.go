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
	// The phase of its front each line tells, from 1, one a line.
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

// Every phase of the front must be told in order, within the words a clip of 30 s says.
func PhasedScriptOf(title string, lines []PhasedLine, phases int) (Script, error) {
	script := Script{Title: headlineOf(oneLine(title))}
	if script.Title == "" || utf8.RuneCountInString(script.Title) > teaserRunes {
		return Script{}, fmt.Errorf("%w: the title %q is empty or over %d letters", ErrInvalidScript, script.Title, teaserRunes)
	}
	last := 0
	for i, line := range lines {
		text := oneLine(line.Text)
		if text == "" {
			continue
		}
		if line.Phase < 1 || line.Phase > phases || line.Phase < last || line.Phase > last+1 {
			return Script{}, fmt.Errorf("%w: line %d tells phase %d after %d of %d", ErrInvalidScript, i+1, line.Phase, last, phases)
		}
		script.Lines = append(script.Lines, text)
		script.Phases = append(script.Phases, line.Phase)
		last = line.Phase
	}
	if last == 0 || last != phases {
		return Script{}, fmt.Errorf("%w: the %d phases are not all told", ErrInvalidScript, phases)
	}
	if words := len(strings.Fields(strings.Join(script.Lines, " "))); words > scriptWords {
		return Script{}, fmt.Errorf("%w: %d words are past the %d a clip of 30 s says", ErrInvalidScript, words, scriptWords)
	}
	return script, nil
}

func (s Script) Voiced() bool {
	return len(s.Lines) > 0
}

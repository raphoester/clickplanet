package message

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/raphoester/countryclicker-backend/generated/phrases"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpphrases"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpscripts"
)

const defaultMaxTextLength = 280

var ErrBanned = errors.New("a banned phrase")

// Banned is ClickPlanet's list (messages.DefaultBannedPhrases), copied by 'make phrases'. A message is sentences: a
// phrase of letters matches from the start of a word, so "nigger" refuses "n1gg3r" and lets "Niger" and "snigger"
// pass, and one of many words or a number ends where a word does.
func Banned() cpphrases.List {
	return cpphrases.New(cpphrases.InWords, phrases.Banned()...)
}

// Limits are ClickPlanet's, copied: the length in runes, the control characters stripped, no historic script, and
// the banned phrases refused as ErrInvalidMessage, as any other bad text: the sender is never told which.
type Limits struct {
	maxText int
	banned  cpphrases.List
}

func NewLimits(maxText int, banned cpphrases.List) Limits {
	if maxText <= 0 {
		maxText = defaultMaxTextLength
	}
	return Limits{maxText: maxText, banned: banned}
}

func (l Limits) Text(value string) (string, error) {
	text, err := clean(value, l.maxText)
	if err != nil {
		return "", fmt.Errorf("%w: text: %w", ErrInvalidMessage, err)
	}
	if said, ok := l.banned.Said(text); ok {
		return "", fmt.Errorf("%w: %w: %q", ErrInvalidMessage, ErrBanned, said)
	}
	return text, nil
}

func clean(value string, maxLength int) (string, error) {
	if !utf8.ValidString(value) {
		return "", errors.New("not valid UTF-8")
	}

	var b strings.Builder
	for _, r := range value {
		if r == '\t' {
			r = ' '
		}
		if unicode.IsControl(r) {
			continue
		}
		if cpscripts.Historic(r) {
			return "", fmt.Errorf("%q is of a historic script", r)
		}
		b.WriteRune(r)
	}

	cleaned := strings.TrimSpace(b.String())
	if cleaned == "" {
		return "", errors.New("empty")
	}

	if utf8.RuneCountInString(cleaned) > maxLength {
		return "", fmt.Errorf("longer than %d characters", maxLength)
	}

	return cleaned, nil
}

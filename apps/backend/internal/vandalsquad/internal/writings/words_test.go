package writings

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
)

func sure(letter rune) letters.Reading {
	var reading letters.Reading
	for i, l := range letters.Alphabet {
		if l == letter {
			reading[i] = 1
		}
	}
	return reading
}

func glyphsOf(text string) []ways {
	glyphs := make([]ways, 0, len(text))
	for _, letter := range text {
		glyphs = append(glyphs, ways{{sure(letter)}})
	}
	return glyphs
}

func TestAWordReadsWithTheLettersWrittenForItsOwn(t *testing.T) {
	nigger := wordsOf([]string{"nigger"})[0]
	for _, text := range []string{"NIGGER", "N1GGER", "NL66E", "NIGG3R", "XXNIGGERXX", "NIIGGER", "NIGGGER", "NIGGERRRR"} {
		want := 1.0
		if text == "NL66E" {
			want = 0
		}
		assert.InDelta(t, want, nigger.confidence(glyphsOf(text)), 1e-6, text)
	}
}

func TestAWordWithALetterMissingOrInTheWrongOrderIsNotRead(t *testing.T) {
	nigger := wordsOf([]string{"nigger"})[0]
	for _, text := range []string{"NIGER", "NIGGE", "IGGER", "NIGGRE", "NIGGEXR"} {
		assert.Less(t, nigger.confidence(glyphsOf(text)), MinConfidence, text)
	}
}

func TestAWordsSpacesAreNotPainted(t *testing.T) {
	assert.InDelta(t, 1, wordsOf([]string{"sieg heil"})[0].confidence(glyphsOf("SIEGHEIL")), 1e-6)
}

func TestAWideGlyphReadsTheWayItsWordNeeds(t *testing.T) {
	nigger := wordsOf([]string{"nigger"})[0]
	glyphs := append(glyphsOf("NIGG"), ways{{sure('M')}, {sure('E'), sure('R')}})
	assert.InDelta(t, 1, nigger.confidence(glyphs), 1e-6, "ER painted touching, read whole as an M")
}

func TestABlobBreaksAWord(t *testing.T) {
	nigger := wordsOf([]string{"nigger"})[0]
	glyphs := append(append(glyphsOf("NIG"), ways{{letters.Reading{}}}), glyphsOf("GER")...)
	assert.Less(t, nigger.confidence(glyphs), MinConfidence)
}

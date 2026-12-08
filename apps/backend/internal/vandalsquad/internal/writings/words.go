package writings

import (
	"math"
	"strings"
	"unicode"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
)

// The words no writing on the map may say: player's banned names (docs/moderation.md), a name alone too, since a
// writing, like a name, has no conversation around it; and "nigga", which the chat keeps but a clip may not show.
var DefaultWords = []string{"hitler", "sieg heil", "seig heil", "white power", "gas the jews", "1488", "nigger", "nigga"}

// The letters a player may write for another, on purpose or for want of a better hexagon.
var alike = map[rune]string{
	'I': "I1L", 'L': "L1I", 'O': "O0", 'E': "E3", 'A': "A4", 'S': "S5", 'G': "G6", 'T': "T7", 'B': "B8", 'Z': "Z2",
	'1': "1IL", '0': "0O", '3': "3E", '4': "4A", '5': "5S", '6': "6G", '7': "7T", '8': "8B", '2': "2Z",
}

// A letter may be written twice ("niggger") this many times in a word.
const extraGlyphs = 2

type word struct {
	listed  string
	letters []rune
}

func wordsOf(listed []string) []word {
	words := make([]word, 0, len(listed))
	for _, w := range listed {
		var runes []rune
		for _, r := range strings.ToUpper(w) {
			if !unicode.IsSpace(r) {
				runes = append(runes, r)
			}
		}
		if len(runes) > 0 {
			words = append(words, word{listed: w, letters: runes})
		}
	}
	return words
}

func oddsOf(reading letters.Reading, letter rune) float64 {
	forms, ok := alike[letter]
	if !ok {
		return reading.Of(letter)
	}
	odds := 0.0
	for _, form := range forms {
		odds += reading.Of(form)
	}
	return odds
}

// How sure the reading is that the glyphs, in reading order, write the word somewhere: the geometric mean of each
// letter's odds, over the run of glyphs and the way of reading each that write it most surely. Every letter is read
// once or twice ("niggger"), none is missing.
func (w word) confidence(glyphs []ways) float64 {
	m := len(w.letters)
	most := m + extraGlyphs
	best := math.Inf(-1)
	for start := range glyphs {
		var sums table
		for g := start; g < len(glyphs); g++ {
			next := emptyTable(m, most)
			for _, way := range glyphs[g] {
				next.keep(w.read(sums, g == start, way, most))
			}
			sums = next
			for count := m; count <= most; count++ {
				if sum := sums[m-1][count]; !math.IsInf(sum, -1) {
					best = max(best, sum/float64(count))
				}
			}
			if sums.empty() {
				break
			}
		}
	}
	return math.Exp(best)
}

// The best sum of the logs of the letters' odds, by the letter the last reading was and the readings read.
type table [][]float64

func emptyTable(m, most int) table {
	t := make(table, m)
	for j := range t {
		t[j] = make([]float64, most+1)
		for c := range t[j] {
			t[j][c] = math.Inf(-1)
		}
	}
	return t
}

func (t table) keep(other table) {
	for j := range t {
		for c := range t[j] {
			t[j][c] = max(t[j][c], other[j][c])
		}
	}
}

func (t table) empty() bool {
	for j := range t {
		for _, sum := range t[j] {
			if !math.IsInf(sum, -1) {
				return false
			}
		}
	}
	return true
}

// The sums after a glyph read one way: each reading the letter of the one before, or the next; a run's first reading
// is the word's first letter.
func (w word) read(from table, first bool, way []letters.Reading, most int) table {
	m := len(w.letters)
	sums := from
	for i, reading := range way {
		next := emptyTable(m, most)
		if first && i == 0 {
			next[0][1] = w.log(reading, 0)
			sums = next
			continue
		}
		for j := range m {
			for c := 1; c < most; c++ {
				sum := sums[j][c]
				if math.IsInf(sum, -1) {
					continue
				}
				next[j][c+1] = max(next[j][c+1], sum+w.log(reading, j))
				if j+1 < m {
					next[j+1][c+1] = max(next[j+1][c+1], sum+w.log(reading, j+1))
				}
			}
		}
		sums = next
	}
	return sums
}

func (w word) log(reading letters.Reading, j int) float64 {
	return math.Log(max(oddsOf(reading, w.letters[j]), 1e-9))
}

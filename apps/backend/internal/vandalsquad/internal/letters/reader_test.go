package letters_test

import (
	"os"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
)

// Letters players painted on the map from 2026-11-18 to 2026-11-30, read by a person: those held out of the lessons
// measure the network, the others it was taught on.
func painted(t *testing.T) []letters.Sample {
	t.Helper()
	raw, err := os.ReadFile("testdata/letters.json")
	require.NoError(t, err)
	samples, err := letters.SamplesOf(raw)
	require.NoError(t, err)
	require.NotEmpty(t, samples)
	return samples
}

// A letter and the digit players write for it read as one: the words are read with both.
var alike = map[rune]rune{'0': 'O', '1': 'I', 'L': 'I', '5': 'S', '2': 'Z', '8': 'B', '6': 'G', '4': 'A', '3': 'E', '7': 'T'}

func read(t *testing.T, held bool) (right, total int) {
	t.Helper()
	reader, err := letters.NewReader()
	require.NoError(t, err)
	for _, s := range painted(t) {
		if s.Held != held {
			continue
		}
		want := unicode.ToUpper(rune(letters.Classes[s.Class]))
		got, _ := reader.Read(s.Points).Best()
		total++
		if got == want || alike[got] == want || alike[want] == got {
			right++
		}
	}
	return right, total
}

func TestTheNetworkReadsNineInTenOfTheLettersPaintedOnTheMapItNeverSaw(t *testing.T) {
	right, total := read(t, true)
	require.Equal(t, 69, total)
	assert.GreaterOrEqual(t, right, 62, "an O read as a D, an A painted five tiles tall as an R: the words weigh the odds")
}

func TestTheNetworkReadsTheLettersItWasTaughtOn(t *testing.T) {
	right, total := read(t, false)
	require.Equal(t, 114, total)
	assert.GreaterOrEqual(t, right, 110)
}

func TestAReadingSpreadsOverTheAlphabet(t *testing.T) {
	reader, err := letters.NewReader()
	require.NoError(t, err)
	reading := reader.Read(painted(t)[0].Points)
	sum := 0.0
	for _, odds := range reading {
		sum += odds
	}
	assert.InDelta(t, 1, sum, 1e-9)
	assert.InDelta(t, reading.Of('a'), reading.Of('A'), 1e-12, "a letter's cases are one")
	assert.Zero(t, reading.Of('#'))
}

func TestTheModelIsTheNetworksWeights(t *testing.T) {
	_, err := letters.NetworkOf([]byte{1, 2, 3})
	assert.ErrorIs(t, err, letters.ErrInvalidModel)
}

package letters

import (
	_ "embed"
	"strings"
	"unicode"
)

// The letters a reading spreads over: a letter's two cases are one.
const Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

//go:embed model.bin
var model []byte

// How likely the drawing is each letter of the alphabet. Players draw on hexagons, one tile at a time and not always
// well, so an O and a D, or an I and a 1, are told apart only so far: a reading says how far.
type Reading [len(Alphabet)]float64

func (r Reading) Of(letter rune) float64 {
	i := strings.IndexRune(Alphabet, unicode.ToUpper(letter))
	if i < 0 {
		return 0
	}
	return r[i]
}

func (r Reading) Best() (rune, float64) {
	best := 0
	for i, odds := range r {
		if odds > r[best] {
			best = i
		}
	}
	return rune(Alphabet[best]), r[best]
}

type Reader struct {
	network Network
}

func NewReader() (Reader, error) {
	network, err := NetworkOf(model)
	if err != nil {
		return Reader{}, err
	}
	return ReaderOf(network), nil
}

func ReaderOf(network Network) Reader {
	return Reader{network: network}
}

func (r Reader) Read(points []Point) Reading {
	p := pass{in: pictureOf(points)}
	r.network.forward(&p)
	var reading Reading
	for i, odds := range softmax(p.logits[:]) {
		letter := unicode.ToUpper(rune(Classes[i]))
		reading[strings.IndexRune(Alphabet, letter)] += odds
	}
	return reading
}

package letters

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidSample = errors.New("not a letter painted on the map")

// A letter players painted on the map, read by a person: its letter, the writing it is in, and whether it is held out
// of the lessons, to measure the network on letters it never saw.
type Sample struct {
	Class   int
	Writing string
	Held    bool
	Points  []Point
}

func SamplesOf(raw []byte) ([]Sample, error) {
	var file struct {
		Letters []struct {
			Letter  string       `json:"letter"`
			Writing string       `json:"writing"`
			Held    bool         `json:"held"`
			Points  [][2]float64 `json:"points"`
		} `json:"letters"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSample, err)
	}
	samples := make([]Sample, 0, len(file.Letters))
	for _, l := range file.Letters {
		class := strings.Index(Classes, l.Letter)
		if len(l.Letter) != 1 || class < 0 || len(l.Points) == 0 {
			return nil, fmt.Errorf("%w: %q in %s", ErrInvalidSample, l.Letter, l.Writing)
		}
		points := make([]Point, len(l.Points))
		for i, p := range l.Points {
			points[i] = Point{X: p[0], Y: p[1]}
		}
		samples = append(samples, Sample{Class: class, Writing: l.Writing, Held: l.Held, Points: points})
	}
	return samples, nil
}

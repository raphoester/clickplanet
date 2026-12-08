package vandalsquad

import (
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters/handwriting"
)

type Lesson = letters.Lesson

// The model the squad reads painted letters with, taught on the fonts' letters as players would paint them and on the
// letters players painted.
func TrainLetters(fonts [][]byte, painted []byte, lesson Lesson, told func(epoch int, loss float64)) ([]byte, error) {
	glyphs, err := handwriting.GlyphsOf(fonts)
	if err != nil {
		return nil, fmt.Errorf("failed to draw the fonts' letters: %w", err)
	}
	samples, err := letters.SamplesOf(painted)
	if err != nil {
		return nil, fmt.Errorf("failed to read the letters painted on the map: %w", err)
	}
	return letters.Train(lesson, glyphs.WithPainted(samples).Draw, told).Bytes(), nil
}

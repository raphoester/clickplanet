//go:build testing

package planetmessage

import (
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

func MapHistory(frames []ledger.Frame, hits map[ledger.EraTile]uint32, covering []eras.Era) *planetv1.MapHistory {
	answer := HistoryTotals(hits, covering)
	var previous time.Time
	for _, frame := range frames {
		answer.Frames = append(answer.Frames, MapFrame(frame, previous))
		previous = frame.At
	}
	return answer
}

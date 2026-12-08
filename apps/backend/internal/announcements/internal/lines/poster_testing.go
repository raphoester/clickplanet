//go:build testing

package lines

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// RecordedPoster keeps every line posted, in order, and refuses them all with Err.
type RecordedPoster struct {
	Err    error
	posted []Line
}

func (r *RecordedPoster) Post(_ context.Context, line Line) error {
	if r.Err != nil {
		return r.Err
	}
	r.posted = append(r.posted, line)
	return nil
}

func (r *RecordedPoster) Posted() []Line { return r.posted }

// Shown is what the chat shows of what was posted: the first line of each id.
func (r *RecordedPoster) Shown() []Line {
	seen := cpcolls.NewSet[LineID]()
	var shown []Line
	for _, line := range r.posted {
		if !seen.Contains(line.ID()) {
			seen.Add(line.ID())
			shown = append(shown, line)
		}
	}
	return shown
}

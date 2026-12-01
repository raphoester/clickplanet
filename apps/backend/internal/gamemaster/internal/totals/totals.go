package totals

import (
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var ErrNotKept = errors.New("no totals are kept of this season")

// DueOf is each sealed season with no totals kept, oldest first.
func DueOf(sealed []season.Window, kept []season.Number) []season.Window {
	done := cpcolls.NewSet(kept...)
	var due []season.Window
	for _, window := range sealed {
		if !done.Contains(window.Number) {
			due = append(due, window)
		}
	}
	return due
}

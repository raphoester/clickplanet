package inmemory_ledger_storage

import (
	"iter"
	"maps"
	"math"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

// Ordinary appends are flushed at whole seconds. A transaction can write a more precise
// timestamp directly, so keep those exceptions without widening every in-memory record.
type savedTime struct {
	position ledger.Position
	micros   int64
}

func (s *Storage) appendSavedLocked(entry ledger.Entry, net map[string]int64) {
	s.appendLocked(entry, net)
	if entry.At.Nanosecond() != 0 {
		// PostgreSQL parses COPY's fractional second as a float, rounding ties to even.
		fraction := float64(entry.At.Nanosecond()) / float64(time.Second)
		micros := entry.At.Unix()*1_000_000 + int64(math.RoundToEven(fraction*1_000_000))
		c := s.chunks[len(s.chunks)-1]
		c.precise = append(c.precise, savedTime{position: s.next - 1, micros: micros})
	}
}

// SavedEntries returns the retained head and a snapshot of the saved entries from max(head, from).
// Its caller can read the older prefix first, without keeping the ledger locked. The reader needs
// the effects of reverts, but no caller identities.
func (s *Storage) SavedEntries(from ledger.Position) (ledger.Position, iter.Seq[ledger.Entry]) {
	s.mu.Lock()
	head, end := s.headPositionLocked(), s.saved
	views := s.viewsLocked(from)
	marks := maps.Clone(s.savedMarks)
	s.mu.Unlock()

	return head, func(yield func(ledger.Entry) bool) {
		for _, v := range views {
			payloads, precise := v.payloads, v.precise
			for i, r := range v.records {
				var stored Stored
				stored, payloads = v.stored(i, payloads)
				if stored.Position >= end {
					return
				}
				entry := stored.Entry
				for len(precise) > 0 && precise[0].position < stored.Position {
					precise = precise[1:]
				}
				if len(precise) > 0 && precise[0].position == stored.Position {
					entry.At = time.UnixMicro(precise[0].micros).UTC()
					precise = precise[1:]
				}
				entry.Forgotten = r.forgotten || marks.hides(entry, stored.Position)
				entry.Scope, entry.Account = "", ""
				if !yield(entry) {
					return
				}
			}
		}
	}
}

// A loaded record keeps its row's forgotten bit, even after anonymization. For later reverts,
// keep the spans only once their save commits. A new season's mark leaves older ones in force.
type savedMarks map[ledger.Caller][]ledger.Span

func (m savedMarks) keep(head ledger.Position, updates map[ledger.Caller]ledger.Span) {
	for caller, add := range updates {
		if add.Before <= head {
			continue
		}
		spans := m[caller]
		// Before advances with each mark. Coalesce successive reverts of the same season,
		// leaving the slices of readers that started before the save untouched.
		for n := len(spans); n > 0 && spans[n-1].Before >= add.From; n-- {
			add.From = min(add.From, spans[n-1].From)
			spans = spans[: n-1 : n-1]
		}
		m[caller] = append(spans, add)
	}
}

func (m savedMarks) dropBefore(head ledger.Position) {
	for caller, spans := range m {
		if spans[0].Before > head {
			continue
		}
		for len(spans) > 0 && spans[0].Before <= head {
			spans = spans[1:]
		}
		if len(spans) == 0 {
			delete(m, caller)
		} else {
			m[caller] = spans
		}
	}
}

func (m savedMarks) hides(entry ledger.Entry, position ledger.Position) bool {
	if len(m) == 0 {
		return false
	}
	for _, read := range m[ledger.Caller{Scope: entry.Scope}] {
		if read.Holds(position) {
			return true
		}
	}
	if entry.Account != "" {
		for _, read := range m[ledger.Caller{Account: entry.Account}] {
			if read.Holds(position) {
				return true
			}
		}
	}
	return false
}

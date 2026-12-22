package inmemory_ledger_storage

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"maps"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type Persistence interface {
	Load(ctx context.Context, visit func(Stored)) (Marks, error)
	Save(ctx context.Context, changes Changes) error
}

type Stored struct {
	Position ledger.Position
	Entry    ledger.Entry
}

type Marks struct {
	Head      ledger.Position
	Forgotten map[ledger.Caller]ledger.Span
}

type Changes struct {
	From    ledger.Position
	Entries iter.Seq[Stored]
	Marks   Marks
}

const flushTimeout = 10 * time.Second

var errCorruptState = errors.New("corrupt stored ledger")

// Never start empty on a failed load: the next flush would delete every stored take.
func (s *Storage) Load(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var restoreErr error
	marks, err := s.persistence.Load(ctx, func(stored Stored) {
		if restoreErr != nil {
			return
		}
		restoreErr = s.restoreLocked(stored)
	})
	if err != nil {
		return fmt.Errorf("failed to read the stored ledger: %w", err)
	}
	if restoreErr != nil {
		return fmt.Errorf("failed to restore the stored ledger: %w", restoreErr)
	}

	s.applyMarksLocked(marks.Head, maps.Clone(marks.Forgotten))
	s.saved = s.next
	s.savedHead = marks.Head

	s.logger.Info("loaded the ledger", slog.Int("takings", s.liveLocked()))

	return nil
}

func (s *Storage) restoreLocked(stored Stored) error {
	if stored.Position < s.next {
		return fmt.Errorf("%w: event at %d overlaps events up to %d", errCorruptState, stored.Position, s.next)
	}
	event, err := ledger.EventOf(stored.Entry)
	if err != nil {
		return fmt.Errorf("%w: event at %d: %w", errCorruptState, stored.Position, err)
	}

	if stored.Position != s.next {
		if n := len(s.chunks); n > 0 {
			s.sealLocked(s.chunks[n-1])
		}
		s.next = stored.Position
	}
	s.appendSavedLocked(stored.Entry, transferOf(event))

	return nil
}

func (s *Storage) applyMarksLocked(head ledger.Position, forgotten map[ledger.Caller]ledger.Span) {
	if s.headPositionLocked() < head {
		s.next = max(s.next, head)
		s.dropLocked(int(head - s.headPositionLocked())) //nolint:gosec // bounded by what was loaded.
	}

	if forgotten == nil {
		forgotten = make(map[ledger.Caller]ledger.Span)
	}
	s.forgotten = forgotten
	s.forgetMarksLocked()
}

func (s *Storage) Name() string { return "ledger-storage" }

func (s *Storage) Run(ctx context.Context) {
	ticker := time.NewTicker(s.config.FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.flushOrLog(ctx)
		case <-ctx.Done():
			s.flushOrLog(context.WithoutCancel(ctx))
			return
		}
	}
}

func (s *Storage) flushOrLog(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, flushTimeout)
	defer cancel()

	if err := s.Flush(ctx); err != nil {
		s.logger.Error("failed to flush the ledger, retrying next tick", slog.Any("error", err))
	}
}

func (s *Storage) Flush(ctx context.Context) error {
	s.flushMu.Lock()
	defer s.flushMu.Unlock()

	s.mu.Lock()
	head := s.headPositionLocked()
	end := s.next
	from := max(s.saved, head)
	if from == end && head == s.savedHead && s.dirtyMarks.Empty() {
		s.mu.Unlock()
		return nil
	}

	views := s.viewsLocked(from)
	marks := s.marksLocked(head)
	dirty := s.dirtyMarks
	s.dirtyMarks = cpcolls.NewSet[ledger.Caller]()
	s.mu.Unlock()

	err := s.persistence.Save(ctx, Changes{
		From:    from,
		Entries: storedOf(views),
		Marks:   marks,
	})

	s.mu.Lock()
	if err != nil {
		s.dirtyMarks.AddSet(dirty)
		s.mu.Unlock()
		return fmt.Errorf("failed to save %d takes: %w", end-from, err)
	}
	s.saved = end
	s.savedHead = head
	s.savedMarks.keep(s.headPositionLocked(), marks.Forgotten)
	s.mu.Unlock()

	return nil
}

func (s *Storage) marksLocked(head ledger.Position) Marks {
	forgotten := make(map[ledger.Caller]ledger.Span, s.dirtyMarks.Len())
	s.dirtyMarks.ForEach(func(caller ledger.Caller) {
		if read, ok := s.forgotten[caller]; ok {
			forgotten[caller] = read
		}
	})

	return Marks{Head: head, Forgotten: forgotten}
}

func storedOf(views []view) iter.Seq[Stored] {
	return func(yield func(Stored) bool) {
		for _, v := range views {
			payloads := v.payloads
			for i := range v.records {
				var stored Stored
				stored, payloads = v.stored(i, payloads)
				if !yield(stored) {
					return
				}
			}
		}
	}
}

// AppendWith prepares the map first, while other plays can still append. Only
// once it has locked the world do we take the ledger tail and assign a position.
// The transaction must resolve a lost commit reply before returning.
func (s *Storage) AppendWith(ctx context.Context, on clicks.Stage, tx cpatomic.Transactioner, keep func(context.Context) ([]ledger.Event, error)) error {
	var (
		entries []ledger.Entry
		nets    []map[string]int64
		head    ledger.Position
		marks   Marks
		locked  bool
	)
	defer func() {
		if locked {
			s.mu.Unlock()
			s.flushMu.Unlock()
		}
	}()
	err := tx.InTx(ctx, func(ctx context.Context) error {
		events, err := keep(ctx)
		if err != nil {
			return err
		}
		entries = make([]ledger.Entry, 0, len(events))
		nets = make([]map[string]int64, 0, len(events))
		for _, event := range events {
			entry, err := event.Entry()
			if err != nil {
				return fmt.Errorf("failed to encode event: %w", err)
			}
			entry.Stage = on
			entries = append(entries, entry)
			nets = append(nets, transferOf(event))
		}
		if !s.flushMu.TryLock() {
			return clicks.ErrWorldBusy
		}
		if !s.mu.TryLock() {
			s.flushMu.Unlock()
			return clicks.ErrWorldBusy
		}
		locked = true
		head = s.headPositionLocked()
		from := max(s.saved, head)
		tail := storedOf(s.viewsLocked(from))
		marks = s.marksLocked(head)
		return s.persistence.Save(ctx, Changes{From: from, Marks: marks, Entries: func(yield func(Stored) bool) {
			for stored := range tail {
				if !yield(stored) {
					return
				}
			}
			for i, entry := range entries {
				if !yield(Stored{Position: s.next + ledger.Position(i), Entry: entry}) {
					return
				}
			}
		}})
	})
	if err != nil {
		return fmt.Errorf("failed to commit event and its effects: %w", err)
	}
	for i, entry := range entries {
		s.appendSavedLocked(entry, nets[i])
	}
	s.dirtyMarks = cpcolls.NewSet[ledger.Caller]()
	s.saved = s.next
	s.savedHead = head
	s.savedMarks.keep(s.headPositionLocked(), marks.Forgotten)
	return nil
}

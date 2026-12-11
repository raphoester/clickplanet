//go:build testing

package inmemory_message_storage

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

func New() *Storage {
	return &Storage{}
}

type Storage struct {
	mu      sync.Mutex
	records []messages.RecordSnapshot
}

var _ messages.Storage = (*Storage)(nil)

func (s *Storage) Append(_ context.Context, record messages.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.records = append(s.records, record.TakeSnapshot())
	return nil
}

func (s *Storage) Kept() []messages.Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept := make([]messages.Snapshot, 0, len(s.records))
	for _, record := range s.records {
		kept = append(kept, record.Message)
	}
	return kept
}

func (s *Storage) Message(_ context.Context, id messages.MessageID, since time.Time, limit int) (messages.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, kept := range s.recent(s.roomOf(id), since, limit) {
		if kept.ID != id {
			continue
		}
		// As the table: a kept reply holds the id of the message it answers, not what that one said.
		kept.Quote = messages.Quote{MessageID: kept.Quote.MessageID}
		message, err := kept.Restore()
		if err != nil {
			return messages.Message{}, fmt.Errorf("failed to restore message %q: %w", id, err)
		}
		return message, nil
	}
	return messages.Message{}, messages.ErrNotShown
}

func (s *Storage) LatestAddress(_ context.Context, account messages.AccountID) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, record := range slices.Backward(s.records) {
		if record.Message.Account == account && record.IP != "" {
			return record.IP, nil
		}
	}
	return "", messages.ErrNoAddress
}

func (s *Storage) ForgetAddressesBefore(_ context.Context, cutoff time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var forgotten int64
	for i, record := range s.records {
		if record.Message.SentAt.Before(cutoff) && record.IP != "" {
			s.records[i].IP, s.records[i].UserAgent = "", ""
			forgotten++
		}
	}
	return forgotten, nil
}

func (s *Storage) Forget(_ context.Context, account messages.AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, record := range s.records {
		if record.Message.Account == account {
			s.records[i].Message.Account = messages.NoAccount
			s.records[i].IP, s.records[i].UserAgent = "", ""
		}
	}
	return nil
}

func (s *Storage) roomOf(id messages.MessageID) messages.Room {
	for _, record := range slices.Backward(s.records) {
		if record.Message.ID == id {
			return record.Message.Room
		}
	}
	return ""
}

func (s *Storage) recent(room messages.Room, since time.Time, limit int) []messages.Snapshot {
	var recent []messages.Snapshot
	for _, record := range s.records {
		if record.Message.Room == room && !record.Message.SentAt.Before(since) {
			recent = append(recent, record.Message)
		}
	}
	return recent[max(0, len(recent)-limit):]
}

//go:build testing

package pushasks

import "sync"

type SequentialIDs struct {
	mu   sync.Mutex
	next byte
}

func (s *SequentialIDs) NewID() (AskID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.next++
	return AskID{0: 0xb, 15: s.next}, nil
}

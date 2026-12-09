package guest

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

type countingStore struct {
	guests map[Token]Guest
	reads  int
}

func (s *countingStore) Save(_ context.Context, guest Guest, token Token) error {
	s.guests[token] = guest
	return nil
}

func (s *countingStore) ByToken(_ context.Context, token Token) (Guest, error) {
	s.reads++
	g, ok := s.guests[token]
	if !ok {
		return Guest{}, ErrUnknown
	}
	return g, nil
}

func (s *countingStore) Rename(context.Context, ID, Name) error {
	return nil
}

func newTestDirectory() (*Directory, *countingStore, *cptime.FixedClock) {
	clock := cptime.NewFixedClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	store := &countingStore{guests: map[Token]Guest{
		"alice": {ID: ID{1}, Name: "Alice"},
		"bob":   {ID: ID{2}, Name: "Bob"},
	}}
	return NewDirectory(store, clock), store, clock
}

func TestAGuestReadOnceIsReadFromTheStoreNoMore(t *testing.T) {
	directory, store, _ := newTestDirectory()

	for range 3 {
		g, err := directory.ByToken(t.Context(), "alice")
		require.NoError(t, err)
		assert.Equal(t, Name("Alice"), g.Name)
	}

	assert.Equal(t, 1, store.reads)
}

func TestAnUnknownTokenIsNotKept(t *testing.T) {
	directory, _, _ := newTestDirectory()

	_, err := directory.ByToken(t.Context(), "nobody")

	require.ErrorIs(t, err, ErrUnknown)
	assert.Empty(t, directory.known)
}

func TestTheSweepForgetsAGuestIdleForADay(t *testing.T) {
	directory, store, clock := newTestDirectory()
	_, err := directory.ByToken(t.Context(), "alice")
	require.NoError(t, err)
	directory.Remember("bob", Guest{ID: ID{2}, Name: "Bobby"})

	clock.Advance(23 * time.Hour)
	directory.sweep()
	require.Len(t, directory.known, 2, "neither has been idle for a day")

	_, err = directory.ByToken(t.Context(), "bob")
	require.NoError(t, err)
	clock.Advance(time.Hour)
	directory.sweep()

	require.NotContains(t, directory.known, Token("alice"))
	require.Contains(t, directory.known, Token("bob"), "a call an hour ago keeps it")
	assert.Equal(t, 1, store.reads)
}

func TestAForgottenGuestIsReadFromTheStoreAgain(t *testing.T) {
	directory, store, clock := newTestDirectory()
	_, err := directory.ByToken(t.Context(), "alice")
	require.NoError(t, err)

	clock.Advance(24 * time.Hour)
	directory.sweep()
	g, err := directory.ByToken(t.Context(), "alice")

	require.NoError(t, err)
	assert.Equal(t, Name("Alice"), g.Name)
	assert.Equal(t, 2, store.reads)
}

func TestTheDirectoryHoldsNoMoreThanTheGuestsOfADay(t *testing.T) {
	directory, _, clock := newTestDirectory()

	for day := range 30 {
		for i := range 100 {
			directory.Remember(Token([]byte{byte(day), byte(i)}), Guest{})
		}
		clock.Advance(24 * time.Hour)
		directory.sweep()
	}

	assert.Empty(t, directory.known)
}

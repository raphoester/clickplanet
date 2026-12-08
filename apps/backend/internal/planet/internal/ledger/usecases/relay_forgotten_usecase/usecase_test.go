package relay_forgotten_usecase_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/relay_forgotten_usecase"
)

const ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

var at = time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)

type forgotten struct {
	untold map[ledger.Position]ledger.Entry
}

func (f *forgotten) Untold(_ context.Context, most int, see func(ledger.Position, ledger.Entry)) error {
	for _, position := range slices.Sorted(maps.Keys(f.untold))[:min(most, len(f.untold))] {
		see(position, f.untold[position])
	}
	return nil
}

func (f *forgotten) Told(_ context.Context, positions []ledger.Position) error {
	for _, position := range positions {
		delete(f.untold, position)
	}
	return nil
}

type sender struct {
	fails int
	sent  []proto.Message
}

func (s *sender) Send(_ context.Context, events ...proto.Message) error {
	if s.fails > 0 {
		s.fails--
		return errors.New("redis is restarting")
	}
	s.sent = append(s.sent, events...)
	return nil
}

func ledgerOf(t *testing.T, events map[ledger.Position]ledger.Event) *forgotten {
	t.Helper()

	untold := make(map[ledger.Position]ledger.Entry, len(events))
	for position, event := range events {
		entry, err := event.Entry()
		require.NoError(t, err)
		entry.Stage = clicks.WorldStage
		untold[position] = entry
	}
	return &forgotten{untold: untold}
}

func TestEachForgottenEventIsToldOnceWithTheTilesItTookFromEachFlag(t *testing.T) {
	kept := ledgerOf(t, map[ledger.Position]ledger.Event{
		7: ledger.Taking{Tile: 1, Account: ada, Country: "fr", Previous: "de", At: at},
		3: ledger.Spreading{Tile: 3, Account: ada, Country: "fr", At: at, Impacts: []clicks.Impact{
			{Tile: 3, Owner: "es", Outcome: clicks.Taken},
			{Tile: 4, Owner: "de", Outcome: clicks.Taken},
			{Tile: 5, Owner: "it", Outcome: clicks.Shielded, Shields: 2},
			{Tile: 6, Outcome: clicks.Taken},
			{Tile: 8, Owner: "de", Outcome: clicks.Taken},
		}},
		9:  ledger.Bombing{Account: ada, At: at, Blast: clicks.Blast{Tile: 9, CountryID: "fr", Cleared: []uint32{9}, Owners: []string{"de"}}},
		11: ledger.Taking{Tile: 13, Country: "fr", Previous: "de", At: at},
	})
	events := &sender{}

	told, err := relay_forgotten_usecase.New(kept, events).Execute(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 4, told)
	require.Len(t, events.sent, 2, "a bomb and a take of no account take nothing for a player")
	assert.True(t, proto.Equal(&planetv1.TakesForgotten{
		AccountId: ada, Position: 3, TakenAt: timestamppb.New(at), Taken: &planetv1.FlagTakes{Country: "fr", From: []*planetv1.PreviousTiles{
			{Previous: "", Tiles: 1}, {Previous: "de", Tiles: 2}, {Previous: "es", Tiles: 1},
		}},
	}, events.sent[0]), "%v", events.sent[0])
	assert.True(t, proto.Equal(&planetv1.TakesForgotten{
		AccountId: ada, Position: 7, TakenAt: timestamppb.New(at), Taken: &planetv1.FlagTakes{Country: "fr", From: []*planetv1.PreviousTiles{
			{Previous: "de", Tiles: 1},
		}},
	}, events.sent[1]), "%v", events.sent[1])
	assert.Empty(t, kept.untold, "every event read is told")

	told, err = relay_forgotten_usecase.New(kept, events).Execute(t.Context())
	require.NoError(t, err)
	assert.Zero(t, told)
	assert.Len(t, events.sent, 2)
}

func TestAFailedSendMarksNothingToldAndTheNextRunTellsAgain(t *testing.T) {
	kept := ledgerOf(t, map[ledger.Position]ledger.Event{
		7: ledger.Taking{Tile: 1, Account: ada, Country: "fr", Previous: "de", At: at},
	})
	events := &sender{fails: 1}
	relay := relay_forgotten_usecase.New(kept, events)

	_, err := relay.Execute(t.Context())
	require.Error(t, err)
	assert.Len(t, kept.untold, 1)

	told, err := relay.Execute(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, told)
	assert.Len(t, events.sent, 1)
}

func TestAnEventThatDoesNotReadTellsNothingOfItsBatch(t *testing.T) {
	kept := ledgerOf(t, map[ledger.Position]ledger.Event{
		7: ledger.Taking{Tile: 1, Account: ada, Country: "fr", Previous: "de", At: at},
	})
	kept.untold[8] = ledger.Entry{Stage: clicks.WorldStage, Kind: "meteor", At: at}
	events := &sender{}

	_, err := relay_forgotten_usecase.New(kept, events).Execute(t.Context())

	require.ErrorIs(t, err, ledger.ErrUnknownKind)
	assert.Empty(t, events.sent)
	assert.Len(t, kept.untold, 2)
}

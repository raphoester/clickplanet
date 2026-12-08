package relay_forgotten_usecase

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

type Ledger interface {
	Untold(ctx context.Context, most int, see func(ledger.Position, ledger.Entry)) error
	Told(ctx context.Context, positions []ledger.Position) error
}

type Sender interface {
	Send(ctx context.Context, events ...proto.Message) error
}

type Executor interface {
	Execute(ctx context.Context) (int, error)
}

const Batch = 1000

type UseCase struct {
	ledger Ledger
	events Sender
}

var _ Executor = (*UseCase)(nil)

func New(ledger Ledger, events Sender) *UseCase {
	return &UseCase{ledger: ledger, events: events}
}

// A crash between the send and the mark tells the batch again: each fact names its event's position.
func (u *UseCase) Execute(ctx context.Context) (int, error) {
	var (
		positions []ledger.Position
		facts     []proto.Message
		unread    error
	)
	if err := u.ledger.Untold(ctx, Batch, func(position ledger.Position, entry ledger.Entry) {
		positions = append(positions, position)
		told, err := forgottenOf(position, entry)
		unread = errors.Join(unread, err)
		facts = append(facts, told...)
	}); err != nil {
		return 0, fmt.Errorf("failed to read the forgotten events not told: %w", err)
	}
	if unread != nil {
		return 0, unread
	}
	if len(positions) == 0 {
		return 0, nil
	}

	if err := u.events.Send(ctx, facts...); err != nil {
		return 0, fmt.Errorf("failed to tell %d forgotten events: %w", len(facts), err)
	}
	if err := u.ledger.Told(ctx, positions); err != nil {
		return 0, fmt.Errorf("failed to mark %d forgotten events told: %w", len(positions), err)
	}
	return len(positions), nil
}

func forgottenOf(position ledger.Position, entry ledger.Entry) ([]proto.Message, error) {
	event, err := ledger.EventOf(entry)
	if err != nil {
		return nil, fmt.Errorf("the forgotten event at %d: %w", position, err)
	}

	var forgotten *planetv1.TakesForgotten
	tiles := map[string]uint32{}
	event.Replay(func(taking ledger.Taking) {
		if !taking.Credited() {
			return
		}
		if forgotten == nil {
			forgotten = &planetv1.TakesForgotten{
				AccountId: taking.Account,
				Position:  uint64(position),
				TakenAt:   timestamppb.New(taking.At),
				Taken:     &planetv1.FlagTakes{Country: taking.Country},
			}
		}
		tiles[taking.Previous]++
	})
	if forgotten == nil {
		return []proto.Message{}, nil
	}

	for _, previous := range slices.SortedFunc(maps.Keys(tiles), cmp.Compare) {
		forgotten.Taken.From = append(forgotten.Taken.From, &planetv1.PreviousTiles{Previous: previous, Tiles: tiles[previous]})
	}
	return []proto.Message{forgotten}, nil
}

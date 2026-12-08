package takes_by_country

import (
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

var (
	ErrNoFlag = errors.New("takes of no flag")
	ErrNoTime = errors.New("the takes have no time")
)

func TakeOf(event *planetv1.TilesTaken) (accounts.AccountID, Take, error) {
	account, err := accounts.AccountIDOf(event.GetAccountId())
	if err != nil {
		return accounts.AccountID{}, Take{}, fmt.Errorf("the takes at %d: %w", event.GetPosition(), err)
	}
	if err := event.GetTakenAt().CheckValid(); err != nil {
		return accounts.AccountID{}, Take{}, fmt.Errorf("the takes at %d: %w: %w", event.GetPosition(), ErrNoTime, err)
	}
	from := map[Country]uint32{}
	first := uint32(0)
	for i, tile := range event.GetTiles() {
		if i == 0 {
			first = tile.GetIndex()
		}
		from[Country(tile.GetPrevious())]++
	}
	return account, Take{
		Position:   Position(event.GetPosition()),
		FirstIndex: first,
		At:         event.GetTakenAt().AsTime(),
		Takes:      Takes{Flag: Country(event.GetCountry()), From: from},
	}, nil
}

func TakesOf(taken *planetv1.FlagTakes) (Takes, error) {
	if taken.GetCountry() == "" {
		return Takes{}, ErrNoFlag
	}
	from := make(map[Country]uint32, len(taken.GetFrom()))
	for _, previous := range taken.GetFrom() {
		from[Country(previous.GetPrevious())] += previous.GetTiles()
	}
	return Takes{Flag: Country(taken.GetCountry()), From: from}, nil
}

func ForgottenOf(forgotten *planetv1.TakesForgotten) (accounts.AccountID, Forgotten, error) {
	account, err := accounts.AccountIDOf(forgotten.GetAccountId())
	if err != nil {
		return accounts.AccountID{}, Forgotten{}, fmt.Errorf("the event forgotten at %d: %w", forgotten.GetPosition(), err)
	}
	takes, err := TakesOf(forgotten.GetTaken())
	if err != nil {
		return accounts.AccountID{}, Forgotten{}, fmt.Errorf("the event forgotten at %d: %w", forgotten.GetPosition(), err)
	}
	return account, Forgotten{Position: Position(forgotten.GetPosition()), Takes: takes}, nil
}

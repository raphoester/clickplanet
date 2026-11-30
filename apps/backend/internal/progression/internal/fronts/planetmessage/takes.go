package planetmessage

import (
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
)

var ErrNoFlag = errors.New("takes of no flag")

func TakesOf(taken *planetv1.FlagTakes) (fronts.Takes, error) {
	if taken.GetCountry() == "" {
		return fronts.Takes{}, ErrNoFlag
	}
	from := make(map[fronts.Country]uint32, len(taken.GetFrom()))
	for _, previous := range taken.GetFrom() {
		from[fronts.Country(previous.GetPrevious())] += previous.GetTiles()
	}
	return fronts.Takes{Flag: fronts.Country(taken.GetCountry()), From: from}, nil
}

func ForgottenOf(forgotten *planetv1.TakesForgotten) (accounts.AccountID, fronts.Forgotten, error) {
	account, err := accounts.AccountIDOf(forgotten.GetAccountId())
	if err != nil {
		return accounts.AccountID{}, fronts.Forgotten{}, fmt.Errorf("the event forgotten at %d: %w", forgotten.GetPosition(), err)
	}
	takes, err := TakesOf(forgotten.GetTaken())
	if err != nil {
		return accounts.AccountID{}, fronts.Forgotten{}, fmt.Errorf("the event forgotten at %d: %w", forgotten.GetPosition(), err)
	}
	return account, fronts.Forgotten{Position: fronts.Position(forgotten.GetPosition()), Takes: takes}, nil
}

package minigame

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	ErrInvalidAccount = errors.New("an account id is a uuid")
	ErrTooFewTeams    = errors.New("a minigame plays two teams or more")
	ErrSameCountry    = errors.New("each team plays its own country")
	ErrEmptyTeam      = errors.New("each team has a player")
	ErrTwoTeams       = errors.New("a player plays in one team")
)

type AccountID uuid.UUID

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return AccountID{}, fmt.Errorf("%w: %q", ErrInvalidAccount, value)
	}
	return AccountID(id), nil
}

func (a AccountID) String() string { return uuid.UUID(a).String() }

type MatchID uuid.UUID

func NewMatchID() MatchID { return MatchID(uuid.Must(uuid.NewV7())) }

func MatchIDOf(value string) (MatchID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return MatchID{}, fmt.Errorf("a match id is a uuid: %w", err)
	}
	return MatchID(id), nil
}

func (m MatchID) String() string { return uuid.UUID(m).String() }

type Country string

type Team struct {
	Country Country
	Players []AccountID
}

type Province struct {
	Board string
	ID    uint16
}

type Setup struct {
	Match    MatchID
	Teams    []Team
	Province Province
	Seed     uint64
	Ticks    *TickLateness
}

type TickLateness struct {
	Max    time.Duration
	Over10 int
}

func (t *TickLateness) Observe(late time.Duration) {
	if t == nil {
		return
	}
	t.Max = max(t.Max, late)
	if late > 10*time.Millisecond {
		t.Over10++
	}
}

func (s Setup) Validate() error {
	if len(s.Teams) < 2 {
		return ErrTooFewTeams
	}
	countries := cpcolls.NewSet[Country]()
	players := cpcolls.NewSet[AccountID]()
	for _, team := range s.Teams {
		if countries.Contains(team.Country) {
			return fmt.Errorf("%w: %s", ErrSameCountry, team.Country)
		}
		countries.Add(team.Country)
		if len(team.Players) == 0 {
			return fmt.Errorf("%w: %s", ErrEmptyTeam, team.Country)
		}
		for _, player := range team.Players {
			if players.Contains(player) {
				return fmt.Errorf("%w: %s", ErrTwoTeams, player)
			}
			players.Add(player)
		}
	}
	return nil
}

type Standing struct {
	Country Country
	Tiles   int
	Kills   int
	Deaths  int
	Lag     []Lag
}

type Lag struct {
	Late   int
	Missed int
	Gap    time.Duration
}

type Ranking []Standing

type Minigame interface {
	Play(ctx context.Context, setup Setup) (Ranking, error)
}

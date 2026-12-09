package rooms

import (
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

type Executor interface {
	Play(player match.Player, flag ground.Flag, in rules.Rules) (match.ID, error)
	Join(id match.ID, player match.Player, flag ground.Flag) (match.ID, error)
	Rematch(id match.ID, player match.Player) (match.ID, error)
	ChangeFlag(id match.ID, guest string, flag ground.Flag) error
	Leave(id match.ID, guest string) error
	List() []match.Summary
	Current(guest string) (match.ID, bool)
	Click(id match.ID, guest string, tile ground.Tile, use match.Use) (match.Budget, error)
	UseVirus(id match.ID, guest string, tile ground.Tile) error
	Drop(id match.ID, guest string, tile ground.Tile) (match.Blast, error)
	PlaceShield(id match.ID, guest string, tile ground.Tile) (match.Placement, error)
	UseRefill(id match.ID, guest string) (match.Refilling, error)
	Kick(id match.ID, owner, guest string) error
	Stop(id match.ID, owner string) error
	Restart(id match.ID, owner string) error
	StartNow(id match.ID, owner string, bots int) error
	Configure(id match.ID, owner string, settings rules.Settings) error
	Listen(id match.ID) (Subscription, error)
}

var _ Executor = (*Rooms)(nil)

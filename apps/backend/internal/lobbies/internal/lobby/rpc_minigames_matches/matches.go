package rpc_minigames_matches

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type Minigames interface {
	PlayMatch(
		ctx context.Context, req *connect.Request[minigamesv1.PlayMatchRequest],
	) (*connect.Response[minigamesv1.PlayMatchResponse], error)
	GetMatch(
		ctx context.Context, req *connect.Request[minigamesv1.GetMatchRequest],
	) (*connect.Response[minigamesv1.GetMatchResponse], error)
}

func New(minigames Minigames) Matches {
	return Matches{minigames: minigames}
}

// Matches books a lobby's battle with the minigames module, under the lobby's id, and reads its ranking.
type Matches struct {
	minigames Minigames
}

func (m Matches) Play(ctx context.Context, id lobby.ID, board string, province uint32, teams []lobby.Team) error {
	sides := make([]*minigamesv1.MatchTeam, 0, len(teams))
	for _, team := range teams {
		players := make([]string, 0, len(team.Players))
		for _, player := range team.Players {
			players = append(players, player.String())
		}
		sides = append(sides, &minigamesv1.MatchTeam{CountryId: string(team.Country), AccountIds: players})
	}
	_, err := m.minigames.PlayMatch(ctx, connect.NewRequest(&minigamesv1.PlayMatchRequest{
		MatchId: id.String(), Board: board, ProvinceId: province, Teams: sides,
	}))
	if code := connect.CodeOf(err); err != nil && (code == connect.CodeFailedPrecondition || code == connect.CodeInvalidArgument) {
		return fmt.Errorf("%w: match %s: %w", lobby.ErrMatchRefused, id, err)
	}
	if err != nil {
		return fmt.Errorf("failed to book match %s: %w", id, err)
	}
	return nil
}

// Ranking is the match's countries from first to last once it ended.
func (m Matches) Ranking(ctx context.Context, id lobby.ID) ([]lobby.Country, bool, error) {
	res, err := m.minigames.GetMatch(ctx, connect.NewRequest(&minigamesv1.GetMatchRequest{MatchId: id.String()}))
	if connect.CodeOf(err) == connect.CodeNotFound {
		return nil, false, fmt.Errorf("%w: match %s: %w", lobby.ErrMatchLost, id, err)
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to read match %s: %w", id, err)
	}
	if !res.Msg.GetEnded() {
		return nil, false, nil
	}
	ranking := make([]lobby.Country, 0, len(res.Msg.GetStandings()))
	for _, standing := range res.Msg.GetStandings() {
		ranking = append(ranking, lobby.Country(standing.GetCountryId()))
	}
	return ranking, true, nil
}

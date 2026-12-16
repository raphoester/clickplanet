package rpc_minigames_matches

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

type Minigames interface {
	PlayMatch(
		ctx context.Context, req *connect.Request[minigamesv1.PlayMatchRequest],
	) (*connect.Response[minigamesv1.PlayMatchResponse], error)
	GetMatch(
		ctx context.Context, req *connect.Request[minigamesv1.GetMatchRequest],
	) (*connect.Response[minigamesv1.GetMatchResponse], error)
	StopMatch(
		ctx context.Context, req *connect.Request[minigamesv1.StopMatchRequest],
	) (*connect.Response[minigamesv1.StopMatchResponse], error)
}

func New(minigames Minigames) Matches {
	return Matches{minigames: minigames}
}

type Matches struct {
	minigames Minigames
}

func (m Matches) Play(ctx context.Context, id clash.ID, game clash.Game, board string, province uint32, teams []clash.Team) error {
	sides := make([]*minigamesv1.MatchTeam, 0, len(teams))
	for _, team := range teams {
		players := make([]string, 0, len(team.Players))
		for _, player := range team.Players {
			players = append(players, player.String())
		}
		sides = append(sides, &minigamesv1.MatchTeam{CountryId: string(team.Country), AccountIds: players})
	}
	_, err := m.minigames.PlayMatch(ctx, connect.NewRequest(&minigamesv1.PlayMatchRequest{
		MatchId: id.String(), Game: gameOf(game), Board: board, ProvinceId: province, Teams: sides,
	}))
	if code := connect.CodeOf(err); err != nil && (code == connect.CodeFailedPrecondition || code == connect.CodeInvalidArgument) {
		return fmt.Errorf("%w: match %s: %w", clash.ErrMatchRefused, id, err)
	}
	if err != nil {
		return fmt.Errorf("failed to book match %s: %w", id, err)
	}
	return nil
}

func (m Matches) Ranking(ctx context.Context, id clash.ID) ([]clash.Country, bool, error) {
	res, err := m.minigames.GetMatch(ctx, connect.NewRequest(&minigamesv1.GetMatchRequest{MatchId: id.String()}))
	if connect.CodeOf(err) == connect.CodeNotFound {
		return nil, false, fmt.Errorf("%w: match %s: %w", clash.ErrMatchLost, id, err)
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to read match %s: %w", id, err)
	}
	if !res.Msg.GetEnded() {
		return nil, false, nil
	}
	ranking := make([]clash.Country, 0, len(res.Msg.GetStandings()))
	for _, standing := range res.Msg.GetStandings() {
		ranking = append(ranking, clash.Country(standing.GetCountryId()))
	}
	return ranking, true, nil
}

func (m Matches) Stop(ctx context.Context, id clash.ID) error {
	if _, err := m.minigames.StopMatch(ctx, connect.NewRequest(&minigamesv1.StopMatchRequest{MatchId: id.String()})); err != nil {
		return fmt.Errorf("failed to stop match %s: %w", id, err)
	}
	return nil
}

func gameOf(game clash.Game) minigamesv1.Game {
	switch game {
	case clash.GamePlane:
		return minigamesv1.Game_GAME_PLANE
	case clash.GameLoop:
		return minigamesv1.Game_GAME_LOOP
	case clash.GameFlag:
		return minigamesv1.Game_GAME_FLAG
	}
	return minigamesv1.Game_GAME_UNSPECIFIED
}

package play_match_handler

import (
	"context"
	"errors"
	"math"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
)

var (
	ErrNoProvince = errors.New("a match names its board and a province of it")
	ErrNoGame     = errors.New("a booked match names its game")
)

type Booked interface {
	Book(ctx context.Context, kind records.Kind, setup minigame.Setup) error
}

func New(booked Booked) PlayMatchHandler {
	return PlayMatchHandler{booked: booked}
}

type PlayMatchHandler struct {
	booked Booked
}

func (h PlayMatchHandler) PlayMatch(
	ctx context.Context,
	req *connect.Request[minigamesv1.PlayMatchRequest],
) (*connect.Response[minigamesv1.PlayMatchResponse], error) {
	setup, err := setupOf(req.Msg)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	kind, err := kindOf(req.Msg.GetGame())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = h.booked.Book(ctx, kind, setup)
	switch {
	case err == nil:
		return connect.NewResponse(&minigamesv1.PlayMatchResponse{}), nil
	case errors.Is(err, booked.ErrBusy):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, minigame.ErrTooFewTeams), errors.Is(err, minigame.ErrSameCountry),
		errors.Is(err, minigame.ErrEmptyTeam), errors.Is(err, minigame.ErrTwoTeams), errors.Is(err, booked.ErrNoGame):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
}

func setupOf(in *minigamesv1.PlayMatchRequest) (minigame.Setup, error) {
	match, err := minigame.MatchIDOf(in.GetMatchId())
	if err != nil {
		return minigame.Setup{}, err //nolint:wrapcheck // it names the id.
	}
	if in.GetBoard() == "" || in.GetProvinceId() == 0 || in.GetProvinceId() > math.MaxUint16 {
		return minigame.Setup{}, ErrNoProvince
	}
	teams := make([]minigame.Team, 0, len(in.GetTeams()))
	for _, team := range in.GetTeams() {
		players := make([]minigame.AccountID, 0, len(team.GetAccountIds()))
		for _, value := range team.GetAccountIds() {
			account, err := minigame.AccountIDOf(value)
			if err != nil {
				return minigame.Setup{}, err //nolint:wrapcheck // it names the id.
			}
			players = append(players, account)
		}
		teams = append(teams, minigame.Team{Country: minigame.Country(team.GetCountryId()), Players: players})
	}
	return minigame.Setup{
		Match: match, Teams: teams,
		Province: minigame.Province{Board: in.GetBoard(), ID: uint16(in.GetProvinceId())}, //nolint:gosec // checked above.
	}, nil
}

func kindOf(game minigamesv1.Game) (records.Kind, error) {
	switch game {
	case minigamesv1.Game_GAME_PLANE:
		return records.Planes, nil
	case minigamesv1.Game_GAME_LOOP:
		return records.Loops, nil
	case minigamesv1.Game_GAME_FLAG:
		return records.Flags, nil
	case minigamesv1.Game_GAME_UNSPECIFIED:
	}
	return "", ErrNoGame
}

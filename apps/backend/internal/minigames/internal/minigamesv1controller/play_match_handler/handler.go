package play_match_handler

import (
	"context"
	"errors"
	"math"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

var ErrNoProvince = errors.New("a match names its board and a province of it")

type Booked interface {
	Book(ctx context.Context, setup minigame.Setup) error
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
	err = h.booked.Book(ctx, setup)
	switch {
	case err == nil:
		return connect.NewResponse(&minigamesv1.PlayMatchResponse{}), nil
	case errors.Is(err, booked.ErrBusy):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, minigame.ErrTooFewTeams), errors.Is(err, minigame.ErrSameCountry),
		errors.Is(err, minigame.ErrEmptyTeam), errors.Is(err, minigame.ErrTwoTeams):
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

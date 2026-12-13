package caller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var (
	ErrNoAccount = errors.New("this procedure answers for an account; mint with auth.v1.AuthService/CreateSession")
	ErrGuest     = errors.New("a battle is for a signed-in player; sign in first")
)

// PlayerOf is the signed-in player that calls. Copied from the minigames' caller.
func PlayerOf(ctx context.Context) (lobby.AccountID, error) {
	account, err := lobby.AccountIDOf(cpctx.GetAccount(ctx))
	if err != nil {
		return lobby.AccountID{}, connect.NewError(connect.CodeUnauthenticated, ErrNoAccount)
	}
	if !cpctx.GetLinked(ctx) {
		return lobby.AccountID{}, connect.NewError(connect.CodePermissionDenied, ErrGuest)
	}
	return account, nil
}

// LobbyOf is the lobby a request names.
func LobbyOf(value string) (lobby.ID, error) {
	id, err := lobby.IDOf(value)
	if err != nil {
		return lobby.ID{}, connect.NewError(connect.CodeInvalidArgument, err)
	}
	return id, nil
}

package caller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var (
	ErrNoAccount = errors.New("this procedure answers for an account; mint with auth.v1.AuthService/CreateSession")
	ErrGuest     = errors.New("a match is for a signed-in player; sign in first")
)

// WatcherOf: anyone with a session watches, a guest too.
func WatcherOf(ctx context.Context) (minigame.AccountID, error) {
	account, err := minigame.AccountIDOf(cpctx.GetAccount(ctx))
	if err != nil {
		return minigame.AccountID{}, connect.NewError(connect.CodeUnauthenticated, ErrNoAccount)
	}
	return account, nil
}

func PilotOf(ctx context.Context) (minigame.AccountID, error) {
	account, err := minigame.AccountIDOf(cpctx.GetAccount(ctx))
	if err != nil {
		return minigame.AccountID{}, connect.NewError(connect.CodeUnauthenticated, ErrNoAccount)
	}
	if !cpctx.GetLinked(ctx) {
		return minigame.AccountID{}, connect.NewError(connect.CodePermissionDenied, ErrGuest)
	}
	return account, nil
}

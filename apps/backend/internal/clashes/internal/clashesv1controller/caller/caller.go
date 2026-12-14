package caller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var (
	ErrNoAccount = errors.New("this procedure answers for an account; mint with auth.v1.AuthService/CreateSession")
	ErrGuest     = errors.New("a clash is for a signed-in player; sign in first")
)

// PlayerOf is the signed-in player that calls. Copied from the minigames' caller.
func PlayerOf(ctx context.Context) (clash.AccountID, error) {
	account, err := clash.AccountIDOf(cpctx.GetAccount(ctx))
	if err != nil {
		return clash.AccountID{}, connect.NewError(connect.CodeUnauthenticated, ErrNoAccount)
	}
	if !cpctx.GetLinked(ctx) {
		return clash.AccountID{}, connect.NewError(connect.CodePermissionDenied, ErrGuest)
	}
	return account, nil
}

// ClashOf is the clash a request names.
func ClashOf(value string) (clash.ID, error) {
	id, err := clash.IDOf(value)
	if err != nil {
		return clash.ID{}, connect.NewError(connect.CodeInvalidArgument, err)
	}
	return id, nil
}

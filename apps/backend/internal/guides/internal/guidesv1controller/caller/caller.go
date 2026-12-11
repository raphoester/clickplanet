package caller

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var ErrNoAccount = errors.New("this procedure answers for an account; resume or mint with auth.v1.AuthService")

func AccountOf(ctx context.Context) (marks.AccountID, error) {
	id, err := uuid.Parse(cpctx.GetAccount(ctx))
	if err != nil || id == uuid.Nil {
		return marks.AccountID{}, connect.NewError(connect.CodeUnauthenticated, ErrNoAccount)
	}
	return marks.AccountID(id), nil
}

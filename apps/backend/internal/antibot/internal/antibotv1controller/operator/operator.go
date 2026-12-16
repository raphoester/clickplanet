// Package operator reads who calls an admin service off the context, as the admin gate put it there.
package operator

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// Nobody on the console listener, which has no gate: an empty account.
func Of(ctx context.Context) (account, client string) {
	operator := cpctx.GetOperator(ctx)
	if operator.Account() == (cpsession.AccountID{}) {
		return "", operator.Client()
	}
	return operator.Account().String(), operator.Client()
}

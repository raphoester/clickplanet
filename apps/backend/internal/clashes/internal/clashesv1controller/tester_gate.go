package clashesv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var ErrSwitchedOff = errors.New("the clashes are switched off")

type Testers interface {
	Rules(ctx context.Context) (clash.Rules, error)
}

func NewTesterGate(testers Testers) connect.Interceptor {
	return testerGate{testers: testers}
}

type testerGate struct {
	testers Testers
}

func (g testerGate) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		if err := g.admit(ctx); err != nil {
			return nil, err
		}
		return next(ctx, req)
	}
}

func (g testerGate) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (g testerGate) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		if err := g.admit(ctx); err != nil {
			return err
		}
		return next(ctx, conn)
	}
}

func (g testerGate) admit(ctx context.Context) error {
	account, err := clash.AccountIDOf(cpctx.GetAccount(ctx))
	if err != nil {
		return connect.NewError(connect.CodeUnimplemented, ErrSwitchedOff)
	}
	rules, err := g.testers.Rules(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the error net answers it.
	}
	if !rules.Tests(account) {
		return connect.NewError(connect.CodeUnimplemented, ErrSwitchedOff)
	}
	return nil
}

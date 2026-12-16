package list_bans_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
)

type Query interface {
	Bans(ctx context.Context, caller bans.Caller) ([]*antibotv1.BanEntry, error)
}

func New(query Query) ListBansHandler {
	return ListBansHandler{query: query}
}

type ListBansHandler struct {
	query Query
}

func (h ListBansHandler) ListBans(
	ctx context.Context,
	req *connect.Request[antibotv1.ListBansRequest],
) (*connect.Response[antibotv1.ListBansResponse], error) {
	caller, err := callerOf(req.Msg.GetScope(), req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	entries, err := h.query.Bans(ctx, caller)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&antibotv1.ListBansResponse{Entries: entries}), nil
}

func callerOf(scope, account string) (bans.Caller, error) {
	if scope == "" && account == "" {
		return bans.Caller{}, bans.ErrNoCaller
	}

	var caller bans.Caller
	if scope != "" {
		parsed, err := bans.ParseCaller(scope, "")
		if err != nil {
			return bans.Caller{}, fmt.Errorf("cannot list the bans: %w", err)
		}
		caller.Scope = parsed.Scope
	}
	if account != "" {
		parsed, err := bans.ParseAccount(account)
		if err != nil {
			return bans.Caller{}, fmt.Errorf("cannot list the bans: %w", err)
		}
		caller.Account = parsed
	}
	return caller, nil
}

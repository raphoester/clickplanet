package set_presence_flags_handler

import (
	"context"

	"connectrpc.com/connect"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
)

type Roster interface {
	SetFlags(flags map[players.AccountID]string)
}

type SetPresenceFlagsHandler struct {
	Roster Roster
}

func (h SetPresenceFlagsHandler) SetPresenceFlags(
	_ context.Context, req *connect.Request[playerv1.SetPresenceFlagsRequest],
) (*connect.Response[playerv1.SetPresenceFlagsResponse], error) {
	flags := make(map[players.AccountID]string, len(req.Msg.GetFlags()))
	for id, flag := range req.Msg.GetFlags() {
		account, err := players.AccountIDOf(id)
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		if !cpflags.RulesFor(flag).Temporary {
			return nil, connect.NewError(connect.CodeInvalidArgument, presence.ErrUnknownCountry)
		}
		flags[account] = flag
	}
	h.Roster.SetFlags(flags)
	return connect.NewResponse(&playerv1.SetPresenceFlagsResponse{}), nil
}

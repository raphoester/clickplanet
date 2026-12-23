package strike_void_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/voidmessage"
)

type Striker interface {
	Strike(account string, shot rehearsal.Shot) (rehearsal.PlayerView, organism.Impact, error)
}

type StrikeVoidHandler struct{ room Striker }

func New(room Striker) StrikeVoidHandler { return StrikeVoidHandler{room: room} }

func (h StrikeVoidHandler) StrikeVoid(ctx context.Context, req *connect.Request[voidv1.StrikeVoidRequest]) (*connect.Response[voidv1.StrikeVoidResponse], error) {
	m := req.Msg
	s, impact, err := h.room.Strike(cpctx.GetAccount(ctx), rehearsal.Shot{Invitation: m.GetInvitation(), Board: m.GetBoard(), Tile: m.GetTileId(), Born: int(m.GetBorn()), Number: int(m.GetNumber())})
	if err != nil {
		return nil, fmt.Errorf("strike void: %w", voidmessage.Refusal(err))
	}
	return connect.NewResponse(&voidv1.StrikeVoidResponse{
		Front: voidmessage.Front(s), Accepted: impact.Hit, Liberated: impact.Liberated, Killed: impact.Killed,
	}), nil
}

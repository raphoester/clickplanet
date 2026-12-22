package strike_void_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/voidmessage"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type Striker interface {
	Strike(account string, shot rehearsal.Shot) (rehearsal.PlayerView, organism.Impact, error)
}

type StrikeVoidHandler struct{ room Striker }

func New(room Striker) StrikeVoidHandler { return StrikeVoidHandler{room: room} }

func (h StrikeVoidHandler) StrikeVoid(ctx context.Context, req *connect.Request[planetv1.StrikeVoidRequest]) (*connect.Response[planetv1.StrikeVoidResponse], error) {
	m := req.Msg
	s, impact, err := h.room.Strike(cpctx.GetAccount(ctx), rehearsal.Shot{Invitation: m.GetInvitation(), Board: m.GetBoard(), Tile: m.GetTileId(), Born: int(m.GetBorn()), Number: int(m.GetNumber())})
	if err != nil {
		return nil, fmt.Errorf("strike void: %w", voidmessage.Refusal(err))
	}
	return connect.NewResponse(&planetv1.StrikeVoidResponse{
		Front: voidmessage.Front(s), Accepted: impact.Hit, Liberated: impact.Liberated, Killed: impact.Killed,
	}), nil
}

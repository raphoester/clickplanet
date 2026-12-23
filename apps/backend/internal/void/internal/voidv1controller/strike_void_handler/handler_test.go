package strike_void_handler_test

import (
	"testing"

	"connectrpc.com/connect"

	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/strike_void_handler"
)

type scorer struct {
	account string
	shot    rehearsal.Shot
}

func (s *scorer) Strike(account string, shot rehearsal.Shot) (rehearsal.PlayerView, organism.Impact, error) {
	s.account, s.shot = account, shot
	return rehearsal.PlayerView{Balance: 440, Version: 127}, organism.Impact{Hit: true, Liberated: true}, nil
}

func TestActorIsTakenFromSession(t *testing.T) {
	s := &scorer{}
	res, err := strike_void_handler.New(s).StrikeVoid(cpctx.AddAccountToContext(t.Context(), "user"), connect.NewRequest(&voidv1.StrikeVoidRequest{Invitation: "visit", Board: "earth-2", TileId: 192, Born: 31, Number: 16}))
	if err != nil || s.account != "user" || s.shot != (rehearsal.Shot{Invitation: "visit", Board: "earth-2", Tile: 192, Born: 31, Number: 16}) {
		t.Fatal(s, err)
	}
	if !res.Msg.GetAccepted() || !res.Msg.GetLiberated() || res.Msg.GetKilled() || res.Msg.GetFront().GetBalanceTenths() != 440 {
		t.Fatal(res.Msg)
	}
}

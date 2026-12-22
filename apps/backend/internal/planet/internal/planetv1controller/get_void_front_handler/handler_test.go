package get_void_front_handler_test

import (
	"testing"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_void_front_handler"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type reader struct{}

func (reader) Front(key, account string, seen uint32) (rehearsal.PlayerView, error) {
	if account == "" {
		return rehearsal.PlayerView{}, rehearsal.ErrSession
	}
	if key != "test" || account != "player" || seen != 18 {
		return rehearsal.PlayerView{}, rehearsal.ErrClosed
	}
	return rehearsal.PlayerView{Board: "earth-2", Version: 19, Remaining: 4, Tissue: organism.View{
		Cells:     []organism.Tissue{{ID: 13, HP: 2, Born: 7, Open: true, Source: 15}},
		Filaments: []organism.Filament{{From: 13, To: 31, Remaining: 3}},
		Hearts:    []organism.Organ{{ID: 15, Energy: 48, Max: 72, Mature: true}}, Transfers: []organism.Transfer{{Path: []uint32{14, 15}, Energy: 2}},
	}}, nil
}

func TestRehearsalViewCarriesTheBoardAndExactTarget(t *testing.T) {
	h := get_void_front_handler.New(reader{})
	req := connect.NewRequest(&planetv1.GetVoidFrontRequest{Invitation: "test", Seen: 18})
	if _, err := h.GetVoidFront(t.Context(), req); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatal(err)
	}
	ctx := cpctx.AddAccountToContext(t.Context(), "player")
	res, err := h.GetVoidFront(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	v := res.Msg.GetFront()
	if v.GetVersion() != 19 || v.GetBoard() != "earth-2" || v.GetEruptionLeft() != 4 || v.GetCells()[0].GetBorn() != 7 || !v.GetCells()[0].GetOpen() || v.GetHearts()[0].GetEnergy() != 48 || v.GetTransfers()[0].GetEnergy() != 2 {
		t.Fatal(v)
	}
	if len(v.Filaments) != 1 || v.Filaments[0].FromTile != 13 || v.Filaments[0].ToTile != 31 || v.Filaments[0].Remaining != 3 {
		t.Fatal(v.Filaments)
	}
	req.Msg.Invitation = "other"
	if _, err := h.GetVoidFront(ctx, req); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatal(err)
	}
}

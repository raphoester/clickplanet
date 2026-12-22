package control_void_rehearsal_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/control_void_rehearsal_handler"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
)

type stub struct {
	last rehearsal.Order
	err  error
}

func (s *stub) Control(o rehearsal.Order) (rehearsal.Status, error) {
	s.last = o
	return rehearsal.Status{Revision: "a2", Phase: "eruption", Sample: rehearsal.Sample{Area: 7, Elapsed: 1750 * time.Millisecond}, Rules: organism.Regulation{Remaining: 9}}, s.err
}

func TestRequestAndRejections(t *testing.T) {
	room := &stub{}
	h := control_void_rehearsal_handler.New(room)
	req := connect.NewRequest(&planetv1.ControlVoidRehearsalRequest{Action: "start", Revision: "a1", Controls: &planetv1.VoidControls{Strength: 150, Automatic: true, MaxStrength: 300}, Players: &planetv1.VoidPlayers{Count: 25, Effort: 40, Tactics: "focused", Pattern: "rally", Seed: 401}})
	res, err := h.ControlVoidRehearsal(t.Context(), req)
	if err != nil || res.Msg.GetEvent().GetEruptionLeftMs() != 13250 || res.Msg.GetEvent().GetRevision() != "a2" {
		t.Fatal(err, res)
	}
	got := room.last
	if got.Action != "start" || got.Revision != "a1" || got.Controls.Strength != 150 || !got.Controls.Automatic || got.Players.Others != 25 || got.Players.Pattern != lab.Rally || got.Players.Effort != 40 || got.Players.Tactics != lab.Focused || got.Players.Seed != 401 {
		t.Fatal(got)
	}
	req.Msg.Players.Scenario = "channel"
	if _, err := h.ControlVoidRehearsal(t.Context(), req); err != nil || room.last.Players.Scenario != lab.Channel {
		t.Fatal(room.last, err)
	}
	for e, code := range map[error]connect.Code{rehearsal.ErrStale: connect.CodeAborted, rehearsal.ErrState: connect.CodeFailedPrecondition, rehearsal.ErrOrder: connect.CodeInvalidArgument, organism.ErrSettings: connect.CodeInvalidArgument, lab.ErrOptions: connect.CodeInvalidArgument} {
		room.err = e
		if _, err := h.ControlVoidRehearsal(t.Context(), req); connect.CodeOf(err) != code {
			t.Fatal(e, err)
		}
	}
}

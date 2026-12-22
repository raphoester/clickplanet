package get_void_rehearsal_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_void_rehearsal_handler"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
)

type snapshot struct{}

func (snapshot) Read() rehearsal.Status {
	pt := rehearsal.Sample{Area: 438, Elapsed: 17500 * time.Millisecond, Effective: 140, Hearts: 5}
	return rehearsal.Status{Sample: pt, Phase: "combat", Rules: organism.Regulation{Settings: organism.DefaultSettings(), Opening: 507, GrowthLeft: 41, Response: organism.Defending, Hold: 12}, Samples: []rehearsal.Sample{pt}, Changes: []rehearsal.Change{{Sample: pt, Action: "defend"}}}
}

func TestCurrentRehearsal(t *testing.T) {
	h := get_void_rehearsal_handler.New(snapshot{})
	out, err := h.GetVoidRehearsal(t.Context(), connect.NewRequest(&planetv1.GetVoidRehearsalRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	s := out.Msg.GetEvent()
	if s.GetResponseLeftMs() != 17000 || s.GetResponse() != "defend" || s.GetGrowthLeft() != 41 || s.GetSamples()[0].GetArea() != 438 || s.GetChanges()[0].GetEffective() != 140 || s.GetControls().GetStrength() != 100 {
		t.Fatal(s)
	}
}

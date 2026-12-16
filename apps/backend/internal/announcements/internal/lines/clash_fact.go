package lines

import (
	"encoding/json"
	"fmt"
	"time"
)

// The facts a clash's room tells. A page shows nothing for a fact it does not know, so a new one ships server first.
const (
	FactJoined    = "joined"
	FactLeft      = "left"
	FactKicked    = "kicked"
	FactBet       = "bet"
	FactLocked    = "locked"
	FactWon       = "won"
	FactCancelled = "cancelled"
)

// ClashFact is one line of a clash's room. Its id is the clash's version and the account it names, so a fact the bus
// delivers again is one line, and two players leaving in one version are two.
type ClashFact struct {
	clash   string
	version uint64
	account string
	payload clashFactPayload
}

type clashFactPayload struct {
	Fact    string      `json:"fact"`
	Name    string      `json:"name,omitempty"`
	Country string      `json:"country,omitempty"`
	Reason  string      `json:"reason,omitempty"`
	Bet     *betPayload `json:"bet,omitempty"`
}

type betPayload struct {
	From uint32 `json:"from"`
	To   uint32 `json:"to"`
}

func ClashJoinedOf(clash string, version uint64, account string, name string, country string) ClashFact {
	return ClashFact{
		clash: clash, version: version, account: account,
		payload: clashFactPayload{Fact: FactJoined, Name: name, Country: country},
	}
}

// The reason is the clashes' leave reason, as the page names it: "chose" or "allegiance_changed".
func ClashLeftOf(clash string, version uint64, account string, name string, reason string) ClashFact {
	return ClashFact{
		clash: clash, version: version, account: account,
		payload: clashFactPayload{Fact: FactLeft, Name: name, Reason: reason},
	}
}

func ClashKickedOf(clash string, version uint64, account string, name string) ClashFact {
	return ClashFact{
		clash: clash, version: version, account: account,
		payload: clashFactPayload{Fact: FactKicked, Name: name},
	}
}

func ClashBetOf(clash string, version uint64, account string, name string, from uint32, to uint32) ClashFact {
	return ClashFact{
		clash: clash, version: version, account: account,
		payload: clashFactPayload{Fact: FactBet, Name: name, Bet: &betPayload{From: from, To: to}},
	}
}

func ClashLockedOf(clash string, version uint64) ClashFact {
	return ClashFact{clash: clash, version: version, payload: clashFactPayload{Fact: FactLocked}}
}

func ClashWonOf(clash string, winner string) ClashFact {
	return ClashFact{clash: clash, payload: clashFactPayload{Fact: FactWon, Country: winner}}
}

// The reason is the clashes' cancel reason, as the page names it: "organiser_left", "operator" and the others.
func ClashCancelledOf(clash string, reason string) ClashFact {
	return ClashFact{clash: clash, payload: clashFactPayload{Fact: FactCancelled, Reason: reason}}
}

func (f ClashFact) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(f.payload)
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a clash's %s line: %w", f.payload.Fact, err)
	}
	id := toldOnce(fmt.Sprintf("clashes/%s/room/%d/%s/%s", f.clash, f.version, f.payload.Fact, f.account))
	return NewLine(id, KindClashFact, at, payload).InClashRoom(f.clash), nil
}

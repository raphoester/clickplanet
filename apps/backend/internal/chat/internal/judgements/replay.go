package judgements

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type eligibleLine struct {
	ID messages.MessageID
}

type replay struct {
	Eligible []eligibleLine
}

// Which messages an answer may name. Never keep account ids, network addresses, text or moderator names.
func ReplayContext(report Report, conv Conversation) []byte {
	var x replay
	for _, line := range conv.Lines() {
		if line.Account == report.Reported && !line.Removed {
			x.Eligible = append(x.Eligible, eligibleLine{ID: line.ID})
		}
	}
	raw, _ := json.Marshal(x)
	return raw
}

// Whether the answer names a message the live judge could have acted on.
func NamesEligible(raw []byte, answer Answer) (bool, error) {
	var x replay
	if err := json.Unmarshal(raw, &x); err != nil {
		return false, fmt.Errorf("read the eligible messages: %w", err)
	}
	return slices.ContainsFunc(x.Eligible, func(line eligibleLine) bool {
		return slices.Contains(answer.Offending, line.ID)
	}), nil
}

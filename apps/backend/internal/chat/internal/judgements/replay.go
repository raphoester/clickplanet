package judgements

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes"
)

type prior struct {
	Offences int
	DayMuted bool
	Spammed  bool
}

type eligibleLine struct {
	ID  messages.MessageID
	GIF bool
}

type replay struct {
	Chat     prior
	GIFs     prior
	Eligible []eligibleLine
	Summary  string
}

func (p prior) slate() Slate {
	return Slate{offences: p.Offences, dayMuted: p.DayMuted, spammed: p.Spammed}
}

// Only the state used by Decide. Never keep account ids, network addresses, history text or moderator names.
func ReplayContext(report Report, conv Conversation, history []moderation.Snapshot, at time.Time) []byte {
	before := func(kind mutes.Kind) prior {
		s := SlateOf(history, kind, at.Add(-SlateWindow))
		return prior{Offences: s.offences, DayMuted: s.dayMuted, Spammed: s.spammed}
	}
	x := replay{Chat: before(mutes.Chat), GIFs: before(mutes.Gifs)}
	for _, line := range conv.Lines() {
		if line.Account == report.Reported && !line.Removed {
			x.Eligible = append(x.Eligible, eligibleLine{ID: line.ID, GIF: !line.Gif.None()})
		}
	}
	x.Summary = fmt.Sprintf("Previous 7 days · %d chat offences · %d GIF offences", x.Chat.Offences, x.GIFs.Offences)
	if x.Chat.DayMuted {
		x.Summary += " · 24h chat mute"
	}
	if x.GIFs.DayMuted {
		x.Summary += " · 24h GIF mute"
	}
	if x.Chat.Spammed {
		x.Summary += " · prior spam removal"
	}
	raw, _ := json.Marshal(x)
	return raw
}

// Run the very same removal, spam and mute logic without access to any store, outbox or command.
func Replay(raw []byte, answer Answer) (Decision, error) {
	var x replay
	if err := json.Unmarshal(raw, &x); err != nil {
		return Decision{}, fmt.Errorf("read the frozen slate: %w", err)
	}
	report := Report{Reported: messages.AccountID{15: 1}}
	var conv Conversation
	for _, eligible := range x.Eligible {
		line := Line{ID: eligible.ID, Account: report.Reported}
		if eligible.GIF {
			line.Gif = messages.Gif{Width: 1}
		}
		conv.Own = append(conv.Own, line)
	}
	return decide(report, conv, answer, time.Time{}, func(kind mutes.Kind) Slate {
		if kind == mutes.Gifs {
			return x.GIFs.slate()
		}
		return x.Chat.slate()
	}), nil
}

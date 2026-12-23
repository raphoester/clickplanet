package judgements

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes"
)

// The slate is wiped after 7 days with no offence: the judge reads that much of an account's history.
const SlateWindow = 7 * 24 * time.Hour

var offenceReason = regexp.MustCompile(`^offence (\d+) \((chat|gifs)\):`)

const firstSpam = "spam, no offence"

// What an account's recent history says of one kind (the chat or the GIFs), from the reasons each action carries: the
// steps are counted from the history, never from a counter of the judge's own.
type Slate struct {
	// The highest offence the window names: "offence 3 (chat): …" was the third, so the next is the fourth. A mute and
	// a removal of one offence name the same number, so it is never counted twice.
	offences int
	// Older repeat offences could remove a message without muting. Require a real three-day mute before a week.
	longestMute time.Duration
	// A spam removal that was no offence: spam again is one.
	spammed bool
}

func SlateOf(history []moderation.Snapshot, kind mutes.Kind, since time.Time) Slate {
	var slate Slate
	for _, action := range history {
		if action.At.Before(since) {
			continue
		}
		if action.Kind == moderation.Muted && action.MuteKind == kind {
			duration := action.Duration
			// A reversal can lower the effective step without shortening the original mute.
			if action.CorrectedStep > 0 {
				duration = min(duration, muteFor(action.CorrectedStep))
			}
			slate.longestMute = max(slate.longestMute, duration)
		}
		reason := string(action.Reason)
		if strings.HasPrefix(reason, firstSpam) {
			slate.spammed = true
		}
		matched := offenceReason.FindStringSubmatch(reason)
		if matched == nil || matched[2] != kind.String() {
			continue
		}
		n, err := strconv.Atoi(matched[1])
		if err != nil {
			continue
		}
		if action.CorrectedStep > 0 {
			n = action.CorrectedStep
		}
		slate.offences = max(slate.offences, n)
	}
	return slate
}

func Recount(history []moderation.Snapshot, since time.Time) map[moderation.DecisionID]int {
	steps := map[moderation.DecisionID]int{}
	for i := len(history) - 1; i >= 0; i-- {
		action := &history[i]
		id := action.By.DecisionID
		if id == "" || action.At.Before(since) {
			continue
		}
		if step, seen := steps[id]; seen {
			action.CorrectedStep = step
			continue
		}
		match := offenceReason.FindStringSubmatch(string(action.Reason))
		if match == nil {
			continue
		}
		kind := mutes.Chat
		if match[2] == mutes.Gifs.String() {
			kind = mutes.Gifs
		}
		prior := SlateOf(history[i+1:], kind, action.At.Add(-SlateWindow))
		action.CorrectedStep = prior.Next(action.Severe).Offence
		steps[id] = action.CorrectedStep
	}
	return steps
}

const (
	day       = 24 * time.Hour
	threeDays = 3 * day
	MaxMute   = 7 * day
)

// What the steps call for, for the next offence.
type Step struct {
	Offence int
	// 0 for no mute.
	Mute time.Duration
}

// The offence number keeps climbing for the history. An operator's mute also counts for the next duration.
func (s Slate) Next(severe bool) Step {
	n := s.offences + 1
	if severe {
		n = max(n, 3)
	}
	step := min(n, 5)
	switch {
	case s.longestMute >= threeDays:
		step = 6
	case s.longestMute >= day:
		step = 5
	}
	return Step{Offence: n, Mute: muteFor(step)}
}

func muteFor(step int) time.Duration {
	switch step {
	case 1:
		return 0
	case 2:
		return 15 * time.Minute
	case 3:
		return time.Hour
	case 4:
		return day
	case 5:
		return threeDays
	default:
		return MaxMute
	}
}

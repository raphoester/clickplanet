package judgements_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes"
)

func TestFrozenSlateReplaysOnlyEligibleLinesAndTheSameStepAsLive(t *testing.T) {
	c := conversation()
	c.Own = append(c.Own, judgements.Line{ID: "m-gif", Account: raider, Gif: gif, SentAt: now}, judgements.Line{ID: "m-gone", Account: raider, Removed: true})
	for _, history := range [][]moderation.Snapshot{
		nil,
		{{At: now, Reason: "offence 1 (chat): private history"}},
		{{At: now, Reason: "offence 2 (gifs): private history"}},
		{{At: now, Reason: "offence 3 (chat): private history"}},
		{{At: now, Kind: moderation.Muted, MuteKind: mutes.Chat, Duration: 24 * time.Hour}},
		{{At: now.Add(-8 * 24 * time.Hour), Reason: "offence 4 (chat): expired"}},
		{{At: now, Reason: "spam, no offence: a link"}},
	} {
		raw := judgements.ReplayContext(report(), c, history, now)
		require.NotContains(t, string(raw), "private history")
		require.NotContains(t, string(raw), gif.URL)
		require.NotContains(t, string(raw), "m-1")
		require.NotContains(t, string(raw), "m-gone")
		for _, answer := range []judgements.Answer{
			{Category: judgements.CategoryNone},
			{Category: judgements.CategoryOffence, Offending: []messages.MessageID{"m-1", "m-gone"}},
			{Category: judgements.CategoryOffence, Offending: []messages.MessageID{"m-2", "m-gif"}},
			{Category: judgements.CategoryOffence, Offending: []messages.MessageID{"m-gif"}},
			{Category: judgements.CategorySpam, Offending: []messages.MessageID{"m-2"}},
			{Category: judgements.CategoryOffence, Offending: []messages.MessageID{"m-2"}, Severe: true},
			{Category: judgements.CategorySelfHarm},
		} {
			live := judgements.Decide(report(), c, answer, history, now)
			replay, err := judgements.Replay(raw, answer)
			require.NoError(t, err)
			require.Equal(t, live.Judgement.TakeSnapshot().Verdict, replay.Judgement.TakeSnapshot().Verdict)
			require.Equal(t, live.Remove, replay.Remove)
			require.Equal(t, live.Mute, replay.Mute)
			require.Equal(t, live.Kind, replay.Kind)
			require.Equal(t, live.Reason, replay.Reason)
		}
	}
}

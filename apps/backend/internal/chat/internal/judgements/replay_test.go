package judgements_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

func TestAReplayKeepsOnlyTheIDsTheJudgeCouldActOn(t *testing.T) {
	c := conversation()
	c.Own = append(c.Own,
		judgements.Line{ID: "m-gif", Account: raider, Gif: gif, SentAt: now},
		judgements.Line{ID: "m-gone", Account: raider, Removed: true})
	raw := judgements.ReplayContext(report(), c)
	assert.NotContains(t, string(raw), gif.URL)

	for id, eligible := range map[messages.MessageID]bool{"m-2": true, "m-gif": true, "m-1": false, "m-gone": false} {
		named, err := judgements.NamesEligible(raw, judgements.Answer{Offending: []messages.MessageID{id}})
		require.NoError(t, err)
		assert.Equal(t, eligible, named, id)
	}
}

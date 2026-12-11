package ledger

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEveryKindSaysWhetherAHandMadeIt(t *testing.T) {
	assert.Equal(t, slices.Sorted(maps.Keys(kinds)), slices.Sorted(maps.Keys(byHand)))
}

func TestAKindTheLedgerDoesNotKnowIsAnError(t *testing.T) {
	_, err := Entry{Kind: "teleport"}.ByHand()

	require.ErrorIs(t, err, ErrUnknownKind)
}

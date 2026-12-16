package bans_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

func TestEachBanGivenAndLiftedIsKeptWithItsCause(t *testing.T) {
	clock := newClock()
	history := &bans.MemoryHistory{}
	book := book{t: t, inner: bans.NewBook(fixed(ladder()), pardon, clock, bans.NewMemoryStore(), bans.NewMemoryStore(),
		cpatomic.FakeTransactioner{}, &bans.MemoryEnforcer{}, history)}
	guest := bans.Caller{Scope: "1.2.3.4", Account: "guest"}

	flagged, _ := book.Flag(guest)
	clock.Advance(time.Minute)
	book.Unban(bans.Caller{Account: "guest"})

	kept := history.Kept()
	require.Len(t, kept, 3)
	assert.Equal(t, bans.Entry{Caller: bans.Caller{Account: "guest"}, At: newClock().Now(), Sentence: flagged, Cause: byJury}, kept[0])
	assert.Equal(t, bans.Entry{Caller: bans.Caller{Scope: "1.2.3.4"}, At: newClock().Now(), Sentence: flagged, Cause: byJury}, kept[1])
	assert.Equal(t, bans.Entry{
		Caller: bans.Caller{Account: "guest"}, At: clock.Now(), Lifted: true, Sentence: flagged, Cause: byOperator,
	}, kept[2])
}

func TestAChangeThatChangesNothingKeepsNothing(t *testing.T) {
	clock := newClock()
	history := &bans.MemoryHistory{}
	book := book{t: t, inner: bans.NewBook(fixed(ladder()), pardon, clock, bans.NewMemoryStore(), bans.NewMemoryStore(),
		cpatomic.FakeTransactioner{}, &bans.MemoryEnforcer{}, history)}

	book.Flag(bans.Caller{Scope: "1.2.3.4"})
	_, accepted := book.Flag(bans.Caller{Scope: "1.2.3.4"})
	book.Unban(bans.Caller{Scope: "5.6.7.8"})

	assert.False(t, accepted)
	assert.Len(t, history.Kept(), 1)
}

package inprocess_clash_feed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/inprocess_clash_feed"
)

func TestEveryListenerHearsEveryFactInOrder(t *testing.T) {
	feed := inprocess_clash_feed.New()
	first, stopFirst := feed.Listen()
	defer stopFirst()
	second, stopSecond := feed.Listen()
	defer stopSecond()
	id := clash.NewID()

	feed.Tell(clash.LockingStarted{Clash: id, Version: 2}, clash.ReadyCleared{Clash: id, Version: 3})

	for _, facts := range []<-chan clash.Fact{first, second} {
		assert.Equal(t, clash.Fact(clash.LockingStarted{Clash: id, Version: 2}), <-facts)
		assert.Equal(t, clash.Fact(clash.ReadyCleared{Clash: id, Version: 3}), <-facts)
	}
}

func TestASlowListenerIsDropped(t *testing.T) {
	feed := inprocess_clash_feed.New()
	facts, stop := feed.Listen()
	defer stop()

	id := clash.NewID()
	for version := range uint64(300) {
		feed.Tell(clash.ReadyCleared{Clash: id, Version: version + 1})
	}

	count := 0
	for range facts {
		count++
	}
	require.Equal(t, 256, count, "the channel closed after its backlog")
}

func TestAVersionToldEarlyWaitsForTheOneBefore(t *testing.T) {
	feed := inprocess_clash_feed.New()
	facts, stop := feed.Listen()
	defer stop()
	id := clash.NewID()
	feed.Tell(clash.Opened{Clash: clash.Snapshot{ID: id, Version: 1}})

	feed.Tell(clash.Kicked{Clash: id, Version: 3}, clash.ReadyCleared{Clash: id, Version: 3})
	feed.Tell(clash.ReadyMarked{Clash: id, Version: 2})
	feed.Tell(clash.ReadyMarked{Clash: id, Version: 2})

	assert.Equal(t, []clash.Fact{
		clash.Opened{Clash: clash.Snapshot{ID: id, Version: 1}},
		clash.ReadyMarked{Clash: id, Version: 2},
		clash.Kicked{Clash: id, Version: 3},
		clash.ReadyCleared{Clash: id, Version: 3},
	}, heard(facts), "a version told twice is told once")
}

func TestAClashWaitsForAMissingVersionOnlySoLong(t *testing.T) {
	feed := inprocess_clash_feed.New()
	facts, stop := feed.Listen()
	defer stop()
	id := clash.NewID()
	feed.Tell(clash.ReadyMarked{Clash: id, Version: 1})

	for version := range uint64(17) {
		feed.Tell(clash.ReadyMarked{Clash: id, Version: version + 3})
	}

	assert.Len(t, heard(facts), 18, "version 2 never came: the page reads the clash again on the gap")
}

func TestAClashThatEndedIsForgotten(t *testing.T) {
	feed := inprocess_clash_feed.New()
	facts, stop := feed.Listen()
	defer stop()
	id := clash.NewID()
	feed.Tell(clash.Cancelled{Clash: id, Version: 7})

	feed.Tell(clash.ReadyMarked{Clash: id, Version: 3})

	assert.Len(t, heard(facts), 2, "a clash heard of anew starts its order again")
}

func heard(facts <-chan clash.Fact) []clash.Fact {
	var all []clash.Fact
	for {
		select {
		case fact := <-facts:
			all = append(all, fact)
		default:
			return all
		}
	}
}

package paint

import (
	"cmp"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
)

type Painter struct {
	Account cpsession.AccountID
	Flag    string
}

// The account whose takes first painted most of the tiles, and its flag. Each tile's takes, which come oldest first,
// are walked back from the latest to the first of the ground's flag: a player who paints a word over in another flag
// keeps its shape, and the takes passed before it are the writer's.
func FirstPainterOf(takes []Take, tiles []drawings.TileID, ground string) (Painter, bool) {
	asked := make(map[drawings.TileID][]Take, len(tiles))
	for _, tile := range tiles {
		asked[tile] = nil
	}
	for _, take := range takes {
		if painted, ok := asked[take.Tile]; ok && take.Account != cpsession.NoAccount {
			asked[take.Tile] = append(painted, take)
		}
	}

	type count struct {
		tiles int
		flags map[string]int
	}
	counts := map[cpsession.AccountID]*count{}
	for _, painted := range asked {
		first, ok := firstOf(painted, ground)
		if !ok {
			continue
		}
		c, ok := counts[first.Account]
		if !ok {
			c = &count{flags: map[string]int{}}
			counts[first.Account] = c
		}
		c.tiles++
		c.flags[first.Flag]++
	}
	if len(counts) == 0 {
		return Painter{}, false
	}

	accounts := make([]cpsession.AccountID, 0, len(counts))
	for account := range counts {
		accounts = append(accounts, account)
	}
	slices.SortFunc(accounts, func(a, b cpsession.AccountID) int {
		if c := cmp.Compare(counts[b].tiles, counts[a].tiles); c != 0 {
			return c
		}
		return cmp.Compare(a.String(), b.String())
	})
	painter := accounts[0]
	flags := make([]string, 0, len(counts[painter].flags))
	for flag := range counts[painter].flags {
		flags = append(flags, flag)
	}
	slices.SortFunc(flags, func(a, b string) int {
		if c := cmp.Compare(counts[painter].flags[b], counts[painter].flags[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	return Painter{Account: painter, Flag: flags[0]}, true
}

func firstOf(painted []Take, ground string) (Take, bool) {
	var first Take
	found := false
	for i := len(painted) - 1; i >= 0 && painted[i].Flag != ground; i-- {
		first, found = painted[i], true
	}
	return first, found
}

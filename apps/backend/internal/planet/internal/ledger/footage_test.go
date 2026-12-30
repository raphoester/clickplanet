package ledger_test

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

func denseOf(owners ...string) clicks.DenseBatch {
	batch := clicks.DenseBatch{Start: 1, Codes: []string{""}}
	codes := map[string]uint16{"": 0}
	for _, owner := range owners {
		code, known := codes[owner]
		if !known {
			code = uint16(len(batch.Codes))
			codes[owner] = code
			batch.Codes = append(batch.Codes, owner)
		}
		batch.Tiles = binary.LittleEndian.AppendUint16(batch.Tiles, code)
	}
	return batch
}

func ownersOf(batch clicks.DenseBatch) []string {
	owners := make([]string, len(batch.Tiles)/2)
	for i := range owners {
		owners[i] = batch.Codes[binary.LittleEndian.Uint16(batch.Tiles[i*2:])]
	}
	return owners
}

type filmed struct {
	*ledger.Footage
	scenes []ledger.Scene
}

func footageOf(t *testing.T, since, until time.Time, events ...ledger.Event) *filmed {
	t.Helper()
	footage := &filmed{}
	footage.Footage = ledger.NewFootage(since, until, clicks.WorldStage, func(scene ledger.Scene) error {
		footage.scenes = append(footage.scenes, scene)
		return nil
	})
	for _, event := range events {
		require.NoError(t, footage.See(clicks.WorldStage, event))
	}
	return footage
}

func TestTheOpeningIsWhatEachTileHeldBeforeItsFirstChangeAfterSince(t *testing.T) {
	since := start.Add(time.Minute)
	footage := footageOf(t, since, start.Add(time.Hour),
		ledger.Taking{Tile: 1, Country: "it", At: start},
		ledger.Taking{Tile: 1, Country: "fr", Previous: "it", At: since},
		ledger.Taking{Tile: 1, Country: "de", Previous: "fr", At: since.Add(time.Second)},
		ledger.Taking{Tile: 2, Country: "fr", At: since.Add(time.Second)},
	)

	opening := footage.Opening(denseOf("de", "fr", "pl"))

	assert.Equal(t, []string{"it", "", "pl"}, ownersOf(opening))
}

func TestTheOpeningRewindsPastTheEndOfTheWindow(t *testing.T) {
	until := start.Add(time.Minute)
	footage := footageOf(t, start, until,
		ledger.Taking{Tile: 1, Country: "fr", Previous: "it", At: start},
		ledger.Taking{Tile: 1, Country: "de", Previous: "fr", At: until.Add(time.Hour)},
	)

	assert.Equal(t, []string{"it"}, ownersOf(footage.Opening(denseOf("de"))))
	assert.Len(t, footage.scenes, 1, "only what happened inside the window is shown")
}

func TestABombsClearedTilesOpenOnTheirOwnersAndItsStruckTilesWithTheShieldItTook(t *testing.T) {
	footage := footageOf(t, start, start.Add(time.Hour), ledger.Bombing{At: start, Blast: clicks.Blast{
		Tile: 1, CountryID: "fr", Cleared: []uint32{1, 2}, Owners: []string{"de", "pl"},
		Struck: []uint32{3}, Left: []int{2}, StruckOwners: []string{"de"},
	}})

	now := denseOf("", "", "it")
	now.Shields = []byte{0, 0, 2}
	opening := footage.Opening(now)

	assert.Equal(t, []string{"de", "pl", "it"}, ownersOf(opening))
	assert.Equal(t, []byte{0, 0, 3}, opening.Shields)
	assert.Equal(t, []byte{0, 0, 2}, now.Shields, "rewinding does not alter the snapshot")
}

func TestAWavesStruckTilesOpenWithEveryShieldItsWaterTook(t *testing.T) {
	footage := footageOf(t, start, start.Add(time.Hour), ledger.Bombing{At: start, Blast: clicks.Blast{
		CountryID: "fr", Struck: []uint32{3}, Left: []int{1}, StruckOwners: []string{"de"},
		Wave: &clicks.Wave{Reach: 0.06, Depth: 4, Hits: []clicks.WaveHit{{Tile: 3, Struck: 3}}},
	}})

	now := denseOf("", "", "de")
	now.Shields = []byte{0, 0, 1}

	assert.Equal(t, []byte{0, 0, 4}, footage.Opening(now).Shields)
}

func TestShieldsOpenAsTheyStoodBeforeTheirFirstChange(t *testing.T) {
	footage := footageOf(t, start, start.Add(time.Hour),
		ledger.Shielding{Tile: 1, Country: "fr", Shields: 1, At: start},
		ledger.Striking{Tile: 2, Country: "de", Owner: "fr", Shields: 4, At: start},
		ledger.Striking{Tile: 2, Country: "de", Owner: "fr", Shields: 3, At: start.Add(time.Second)},
	)

	now := denseOf("fr", "fr", "fr")
	now.Shields = []byte{1, 3, 7}
	opening := footage.Opening(now)

	assert.Equal(t, []byte{0, 5, 7}, opening.Shields)
	assert.Equal(t, []string{"fr", "fr", "fr"}, ownersOf(opening))
}

func TestAnOwnerTheMapNoLongerHoldsIsAddedToTheCodes(t *testing.T) {
	footage := footageOf(t, start, start.Add(time.Hour), ledger.Taking{Tile: 1, Country: "fr", Previous: "ps", At: start})

	opening := footage.Opening(denseOf("fr"))

	assert.Equal(t, []string{"ps"}, ownersOf(opening))
	assert.Equal(t, []string{"", "fr"}, denseOf("fr").Codes, "the map it was given is left as it was")
}

func TestTheOpeningRestoresShieldsOnlyInsideTheRequestedRange(t *testing.T) {
	footage := footageOf(t, start, start.Add(time.Hour),
		ledger.Striking{Tile: 39, Country: "fr", Owner: "de", Shields: 1, At: start},
		ledger.Striking{Tile: 40, Country: "fr", Owner: "de", Shields: 254, At: start},
		ledger.Striking{Tile: 42, Country: "fr", Owner: "de", Shields: 0, At: start},
		ledger.Striking{Tile: 43, Country: "fr", Owner: "de", Shields: 2, At: start},
	)
	now := denseOf("de", "de", "de")
	now.Start = 40
	assert.Equal(t, []byte{255, 0, 1}, footage.Opening(now).Shields)
	assert.Empty(t, now.Shields)

	now.Start = 44
	assert.Empty(t, footage.Opening(now).Shields)
}

func TestAClickWithASpreadShowsEachTileItTookThenTheSpread(t *testing.T) {
	footage := footageOf(t, start, start.Add(time.Hour), ledger.Spreading{
		Tile: 1, Country: "fr", At: start, Impacts: []clicks.Impact{
			{Tile: 2, Owner: "de", Outcome: clicks.Taken},
			{Tile: 3, Owner: "pl", Outcome: clicks.Shielded, Shields: 1},
		},
	})

	assert.Equal(t, []ledger.Scene{
		{At: start, Change: &ledger.Change{TileUpdate: clicks.TileUpdate{Tile: 2, Value: "fr", Previous: "de"}}},
		{At: start, Change: &ledger.Change{
			TileUpdate: clicks.TileUpdate{Tile: 3, Value: "pl", Previous: "pl", Shields: 1}, Was: 2,
		}},
		{At: start, Spread: &ledger.Bonus{Tile: 1, Country: "fr", Tiles: []uint32{2, 3}}},
	}, footage.scenes)
}

func TestAClickShowsAsAClickedTile(t *testing.T) {
	footage := footageOf(t, start, start.Add(time.Hour),
		ledger.Taking{Tile: 1, Country: "fr", Previous: "de", At: start},
		ledger.Striking{Tile: 2, Country: "fr", Owner: "de", Shields: 0, At: start},
	)

	assert.Equal(t, []ledger.Scene{
		{At: start, Change: &ledger.Change{TileUpdate: clicks.TileUpdate{Tile: 1, Value: "fr", Previous: "de", Clicked: true}}},
		{At: start, Change: &ledger.Change{
			TileUpdate: clicks.TileUpdate{Tile: 2, Value: "de", Previous: "de", Clicked: true}, Was: 1,
		}},
	}, footage.scenes)
}

func TestAnEnclosureShowsAsOneSceneWithItsTiles(t *testing.T) {
	impacts := []clicks.Impact{
		{Tile: 2, Owner: "de", Outcome: clicks.Taken},
		{Tile: 3, Owner: "pl", Outcome: clicks.Shielded, Shields: 1},
	}
	footage := footageOf(t, start, start.Add(time.Hour), ledger.Enclosing{Tile: 9, Country: "fr", At: start, Impacts: impacts})

	assert.Equal(t, []ledger.Scene{
		{At: start, Enclosure: &ledger.Enclosure{Tile: 9, Country: "fr", Impacts: impacts}},
	}, footage.scenes)

	opening := footage.Opening(denseOf("it", "fr", "pl"))
	assert.Equal(t, []string{"it", "de", "pl"}, ownersOf(opening), "the tile taken is shown as it was")
	assert.Equal(t, []byte{0, 0, 2}, opening.Shields, "the tile struck had a shield more")
}

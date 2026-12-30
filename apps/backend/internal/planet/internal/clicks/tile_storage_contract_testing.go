//go:build testing

package clicks

import (
	"context"
	"encoding/binary"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

const contractMaxIndex = 100_000

// The island and its cape are one landmass, two provinces; the islet is a landmass and a province of its own.
var (
	contractIsland = []uint32{90_001, 90_002, 90_003}
	contractCape   = []uint32{90_005}
	contractIslet  = []uint32{90_004}
)

type TileStorageContractSuite struct {
	suite.Suite

	NewStorage func(ground *Ground) TileStorage

	storage TileStorage
}

func (s *TileStorageContractSuite) SetupTest() {
	borders := BordersOf(contractMaxIndex, append(slices.Clone(contractIsland), contractCape...), contractIslet)
	s.storage = s.NewStorage(GroundOfProvinces("test-board", borders, NewCapitals(map[string]uint32{}),
		ProvincesOf("test-provinces", borders, contractIsland, contractCape, contractIslet)))
}

func (s *TileStorageContractSuite) subscribe(timeout time.Duration) (<-chan Change, context.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	s.T().Cleanup(cancel)

	listener, _, err := s.storage.Subscribe(ctx)
	s.Require().NoError(err)

	return listener, ctx
}

func (s *TileStorageContractSuite) next(ctx context.Context, listener <-chan Change) Change {
	select {
	case <-ctx.Done():
		s.T().Fatal("timeout")
	case change := <-listener:
		return change
	}

	return Change{}
}

func (s *TileStorageContractSuite) set(ctx context.Context, tile uint32, flag string) error {
	return Seed(ctx, s.storage, tile, flag)
}

func (s *TileStorageContractSuite) click(ctx context.Context, tile uint32, flag string) error {
	return SeedClick(ctx, s.storage, tile, flag)
}

func (s *TileStorageContractSuite) fortify(ctx context.Context, tile uint32, flag string, most int) (Fortification, error) {
	return Fortify(ctx, s.storage, tile, flag, most)
}

func (s *TileStorageContractSuite) claim(ctx context.Context, tile uint32, flag string) Impact {
	impact, err := NewClaiming(s.storage, func() int { return 10 }, NewSnareLog()).Click(ctx, tile, flag)
	s.Require().NoError(err)
	return impact
}

func (s *TileStorageContractSuite) owners(start, end uint32) map[uint32]string {
	batch, err := s.storage.StateBatchDense(start, end)
	s.Require().NoError(err)

	state := make(map[uint32]string)
	for i := 0; i+1 < len(batch.Tiles); i += 2 {
		if code := binary.LittleEndian.Uint16(batch.Tiles[i : i+2]); code != 0 {
			state[batch.Start+uint32(i/2)] = batch.Codes[code] //nolint:gosec // i/2 is a tile offset inside the batch.
		}
	}

	return state
}

func (s *TileStorageContractSuite) TestClickPublishesTheUpdateAsAClick() {
	s.Require().NoError(s.set(context.Background(), 10, "us"))
	listener, ctx := s.subscribe(2 * time.Second)

	s.Require().NoError(s.click(ctx, 10, "fr"))

	s.Equal(&TileUpdate{Tile: 10, Value: "fr", Previous: "us", Clicked: true}, s.next(ctx, listener).Update)
}

func (s *TileStorageContractSuite) TestAClickByAnAccountNamesItAndAPlainWriteNamesNobody() {
	ana := uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f")
	listener, ctx := s.subscribe(2 * time.Second)
	by := cpctx.AddAccountToContext(ctx, ana.String())

	s.Require().NoError(s.click(by, 10, "fr"))
	s.Require().NoError(s.set(by, 11, "fr"))

	s.Equal(&TileUpdate{Tile: 10, Value: "fr", Clicked: true, By: cpsession.AccountID(ana)}, s.next(ctx, listener).Update)
	s.Equal(&TileUpdate{Tile: 11, Value: "fr"}, s.next(ctx, listener).Update)
}

func (s *TileStorageContractSuite) TestClickOnATileAlreadyHeldPublishesNothing() {
	s.Require().NoError(s.set(context.Background(), 10, "fr"))
	listener, ctx := s.subscribe(200 * time.Millisecond)

	s.Require().NoError(s.click(context.Background(), 10, "fr"))

	select {
	case <-ctx.Done():
	case change, open := <-listener:
		if open {
			s.T().Errorf("unexpected change %v", change)
		}
	}
}

func (s *TileStorageContractSuite) TestClickRefusesATileOutOfRange() {
	s.Error(s.click(context.Background(), contractMaxIndex+1, "fr"))
}

func (s *TileStorageContractSuite) TestSetOverATileCarriesThePreviousOwner() {
	s.Require().NoError(s.set(context.Background(), 10, "us"))
	listener, ctx := s.subscribe(2 * time.Second)

	s.Require().NoError(s.set(ctx, 10, "fr"))

	s.Equal(&TileUpdate{Tile: 10, Value: "fr", Previous: "us"}, s.next(ctx, listener).Update)
}

func (s *TileStorageContractSuite) TestSetOnATileAlreadyHeldPublishesNothing() {
	s.Require().NoError(s.set(context.Background(), 10, "fr"))
	listener, ctx := s.subscribe(200 * time.Millisecond)

	s.Require().NoError(s.set(context.Background(), 10, "fr"))

	select {
	case <-ctx.Done():
	case change, open := <-listener:
		if open {
			s.T().Errorf("unexpected change %v", change)
		}
	}
}

func (s *TileStorageContractSuite) TestSetRefusesATileOutOfRange() {
	s.Error(s.set(context.Background(), contractMaxIndex+1, "fr"))
}

func (s *TileStorageContractSuite) TestEverySubscriberGetsEveryChange() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	listeners := make([]<-chan Change, 0, 5)
	for range 5 {
		listener, _, err := s.storage.Subscribe(ctx)
		s.Require().NoError(err)
		listeners = append(listeners, listener)
	}

	s.Require().NoError(s.set(ctx, 42, "fr"))

	for _, listener := range listeners {
		s.Equal(&TileUpdate{Tile: 42, Value: "fr"}, s.next(ctx, listener).Update)
	}
}

func (s *TileStorageContractSuite) TestSubscribeClosesTheFeedWhenTheContextEnds() {
	ctx, cancel := context.WithCancel(context.Background())

	listener, _, err := s.storage.Subscribe(ctx)
	s.Require().NoError(err)

	cancel()

	select {
	case _, open := <-listener:
		s.False(open, "the feed is closed")
	case <-time.After(2 * time.Second):
		s.T().Fatal("the feed was not closed after the context was cancelled")
	}

	s.NoError(s.set(context.Background(), 1, "fr"))
}

func (s *TileStorageContractSuite) TestClearEmptiesTheTilesAndPublishesOneBlast() {
	s.Require().NoError(s.set(context.Background(), 10, "fr"))
	s.Require().NoError(s.set(context.Background(), 12, "jp"))
	listener, ctx := s.subscribe(2 * time.Second)

	blast, err := s.storage.Clear(ctx, Blast{Tile: 11, CountryID: "de", Cleared: []uint32{10, 11, 12}})
	s.Require().NoError(err)
	s.Equal([]uint32{10, 12}, blast.Cleared, "only tiles that were held are reported")
	s.Equal([]string{"fr", "jp"}, blast.Owners, "with the flag each one wore")

	change := s.next(ctx, listener)
	s.Require().NotNil(change.Blast)
	s.Equal([]uint32{10, 12}, change.Blast.Cleared)
	s.Equal("de", change.Blast.CountryID)
	s.Empty(listener, "one event for the blast, not one per tile")

	owner, _ := s.storage.Owner(10)
	s.Empty(owner)
}

func (s *TileStorageContractSuite) TestClearRefusesATileOutOfRange() {
	_, err := s.storage.Clear(context.Background(), Blast{Cleared: []uint32{contractMaxIndex + 1}})
	s.Error(err)
}

func (s *TileStorageContractSuite) TestAStateBatchReadsTheHeldTilesInRange() {
	for _, tile := range []uint32{10, 20, 30} {
		s.Require().NoError(s.set(context.Background(), tile, "fr"))
	}

	s.Equal(map[uint32]string{10: "fr", 20: "fr", 30: "fr"}, s.owners(10, 30))
	s.Equal(map[uint32]string{10: "fr", 20: "fr", 30: "fr"}, s.owners(5, contractMaxIndex+1_000), "an end past the map is clamped")
}

func (s *TileStorageContractSuite) TestAStateBatchIsDenseAndKeepsItsOffset() {
	storage := s.NewStorage(GroundOf(BordersOf(9)))
	s.Require().NoError(Seed(context.Background(), storage, 2, "fr"))
	s.Require().NoError(Seed(context.Background(), storage, 4, "gb-eng"))

	read := func(start, end uint32) (uint32, []string) {
		batch, err := storage.StateBatchDense(start, end)
		s.Require().NoError(err)

		codes := make([]string, 0, len(batch.Tiles)/2)
		for i := 0; i+1 < len(batch.Tiles); i += 2 {
			codes = append(codes, batch.Codes[binary.LittleEndian.Uint16(batch.Tiles[i:i+2])])
		}

		return batch.Start, codes
	}

	start, codes := read(0, 9)
	s.Equal(uint32(0), start)
	s.Equal([]string{"", "", "fr", "", "gb-eng", "", "", "", "", ""}, codes, "unowned tiles read as empty")

	start, codes = read(4, 5)
	s.Equal(uint32(4), start)
	s.Equal([]string{"gb-eng", ""}, codes)

	batch, err := storage.StateBatchDense(0, 0)
	s.Require().NoError(err)
	batch.Codes[0] = "tampered"
	_, codes = read(0, 0)
	s.Equal([]string{""}, codes, "the code table is a copy, not the live one")

	_, err = storage.StateBatchDense(5, 4)
	s.Error(err, "an inverted range is refused")
}

func (s *TileStorageContractSuite) TestShareFollowsSetsAndBlasts() {
	ctx := context.Background()
	for tile := uint32(1); tile <= 10; tile++ {
		s.Require().NoError(s.set(ctx, tile, "bg"))
	}
	s.Require().NoError(s.set(ctx, 3, "fr"))
	s.Require().NoError(s.set(ctx, 4, "bg"))

	s.InDelta(9.0/contractMaxIndex, s.storage.Share("bg"), 1e-12)
	s.InDelta(1.0/contractMaxIndex, s.storage.Share("fr"), 1e-12)

	_, err := s.storage.Clear(ctx, Blast{Cleared: []uint32{1, 2, 3, 50}})
	s.Require().NoError(err)

	s.InDelta(7.0/contractMaxIndex, s.storage.Share("bg"), 1e-12)
	s.Zero(s.storage.Share("fr"))
	s.Zero(s.storage.Share("de"), "a country that never clicked holds nothing")
	s.Zero(s.storage.Share(""), "unowned ground is nobody's share")
}

func (s *TileStorageContractSuite) TestRestoreGivesBackOnlyTheTilesStillHoldingFrom() {
	ctx := context.Background()
	for tile, country := range map[uint32]string{3: "ps", 4: "de", 5: "ps"} {
		s.Require().NoError(s.set(ctx, tile, country))
	}

	restored, err := s.storage.Restore(ctx, []Restoration{
		{Tile: 3, From: "ps", To: "il"},
		{Tile: 4, From: "ps", To: "il"},
		{Tile: 5, From: "ps", To: ""},
		{Tile: contractMaxIndex + 1, From: "ps", To: "il"},
	})
	s.Require().NoError(err)

	s.Equal(2, restored)
	s.Equal(map[uint32]string{3: "il", 4: "de"}, s.owners(0, 10))
	s.Equal(0, s.storage.Held("ps"))
	s.Equal(1, s.storage.Held("il"))
}

func (s *TileStorageContractSuite) TestRestorePublishesOneOrdinaryUpdatePerTile() {
	s.Require().NoError(s.set(context.Background(), 7, "ps"))
	listener, ctx := s.subscribe(2 * time.Second)

	_, err := s.storage.Restore(ctx, []Restoration{{Tile: 7, From: "ps", To: "il"}})
	s.Require().NoError(err)

	s.Equal(&TileUpdate{Tile: 7, Value: "il", Previous: "ps"}, s.next(ctx, listener).Update)
}

func (s *TileStorageContractSuite) shield(tile uint32, country string, shields int) {
	for range shields {
		_, err := s.storage.Shield(context.Background(), tile, country, 10, PlacementID{})
		s.Require().NoError(err)
	}
}

func (s *TileStorageContractSuite) TestShieldPublishesTheShieldsStanding() {
	s.Require().NoError(s.set(context.Background(), 7, "fr"))
	listener, ctx := s.subscribe(2 * time.Second)

	first, err := s.storage.Shield(ctx, 7, "fr", 10, PlacementID{15: 1})
	s.Require().NoError(err)
	second, err := s.storage.Shield(ctx, 7, "fr", 10, PlacementID{15: 2})
	s.Require().NoError(err)

	s.Equal([]int{1, 2}, []int{first, second}, "each placement answers the shields it left")
	s.Equal(&TileUpdate{Tile: 7, Value: "fr", Previous: "fr", Shields: 1}, s.next(ctx, listener).Update)
	s.Equal(&TileUpdate{Tile: 7, Value: "fr", Previous: "fr", Shields: 2}, s.next(ctx, listener).Update)
	s.Equal(2, s.storage.Shields(7))
}

func (s *TileStorageContractSuite) TestShieldRefusesATileOfAnotherFlagAndAFullOne() {
	ctx := context.Background()
	s.Require().NoError(s.set(ctx, 7, "fr"))

	placed := func(tile uint32, country string, most int) error {
		_, err := s.storage.Shield(ctx, tile, country, most, PlacementID{})
		return err //nolint:wrapcheck // the test reads the storage's own error.
	}

	s.Require().ErrorIs(placed(7, "de", 10), ErrNotYourTile)
	s.Require().ErrorIs(placed(8, "fr", 10), ErrNotYourTile, "an empty tile wears no flag")
	s.Require().NoError(placed(7, "fr", 1))
	s.Require().ErrorIs(placed(7, "fr", 1), ErrTileFull)
	s.Require().ErrorIs(placed(contractMaxIndex+1, "fr", 1), ErrTileOutOfRange)

	s.Equal(1, s.storage.Shields(7))
}

func (s *TileStorageContractSuite) TestAClaimOnAShieldStrikesItAndPublishesWhatIsLeft() {
	s.Require().NoError(s.set(context.Background(), 7, "fr"))
	s.shield(7, "fr", 1)
	listener, ctx := s.subscribe(2 * time.Second)

	s.Equal(Shielded, s.claim(ctx, 7, "de").Outcome)
	s.Equal(Taken, s.claim(ctx, 7, "de").Outcome, "no shield is left to strike")

	s.Equal(&TileUpdate{Tile: 7, Value: "fr", Previous: "fr"}, s.next(ctx, listener).Update, "a strike is no take")
	s.Equal(&TileUpdate{Tile: 7, Value: "de", Previous: "fr", Clicked: true}, s.next(ctx, listener).Update)
	s.Empty(listener)
}

func (s *TileStorageContractSuite) TestAShieldPlacedWhileAClaimDecidesWaitsForItsWrite() {
	ctx := context.Background()
	s.Require().NoError(s.set(ctx, 7, "de"))
	placed := make(chan error, 1)

	s.Require().NoError(s.storage.Claim(ctx, func(tiles Claimable) error {
		tile, err := tiles.Tile(7)
		s.Require().NoError(err)
		go func() {
			_, err := s.storage.Shield(ctx, 7, "de", 10, PlacementID{})
			placed <- err
		}()
		s.Never(func() bool { return len(placed) > 0 }, 100*time.Millisecond, 10*time.Millisecond)

		taken, impact := tile.Claimed("fr", cpsession.NoAccount)
		s.Equal(Taken, impact.Outcome)
		return tiles.Click(ctx, taken)
	}))

	s.ErrorIs(<-placed, ErrNotYourTile, "the placement found the tile taken")
	s.Zero(s.storage.Shields(7))
}

func (s *TileStorageContractSuite) TestEveryChangeOfOwnerSendsTheShieldsHome() {
	ctx := context.Background()
	for tile := uint32(1); tile <= 4; tile++ {
		s.Require().NoError(s.set(ctx, tile, "fr"))
		s.shield(tile, "fr", 3)
	}

	s.Require().NoError(s.click(ctx, 1, "de"))
	_, err := s.storage.Restore(ctx, []Restoration{{Tile: 2, From: "fr", To: "it"}, {Tile: 3, From: "fr", To: "es"}})
	s.Require().NoError(err)
	s.Require().NoError(s.set(ctx, 4, "fr"))

	s.Zero(s.storage.Shields(1))
	s.Zero(s.storage.Shields(2))
	s.Zero(s.storage.Shields(3))
	s.Equal(3, s.storage.Shields(4), "a write that changes no owner keeps them")
}

func (s *TileStorageContractSuite) TestABlastStrikesTheShieldedTilesAndClearsTheRest() {
	ctx := context.Background()
	for tile := uint32(10); tile <= 12; tile++ {
		s.Require().NoError(s.set(ctx, tile, "fr"))
	}
	s.shield(11, "fr", 2)

	blast, err := s.storage.Clear(ctx, Blast{Cleared: []uint32{10, 11, 12}})
	s.Require().NoError(err)

	s.Equal([]uint32{10, 12}, blast.Cleared)
	s.Equal([]uint32{11}, blast.Struck)
	s.Equal([]int{1}, blast.Left, "with the shields each one kept")
	s.Equal([]string{"fr"}, blast.StruckOwners, "and the flag each one kept")
	s.Equal(map[uint32]string{11: "fr"}, s.owners(10, 12))
	s.Equal(1, s.storage.Shields(11))
}

func (s *TileStorageContractSuite) TestAWaveStrikesTheShieldsItsWaterMeetsAndFloodsTheRestInOneBlast() {
	s.own("fr", 10, 11)
	s.own("jp", 13)
	s.shield(10, "fr", 3)
	s.shield(13, "jp", 2)
	listener, ctx := s.subscribe(2 * time.Second)

	blast, err := s.storage.Clear(ctx, Blast{CountryID: "de", Wave: &Wave{
		Reach: 1, Rings: 16, Depth: 4, Cap: 100,
		Coast: []Landfall{{Tile: 10, Arc: 0.1}, {Tile: 11, Arc: 0.2}, {Tile: 12, Arc: 0.3}, {Tile: 13, Arc: 0.9}},
	}})
	s.Require().NoError(err)

	s.Equal([]uint32{11}, blast.Cleared, "a tile nobody held is flooded and not cleared")
	s.Equal([]string{"fr"}, blast.Owners)
	s.Equal([]uint32{10, 13}, blast.Struck, "first reached first")
	s.Equal([]int{0, 1}, blast.Left)
	s.Equal([]string{"fr", "jp"}, blast.StruckOwners)
	s.Equal([]int{3, 1}, []int{blast.Broke(0), blast.Broke(1)}, "4 of power against 3 shields, 1 against 2")
	s.Nil(blast.Wave.Coast)
	reached := make([]uint32, len(blast.Wave.Hits))
	for i, hit := range blast.Wave.Hits {
		reached[i] = hit.Tile
	}
	s.Equal([]uint32{10, 11, 12, 13}, reached)
	s.Equal(map[uint32]string{10: "fr", 13: "jp"}, s.owners(10, 13))
	s.Equal(blast.Wave, s.next(ctx, listener).Blast.Wave)
	s.Empty(listener)
}

func (s *TileStorageContractSuite) TestAWaveRefusesACoastOffTheMap() {
	_, err := s.storage.Clear(context.Background(), Blast{Wave: &Wave{
		Reach: 1, Rings: 16, Depth: 4, Cap: 100, Coast: []Landfall{{Tile: contractMaxIndex + 1, Arc: 0.1}},
	}})
	s.Error(err)
}

func (s *TileStorageContractSuite) TestAStateBatchCarriesTheShieldedTilesInRange() {
	ctx := context.Background()
	for _, tile := range []uint32{5, 20, 30} {
		s.Require().NoError(s.set(ctx, tile, "fr"))
	}
	s.shield(5, "fr", 1)
	s.shield(20, "fr", 3)

	batch, err := s.storage.StateBatchDense(10, 40)
	s.Require().NoError(err)

	want := make([]byte, 31)
	want[10] = 3
	s.Equal(want, batch.Shields)
	s.shield(20, "fr", 1)
	s.Equal(want, batch.Shields, "a later write leaves the snapshot alone")

	empty, err := s.storage.StateBatchDense(21, 40)
	s.Require().NoError(err)
	s.Empty(empty.Shields)
}

func (s *TileStorageContractSuite) own(flag string, tiles ...uint32) {
	for _, tile := range tiles {
		s.Require().NoError(s.set(context.Background(), tile, flag))
	}
}

func (s *TileStorageContractSuite) shieldsOn(tiles ...uint32) []int {
	shields := make([]int, len(tiles))
	for i, tile := range tiles {
		shields[i] = s.storage.Shields(tile)
	}
	return shields
}

func (s *TileStorageContractSuite) TestAWholeProvinceFortifiedGivesEachOfItsTilesAShield() {
	s.own("fr", contractIsland...)
	listener, ctx := s.subscribe(time.Second)

	fortification, err := s.fortify(cpctx.AddAccountToContext(ctx, "ada"), 90_003, "fr", 10)
	s.Require().NoError(err)

	s.Equal(Fortification{
		Province: 1, Asset: "test-provinces", Ground: "l1", Country: "fr", Tile: 90_003, Account: "ada", Tiles: 3,
		Raised: []TileShields{{Tile: 90_001, Shields: 1}, {Tile: 90_002, Shields: 1}, {Tile: 90_003, Shields: 1}},
	}, fortification)
	s.Equal([]int{1, 1, 1}, s.shieldsOn(contractIsland...))
	s.Equal(0, s.storage.Shields(90_004))
	change := s.next(ctx, listener)
	s.Require().NotNil(change.Fortification)
	s.Equal(fortification, *change.Fortification)
}

func (s *TileStorageContractSuite) TestAProvinceIsFortifiedWholeThoughItsLandmassIsNot() {
	s.own("fr", contractIsland...)
	s.own("de", contractCape...)

	fortification, err := s.fortify(context.Background(), 90_002, "fr", 10)

	s.Require().NoError(err)
	s.Equal(3, fortification.Tiles)
	s.Equal([]int{1, 1, 1}, s.shieldsOn(contractIsland...))
	s.Equal(0, s.storage.Shields(contractCape[0]), "another province of the landmass gains nothing")
}

func (s *TileStorageContractSuite) TestEachProvinceOfALandmassIsFortifiedApart() {
	ctx := context.Background()
	s.own("fr", contractIsland...)
	s.own("fr", contractCape...)
	_, err := s.fortify(ctx, 90_001, "fr", 10)
	s.Require().NoError(err)

	fortification, err := s.fortify(ctx, contractCape[0], "fr", 10)

	s.Require().NoError(err)
	s.Equal(ProvinceID(2), fortification.Province)
	s.Equal([]TileShields{{Tile: contractCape[0], Shields: 1}}, fortification.Raised)
	s.Equal([]int{1, 1, 1}, s.shieldsOn(contractIsland...), "the island was fortified once")
}

func (s *TileStorageContractSuite) TestTheFortressesSayWhoFortifiedEachProvinceLast() {
	ctx := context.Background()
	s.Empty(s.storage.Fortresses())

	s.own("fr", contractIsland...)
	_, err := s.fortify(ctx, 90_003, "fr", 10)
	s.Require().NoError(err)
	s.own("dz", contractIslet...)
	_, err = s.storage.Restore(ctx, []Restoration{{Tile: contractIslet[0], From: "dz", To: "de"}})
	s.Require().NoError(err)

	s.Equal(map[ProvinceID]string{1: "fr", 3: "de"}, s.storage.Fortresses())
}

func (s *TileStorageContractSuite) TestAProvinceNotWholeIsNotFortified() {
	s.own("fr", 90_001, 90_002)
	s.own("de", 90_003)

	_, err := s.fortify(context.Background(), 90_002, "fr", 10)

	s.Require().ErrorIs(err, ErrNotWhole)
	s.Equal([]int{0, 0, 0}, s.shieldsOn(contractIsland...))
}

func (s *TileStorageContractSuite) TestATileInNoProvinceIsNeverFortified() {
	s.own("fr", 5)

	_, err := s.fortify(context.Background(), 5, "fr", 10)

	s.Require().ErrorIs(err, ErrNotWhole)
	s.Equal(0, s.storage.Shields(5))
}

func (s *TileStorageContractSuite) TestAFlagCannotFortifyTheSameProvinceTwiceInARow() {
	ctx := context.Background()
	s.own("fr", contractIsland...)
	_, err := s.fortify(ctx, 90_003, "fr", 10)
	s.Require().NoError(err)

	s.own("de", 90_001)
	s.own("fr", 90_001)
	_, err = s.fortify(ctx, 90_001, "fr", 10)

	s.Require().ErrorIs(err, ErrFortifiedAlready)
	s.Equal([]int{0, 1, 1}, s.shieldsOn(contractIsland...))
}

func (s *TileStorageContractSuite) TestAnotherFlagFortifyingAProvinceLetsTheFirstFortifyItAgain() {
	ctx := context.Background()
	s.own("fr", contractIsland...)
	_, err := s.fortify(ctx, 90_003, "fr", 10)
	s.Require().NoError(err)

	s.own("de", contractIsland...)
	_, err = s.fortify(ctx, 90_003, "de", 10)
	s.Require().NoError(err)
	s.own("fr", contractIsland...)
	_, err = s.fortify(ctx, 90_002, "fr", 10)

	s.Require().NoError(err)
	s.Equal([]int{1, 1, 1}, s.shieldsOn(contractIsland...))
}

func (s *TileStorageContractSuite) TestAFortifyStopsAtTheMostATileHolds() {
	ctx := context.Background()
	s.own("fr", contractIsland...)
	s.shield(90_001, "fr", 2)

	fortification, err := s.fortify(ctx, 90_002, "fr", 2)

	s.Require().NoError(err)
	s.Equal([]int{2, 1, 1}, s.shieldsOn(contractIsland...))
	s.Equal([]TileShields{{Tile: 90_002, Shields: 1}, {Tile: 90_003, Shields: 1}}, fortification.Raised)
}

func (s *TileStorageContractSuite) TestABlastBreaksAWholeProvince() {
	ctx := context.Background()
	s.own("fr", contractIsland...)
	_, err := s.storage.Clear(ctx, Blast{Tile: 90_001, CountryID: "de", Cleared: []uint32{90_001}})
	s.Require().NoError(err)

	_, err = s.fortify(ctx, 90_002, "fr", 10)

	s.Require().ErrorIs(err, ErrNotWhole)
}

func (s *TileStorageContractSuite) TestARestoreThatMakesAProvinceWholeLocksItToItsNewHolder() {
	ctx := context.Background()
	s.own("fr", 90_001, 90_002)
	s.own("ps", 90_003)
	_, err := s.storage.Restore(ctx, []Restoration{{Tile: 90_003, From: "ps", To: "fr"}})
	s.Require().NoError(err)

	_, err = s.fortify(ctx, 90_003, "fr", 10)

	s.Require().ErrorIs(err, ErrFortifiedAlready)
}

func (s *TileStorageContractSuite) asAccount() (context.Context, cpsession.AccountID) {
	account := cpsession.AccountID(uuid.New())
	return cpctx.AddAccountToContext(context.Background(), account.String()), account
}

func (s *TileStorageContractSuite) TestAPlayersTakeHoldsTheTileForItsAccount() {
	ana, anaID := s.asAccount()
	bob, bobID := s.asAccount()

	s.Require().NoError(s.click(ana, contractIsland[0], "fr"))
	s.Require().NoError(s.set(ana, contractIsland[1], "fr"))
	s.Require().NoError(s.click(bob, contractIsland[2], "fr"))

	s.ElementsMatch([]Holding{{Account: anaID, Flag: "fr", Tiles: 2}, {Account: bobID, Flag: "fr", Tiles: 1}},
		s.storage.HoldingsOf(1))
	s.Empty(s.storage.HoldingsOf(2))
}

func (s *TileStorageContractSuite) TestAWriteWithNoAccountHoldsTheTileForNobody() {
	s.Require().NoError(s.set(context.Background(), contractIsland[0], "fr"))

	s.Empty(s.storage.HoldingsOf(1))
	s.Equal(map[uint32]string{contractIsland[0]: "fr"}, s.owners(contractIsland[0], contractIsland[0]))
}

func (s *TileStorageContractSuite) TestAClickThatChangesNoOwnerKeepsTheHolder() {
	ana, anaID := s.asAccount()
	bob, _ := s.asAccount()
	s.Require().NoError(s.click(ana, contractIsland[0], "fr"))
	s.shield(contractIsland[0], "fr", 1)

	s.Equal(Unchanged, s.claim(bob, contractIsland[0], "fr").Outcome)
	s.Equal(Shielded, s.claim(bob, contractIsland[0], "de").Outcome)

	s.Equal([]Holding{{Account: anaID, Flag: "fr", Tiles: 1}}, s.storage.HoldingsOf(1))
}

func (s *TileStorageContractSuite) TestATakeForAnotherFlagHoldsTheTileForItsTaker() {
	ana, _ := s.asAccount()
	bob, bobID := s.asAccount()
	s.Require().NoError(s.click(ana, contractIsland[0], "fr"))

	s.Require().NoError(s.click(bob, contractIsland[0], "de"))

	s.Equal([]Holding{{Account: bobID, Flag: "de", Tiles: 1}}, s.storage.HoldingsOf(1))
}

func (s *TileStorageContractSuite) TestAClearAndARestoreLeaveTheirTilesHeldByNobody() {
	ana, anaID := s.asAccount()
	for _, tile := range contractIsland {
		s.Require().NoError(s.click(ana, tile, "fr"))
	}

	_, err := s.storage.Clear(ana, Blast{Tile: contractIsland[0], CountryID: "us", Cleared: []uint32{contractIsland[0]}})
	s.Require().NoError(err)
	_, err = s.storage.Restore(context.Background(), []Restoration{{Tile: contractIsland[1], From: "fr", To: "us"}})
	s.Require().NoError(err)
	s.Equal([]Holding{{Account: anaID, Flag: "fr", Tiles: 1}}, s.storage.HoldingsOf(1))
}

func (s *TileStorageContractSuite) TestAForgottenHolderLeavesItsTilesWearingTheirFlag() {
	ana, anaID := s.asAccount()
	bob, bobID := s.asAccount()
	s.Require().NoError(s.click(ana, contractIsland[0], "fr"))
	s.Require().NoError(s.click(ana, contractIsland[1], "fr"))
	s.Require().NoError(s.click(bob, contractIsland[2], "fr"))

	forgotten, err := s.storage.ForgetHolder(context.Background(), anaID)
	s.Require().NoError(err)

	s.Equal(2, forgotten)
	s.Equal([]Holding{{Account: bobID, Flag: "fr", Tiles: 1}}, s.storage.HoldingsOf(1))
	s.Len(s.owners(contractIsland[0], contractIsland[2]), 3)

	again, err := s.storage.ForgetHolder(context.Background(), anaID)
	s.Require().NoError(err)
	s.Zero(again)
}

func (s *TileStorageContractSuite) TestEveryWriteCountsOneAfterTheVersionTheSubscriptionStartedAt() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	s.T().Cleanup(cancel)
	s.own("fr", 7, 8)
	s.own("dz", 9)

	listener, opening, err := s.storage.Subscribe(ctx)
	s.Require().NoError(err)
	s.NotZero(opening.Epoch)

	s.Require().NoError(s.click(ctx, 7, "de"))
	s.shield(8, "fr", 1)
	s.Require().Equal(Shielded, s.claim(ctx, 8, "de").Outcome)
	_, err = s.storage.Clear(ctx, Blast{Cleared: []uint32{7}})
	s.Require().NoError(err)
	_, err = s.storage.Restore(ctx, []Restoration{{Tile: 9, From: "dz", To: "it"}})
	s.Require().NoError(err)
	_, err = s.storage.Restore(ctx, []Restoration{{Tile: 9, From: "it", To: "dz"}})
	s.Require().NoError(err)
	s.own("fr", contractIsland...)
	_, err = s.fortify(ctx, contractIsland[0], "fr", 10)
	s.Require().NoError(err)

	for seq := opening.Seq + 1; seq <= opening.Seq+10; seq++ {
		s.Equal(MapVersion{Epoch: opening.Epoch, Seq: seq}, s.next(ctx, listener).Version)
	}
	s.Empty(listener)
}

func (s *TileStorageContractSuite) TestAWriteThatChangesNothingCountsNothing() {
	ctx := context.Background()
	s.own("fr", 7)
	before := s.batchVersion()

	s.Require().NoError(s.set(ctx, 7, "fr"))
	s.Equal(Unchanged, s.claim(ctx, 7, "fr").Outcome)
	_, err := s.storage.Restore(ctx, []Restoration{{Tile: 7, From: "dz", To: "it"}})
	s.Require().NoError(err)

	s.Equal(before, s.batchVersion())
}

func (s *TileStorageContractSuite) TestConcurrentWritesReachEverySubscriberInVersionOrder() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	s.T().Cleanup(cancel)

	const writers, writes = 8, 100
	listeners := make([]<-chan Change, 3)
	for i := range listeners {
		listener, _, err := s.storage.Subscribe(ctx)
		s.Require().NoError(err)
		listeners[i] = listener
	}

	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for i := range writes {
				s.NoError(s.set(ctx, uint32(w*writes+i+1), []string{"fr", "de"}[i%2])) //nolint:gosec // a few thousand tiles.
			}
		})
	}
	wg.Wait()

	for _, listener := range listeners {
		last := uint64(0)
		for range writers * writes {
			seq := s.next(ctx, listener).Version.Seq
			s.Require().Greater(seq, last)
			last = seq
		}
	}
}

func (s *TileStorageContractSuite) TestAnEnclosureIsOneChangeAtOneVersionWithEveryTileItWrote() {
	background := context.Background()
	s.Require().NoError(s.set(background, 12, "de"))
	s.shield(12, "de", 2)
	ctx, cancel := context.WithTimeout(background, 2*time.Second)
	s.T().Cleanup(cancel)
	listener, opened, err := s.storage.Subscribe(ctx)
	s.Require().NoError(err)

	shape := Enclosure{Country: "fr", ClosingTile: 9, Wall: []uint32{9, 13}}
	s.Require().NoError(s.storage.Enclose(ctx, shape, func(tiles Claimable) error {
		s.Require().NoError(tiles.Set(ctx, TileSnapshot{ID: 10, Owner: "fr"}.Restore()))
		s.Require().NoError(tiles.Set(ctx, TileSnapshot{ID: 11, Owner: "fr"}.Restore()))
		return tiles.Set(ctx, TileSnapshot{ID: 12, Owner: "de", Shields: 1}.Restore())
	}))

	change := s.next(ctx, listener)
	s.Equal(opened.Seq+1, change.Version.Seq, "the whole enclosure counts one")
	s.Equal(&Enclosure{
		Country: "fr", ClosingTile: 9, Wall: []uint32{9, 13}, Filled: []uint32{10, 11, 12},
		Struck: []TileShields{{Tile: 12, Shields: 1}},
	}, change.Enclosure)
	s.Equal(map[uint32]string{10: "fr", 11: "fr", 12: "de"}, s.owners(10, 12))
	s.Empty(listener, "no tile update besides it")
}

func (s *TileStorageContractSuite) TestAnEnclosureThatChangesNothingPublishesNothing() {
	s.Require().NoError(s.set(context.Background(), 10, "fr"))
	listener, ctx := s.subscribe(200 * time.Millisecond)

	s.Require().NoError(s.storage.Enclose(context.Background(), Enclosure{Country: "fr"}, func(tiles Claimable) error {
		return tiles.Set(context.Background(), TileSnapshot{ID: 10, Owner: "fr"}.Restore())
	}))

	select {
	case <-ctx.Done():
	case change, open := <-listener:
		if open {
			s.T().Errorf("unexpected change %v", change)
		}
	}
}

func (s *TileStorageContractSuite) TestAnEnclosureThatFailsPublishesTheTilesItWrote() {
	listener, ctx := s.subscribe(2 * time.Second)

	err := s.storage.Enclose(ctx, Enclosure{Country: "fr"}, func(tiles Claimable) error {
		s.Require().NoError(tiles.Set(ctx, TileSnapshot{ID: 10, Owner: "fr"}.Restore()))
		return tiles.Set(ctx, TileSnapshot{ID: contractMaxIndex + 1, Owner: "fr"}.Restore())
	})

	s.Require().Error(err)
	s.Equal([]uint32{10}, s.next(ctx, listener).Enclosure.Filled)
	s.Equal(map[uint32]string{10: "fr"}, s.owners(10, 10))
}

func (s *TileStorageContractSuite) TestAnEnclosureIsFollowedByTheFortifiesItEarned() {
	listener, ctx := s.subscribe(2 * time.Second)

	s.Require().NoError(s.storage.Enclose(ctx, Enclosure{Country: "fr"}, func(tiles Claimable) error {
		for _, tile := range contractIsland {
			s.Require().NoError(tiles.Set(ctx, TileSnapshot{ID: tile, Owner: "fr"}.Restore()))
		}
		_, err := tiles.Fortify(ctx, contractIsland[2], "fr", 10)
		s.Require().NoError(err)
		return nil
	}))

	enclosure := s.next(ctx, listener)
	s.Equal(contractIsland, enclosure.Enclosure.Filled)
	fortified := s.next(ctx, listener)
	s.Require().NotNil(fortified.Fortification)
	s.Greater(fortified.Version.Seq, enclosure.Version.Seq)
	s.Equal(1, s.storage.Shields(contractIsland[0]))
}

func (s *TileStorageContractSuite) TestAStateBatchIsAtTheVersionOfTheLastWriteItHolds() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	s.T().Cleanup(cancel)
	listener, _, err := s.storage.Subscribe(ctx)
	s.Require().NoError(err)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for tile := uint32(1); tile <= 900; tile++ {
			select {
			case <-stop:
				return
			default:
				s.NoError(s.set(ctx, tile, []string{"fr", "de"}[tile%2]))
			}
		}
	})

	batches := make([]DenseBatch, 0, 50)
	for range 50 {
		batch, err := s.storage.StateBatchDense(1, 1_000)
		s.Require().NoError(err)
		batches = append(batches, batch)
	}
	close(stop)
	wg.Wait()

	owners := map[uint32]string{}
	at := map[uint64]map[uint32]string{}
	for len(listener) > 0 {
		change := <-listener
		owners[change.Update.Tile] = change.Update.Value
		at[change.Version.Seq] = maps.Clone(owners)
	}
	for _, batch := range batches {
		expected, ok := at[batch.Version.Seq]
		if !ok {
			continue
		}
		for tile, owner := range expected {
			s.Equal(owner, batch.Codes[binary.LittleEndian.Uint16(batch.Tiles[(tile-1)*2:])], "tile %d at %d", tile, batch.Version.Seq)
		}
	}
}

func (s *TileStorageContractSuite) batchVersion() MapVersion {
	batch, err := s.storage.StateBatchDense(1, 1)
	s.Require().NoError(err)
	return batch.Version
}

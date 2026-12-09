package drop_bomb_usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/drop_bomb_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/fish"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type stubMap struct {
	nearest uint32
	arc     float64
	centre  clicks.Vec3
	radius  float64
}

func (s *stubMap) Nearest(clicks.Vec3) (uint32, float64) { return s.nearest, s.arc }

func (s *stubMap) Position(uint32) (clicks.Vec3, bool) { return clicks.Vec3{Y: 1}, true }

func (s *stubMap) Within(centre clicks.Vec3, radius float64) []uint32 {
	s.centre, s.radius = centre, radius
	return []uint32{9, 10, 11}
}

func (s *stubMap) Sea(clicks.Vec3, uint32, float64) clicks.Sea { return clicks.Sea{} }

type stubClearer struct{ cleared []clicks.Blast }

func (s *stubClearer) Clear(_ context.Context, blast clicks.Blast) (clicks.Blast, error) {
	s.cleared = append(s.cleared, blast)
	return blast, nil
}

type countries struct{}

func (countries) Playable(_ context.Context, country string) (bool, error) {
	return country == "fr" || country == "bs", nil
}

var inForce = func() func() charges.Rules {
	rules := charges.TestRules()
	rules.Bomb.Rings = 6
	return func() charges.Rules { return rules }
}()

var rules = charges.NewBombing(inForce, clicks.Spacing(0.005), fish.Even(1))

// The caller plays for "fr", whatever flag the page asked, unless it holds no allegiance that can be read.
type block struct {
	err    error
	unread bool
}

func (b *block) Played(_ context.Context, _ clicks.Payer, asked string) (string, error) {
	if b.err != nil {
		return "", b.err
	}
	if b.unread {
		return asked, allegiances.ErrUnread
	}
	return "fr", nil
}

type parts struct {
	bombs   *charges.MemoryStore
	geo     *stubMap
	clearer *stubClearer
	block   *block
}

func setup(held int, arc float64) (*drop_bomb_usecase.UseCase, parts) {
	p := parts{
		bombs:   charges.NewMemoryStore(),
		geo:     &stubMap{nearest: 10, arc: arc},
		clearer: &stubClearer{},
		block:   &block{},
	}

	p.bombs.Keep(bomber, charges.Held{Bombs: held})

	return drop_bomb_usecase.New(charges.NewCharges(p.bombs, inForce), p.geo, p.clearer, countries{}, rules, p.block), p
}

const bomber charges.Holder = "a-guest"

func dropping(t *testing.T) context.Context {
	t.Helper()

	return cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "1.2.3.4"), string(bomber))
}

func TestABombOnLandClearsACircleAroundTheTileHit(t *testing.T) {
	useCase, p := setup(1, 0.001)

	blast, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 2}, CountryID: "fr"})
	require.NoError(t, err)

	assert.Equal(t, uint32(10), blast.Tile)
	assert.Equal(t, []uint32{9, 10, 11}, blast.Cleared)
	assert.Equal(t, clicks.Vec3{Y: 1}, p.geo.centre, "the circle is centred on the tile hit, not the raw aim")
	assert.InDelta(t, 0.03, p.geo.radius, 1e-9)
	assert.InDelta(t, 0.03, blast.Radius, 1e-9)
	assert.Equal(t, clicks.Vec3{Y: 1}, blast.Point, "drawn at the tile's centre")
	assert.Equal(t, charges.Held{}, p.bombs.Kept(bomber))
}

func TestADropSpendsOneBombOfSeveral(t *testing.T) {
	useCase, p := setup(3, 0.001)

	_, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 2}, CountryID: "fr"})
	require.NoError(t, err)

	assert.Equal(t, charges.Held{Bombs: 2}, p.bombs.Kept(bomber), "the others wait for their moment")
}

func TestACallerWithNoAccountHasNoBomb(t *testing.T) {
	useCase, p := setup(1, 0.001)

	_, err := useCase.Execute(cpctx.AddIPToContext(t.Context(), "1.2.3.4"), drop_bomb_usecase.In{Target: clicks.Vec3{X: 2}, CountryID: "fr"})
	require.ErrorIs(t, err, drop_bomb_usecase.ErrNoBomb, "a caller with no account holds no bomb")

	assert.Equal(t, charges.Held{Bombs: 1}, p.bombs.Kept(bomber))
}

func TestABombInTheSeaIsSpentAndClearsNothing(t *testing.T) {
	useCase, p := setup(1, 0.2)

	blast, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 2}, CountryID: "fr"})
	require.NoError(t, err)

	assert.Zero(t, blast.Tile)
	assert.Empty(t, blast.Cleared)
	assert.Equal(t, clicks.Vec3{X: 1}, blast.Point, "drawn where it was aimed, on the unit sphere")
	assert.Len(t, p.clearer.cleared, 1, "a splash is still announced")
	assert.Equal(t, charges.Held{}, p.bombs.Kept(bomber), "the bomb is gone")
}

func TestNoBombNoBlast(t *testing.T) {
	useCase, p := setup(0, 0.001)

	_, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 1}, CountryID: "fr"})

	require.ErrorIs(t, err, drop_bomb_usecase.ErrNoBomb)
	assert.Empty(t, p.clearer.cleared)
}

func TestAMalformedDropDoesNotCostTheBomb(t *testing.T) {
	useCase, p := setup(1, 0.001)
	p.block.unread = true

	_, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 1}, CountryID: "xx"})
	require.ErrorIs(t, err, clicks.ErrUnknownCountry)

	p.geo.nearest = 0
	_, err = useCase.Execute(dropping(t), drop_bomb_usecase.In{CountryID: "fr"})
	require.ErrorIs(t, err, clicks.ErrTileOutOfRange)

	assert.Equal(t, charges.Held{Bombs: 1}, p.bombs.Kept(bomber), "a malformed drop is refused before the bomb is touched")
}

func TestAStoreThatFailsFailsTheDropWithoutSayingThereIsNoBomb(t *testing.T) {
	useCase, p := setup(1, 0.001)
	down := errors.New("postgres is down")
	p.bombs.FailWith(down)

	_, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 1}, CountryID: "fr"})

	require.ErrorIs(t, err, down)
	assert.NotErrorIs(t, err, drop_bomb_usecase.ErrNoBomb)
	assert.Empty(t, p.clearer.cleared)
}

func TestWhileBombsAreOffADropIsRefusedAndTheBombStaysHeld(t *testing.T) {
	off := charges.TestRules()
	off.Bomb.Rings, off.Bomb.Off = 6, true
	offRules := func() charges.Rules { return off }
	bombs := charges.NewMemoryStore()
	bombs.Keep(bomber, charges.Held{Bombs: 1})
	clearer := &stubClearer{}
	useCase := drop_bomb_usecase.New(charges.NewCharges(bombs, offRules), &stubMap{nearest: 10, arc: 0.001}, clearer,
		countries{}, charges.NewBombing(offRules, clicks.Spacing(0.005), fish.Even(1)), &block{})

	_, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 2}, CountryID: "xx"})

	require.ErrorIs(t, err, charges.ErrBombsOff, "refused before anything else, a malformed drop too")
	assert.Equal(t, charges.Held{Bombs: 1}, bombs.Kept(bomber), "the bomb stays held")
	assert.Empty(t, clearer.cleared)
}

func TestADropOfAnAccountWhoseOfferWaitsIsRefusedAndKeepsItsBomb(t *testing.T) {
	useCase, p := setup(1, 0.001)
	waits := errors.New("an offer waits")
	p.block.err = waits

	_, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 1}, CountryID: "fr"})

	require.ErrorIs(t, err, waits)
	assert.Equal(t, charges.Held{Bombs: 1}, p.bombs.Kept(bomber))
	assert.Empty(t, p.clearer.cleared)
}

func TestADropForAStaleFlagBlastsForTheFlagTheCallerPlaysFor(t *testing.T) {
	useCase, _ := setup(1, 0.001)

	blast, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 1}, CountryID: "bs"})

	require.NoError(t, err)
	assert.Equal(t, "fr", blast.CountryID, "a page that holds a stale flag bombs for the one the account plays for")
}

func TestADropWhoseAllegianceCannotBeReadStillLands(t *testing.T) {
	useCase, p := setup(1, 0.001)
	p.block.unread = true

	_, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 1}, CountryID: "fr"})

	require.NoError(t, err, "as a click: a failed read refuses nobody")
	assert.Len(t, p.clearer.cleared, 1)
}

func TestABlastNamesTheAccountThatDroppedIt(t *testing.T) {
	useCase, _ := setup(1, 0.001)

	blast, err := useCase.Execute(dropping(t), drop_bomb_usecase.In{Target: clicks.Vec3{X: 2}, CountryID: "fr"})
	require.NoError(t, err)

	assert.Equal(t, string(bomber), blast.By)
}

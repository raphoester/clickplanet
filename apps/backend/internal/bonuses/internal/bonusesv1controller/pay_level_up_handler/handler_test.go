package pay_level_up_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonuses"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonuses/usecases/pay_level_up_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/pay_level_up_handler"
)

type useCase struct {
	paid []bonuses.LevelUp
}

func (u *useCase) Execute(_ context.Context, levelUp bonuses.LevelUp) error {
	u.paid = append(u.paid, levelUp)
	return nil
}

const (
	ada   = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	grant = "6a1f3c2e-8d4b-4f7a-9e21-5b3c7d9e0f11"
)

func levelUp() *bonusesv1.PayLevelUpRequest {
	return &bonusesv1.PayLevelUpRequest{
		GrantId: grant, AccountId: ada, Level: 5,
		Unlocked: []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS, planetv1.BonusKind_BONUS_KIND_BOMB},
	}
}

func TestALevelUpIsReadInPlanetsWordsUnderProgressionsGrant(t *testing.T) {
	payer := &useCase{}

	_, err := pay_level_up_handler.New(payer).PayLevelUp(t.Context(), connect.NewRequest(levelUp()))

	require.NoError(t, err)
	assert.Equal(t, []bonuses.LevelUp{{
		Account: ada, Grant: bonuses.GrantID(uuid.MustParse(grant)),
		Unlocked: bonuses.Unlocked{bonuses.KindEncloseClicks, bonuses.KindBomb},
	}}, payer.paid)
}

func TestALevelUpCalledTwiceIsFilledOnce(t *testing.T) {
	wallet := bonuses.NewFakeWallet()
	wallet.Size(bonuses.KindEncloseClicks, 3)
	handler := pay_level_up_handler.New(pay_level_up_usecase.New(wallet, bonuses.TestGated))

	_, err := handler.PayLevelUp(t.Context(), connect.NewRequest(levelUp()))
	require.NoError(t, err)
	assert.Equal(t, 3, wallet.Kept(ada).Enclosures)
	wallet.Keep(ada, bonuses.Hand{})
	_, err = handler.PayLevelUp(t.Context(), connect.NewRequest(levelUp()))
	require.NoError(t, err)

	assert.Len(t, wallet.Fills(), 2)
	assert.Equal(t, bonuses.Hand{}, wallet.Kept(ada), "planet keeps the grant for good")
}

func TestWhatDoesNotReadIsInvalidEachTime(t *testing.T) {
	for name, change := range map[string]func(*bonusesv1.PayLevelUpRequest){
		"no account": func(r *bonusesv1.PayLevelUpRequest) { r.AccountId = "" },
		"no grant":   func(r *bonusesv1.PayLevelUpRequest) { r.GrantId = "" },
		"a kind the bonuses never draw": func(r *bonusesv1.PayLevelUpRequest) {
			r.Unlocked = []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_UNSPECIFIED}
		},
	} {
		req := levelUp()
		change(req)
		payer := &useCase{}

		for range 2 {
			_, err := pay_level_up_handler.New(payer).PayLevelUp(t.Context(), connect.NewRequest(req))
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
		}
		assert.Empty(t, payer.paid, name)
	}
}

package create_clash_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/create_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/create_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type recorder struct {
	request create_clash_usecase.Request
}

func (r *recorder) Execute(_ context.Context, in create_clash_usecase.Request) (clash.ID, error) {
	r.request = in
	return clash.NewID(), nil
}

func TestTheOrganiserChoosesWhetherTheOpeningBetIsFixed(t *testing.T) {
	account := clash.AccountID{15: 1}
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), account.String()))
	calls := &recorder{}
	handler := create_clash_handler.New(calls)
	for _, fixed := range []bool{true, false} {
		_, err := handler.CreateClash(ctx, connect.NewRequest(&clashesv1.CreateClashRequest{
			ProvinceId: 7, Game: minigamesv1.Game_GAME_LOOP, TeamSize: 2, Count: 3, FixedBuyIn: fixed,
		}))
		require.NoError(t, err)
		assert.Equal(t, create_clash_usecase.Request{
			Organiser: account, Province: 7, Game: clash.GameLoop, TeamSize: 2, Count: 3, FixedBuyIn: fixed,
		}, calls.request)
	}
}

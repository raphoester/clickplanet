package e2e_test

import (
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
)

// The buyer started checkout just before midnight. The credit arrived today,
// after the original deadline. A real take must not erase the loss on return.
func (s *testSuite) TestStreakRepairAfterCheckoutAndAnotherTake() {
	t := s.T()
	ctx := t.Context()
	p := s.game.newPlayer(t)
	p.link("streak-repair")
	account := p.account()
	lostOn := time.Now().UTC().AddDate(0, 0, -1).Format(time.DateOnly)
	_, err := s.game.schema(t, "progression").On(ctx).ExecContext(ctx, `
		INSERT INTO stats(account_id, tiles_taken, days_played, streak_current, streak_best, streak_last_day)
		VALUES($1, 45, 37, 12, 21, $2::date-2)`, account, lostOn)
	require.NoError(t, err)
	p.click(6118, "pt")
	require.Eventually(t, func() bool { return p.ownStats().GetStreakCurrent() == 1 }, 5*time.Second, 50*time.Millisecond)

	_, err = s.game.schema(t, "shop").On(ctx).ExecContext(ctx, `WITH funded AS (
		INSERT INTO wallet_orders (id,account_id,request_id,kind,sku,quantity,cents,agreed_at,check_at,state,
			session_id,intent,paid_at,credited_at,repair_day)
		VALUES(gen_random_uuid(),$1,gen_random_uuid(),'topup','repair',15,60,($2::text::date+time '23:59') AT TIME ZONE 'UTC',
			'infinity','paid','cs_repair','pi_repair',now(),now(),$2) RETURNING *
	) INSERT INTO wallet_entries(account_id,order_id,reason,delta,recorded_at)
	SELECT account_id,id,'credit',quantity,now() FROM funded`, account, lostOn)
	require.NoError(t, err)
	client := shopv1connect.NewWalletServiceClient(http.DefaultClient, s.game.baseURL)
	read := connect.NewRequest(&shopv1.GetMyStreakRepairRequest{})
	p.send(read.Header())
	offer, err := client.GetMyStreakRepair(ctx, read)
	require.NoError(t, err)
	require.Equal(t, lostOn, offer.Msg.GetLostOn())
	require.EqualValues(t, 12, offer.Msg.GetDays())
	spend := connect.NewRequest(&shopv1.SpendShekelsRequest{
		OperationId: uuid.NewString(), Sku: "repair", RepairDay: lostOn, ExpectedShekels: 15, StartsNow: true,
	})
	p.send(spend.Header())
	receipt, err := client.SpendShekels(ctx, spend)
	require.NoError(t, err)
	require.Equal(t, shopv1.WalletState_WALLET_STATE_DELIVERED, receipt.Msg.GetState())
	require.Equal(t, lostOn, receipt.Msg.GetRepairDay())
	require.Zero(t, receipt.Msg.GetBalance())
	require.EqualValues(t, 15, p.ownStats().GetStreakCurrent())
	after, err := client.GetMyStreakRepair(ctx, read)
	require.NoError(t, err)
	require.Empty(t, after.Msg.GetLostOn())
}

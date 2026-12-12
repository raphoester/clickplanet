package receive_notice_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/usecases/receive_notice_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type receiver struct {
	orders    []wallet.Notice
	reversals []wallet.Reversal
	legacy    []notices.Kind
	matched   bool
}

func (r *receiver) Confirm(_ context.Context, n wallet.Notice) error {
	r.orders = append(r.orders, n)
	return nil
}

func (r *receiver) Reverse(_ context.Context, reversal wallet.Reversal) (bool, error) {
	r.reversals = append(r.reversals, reversal)
	return r.matched, nil
}

func (r *receiver) Execute(_ context.Context, n notices.Notice) error {
	r.legacy = append(r.legacy, n.Kind)
	return nil
}

func TestWalletReversalsReachTheLegacyReceiverOnlyWhenAnOlderOrderCouldMatch(t *testing.T) {
	r := new(receiver)
	u := receive_notice_usecase.WithWallet{Wallet: r, Next: r}
	test := false
	reversal := wallet.Reversal{Intent: "pi_1", Cents: 75, At: time.Now()}
	n := notices.Notice{Kind: notices.TopUpRefund, LiveMode: &test, Reversal: reversal}
	require.NoError(t, u.Execute(t.Context(), n))
	require.Equal(t, []wallet.Reversal{reversal}, r.reversals)
	require.Empty(t, r.legacy, "an early wallet refund never revokes flag time")
	n.Kind = notices.TakenBack
	n.Reversal.Cents = 0
	require.NoError(t, u.Execute(t.Context(), n))
	require.Equal(t, []notices.Kind{notices.TakenBack}, r.legacy, "an unmatched lost dispute may belong to a prior sale")
	r.matched = true
	require.NoError(t, u.Execute(t.Context(), n))
	require.Len(t, r.legacy, 1, "a known top-up does not also belong to a prior sale")
	require.Len(t, r.reversals, 3)
	for _, kind := range []notices.Kind{notices.Renewal, notices.Paid, notices.Cosmetic, notices.TakenBack} {
		require.NoError(t, u.Execute(t.Context(), notices.Notice{Kind: kind}))
	}
	require.Len(t, r.reversals, 3)
	require.Len(t, r.legacy, 5)
}

func TestOnlyTestModeCanConfirmOrReverseATopUp(t *testing.T) {
	r := new(receiver)
	u := receive_notice_usecase.WithWallet{Wallet: r, Next: r}
	live := true
	order := wallet.Notice{Order: "order", Session: "cs_test"}
	for _, mode := range []*bool{nil, &live} {
		require.ErrorIs(t, u.Execute(t.Context(), notices.Notice{Kind: notices.TopUp, TopUp: order, LiveMode: mode}), notices.ErrInvalidNote)
		require.ErrorIs(t, u.Execute(t.Context(), notices.Notice{Kind: notices.TopUpRefund, Reversal: wallet.Reversal{Intent: "pi_1"}, LiveMode: mode}), notices.ErrInvalidNote)
	}
	require.Empty(t, r.orders)
	require.Empty(t, r.reversals)
	live = false
	require.NoError(t, u.Execute(t.Context(), notices.Notice{Kind: notices.TopUp, TopUp: order, LiveMode: &live}))
	require.Equal(t, []wallet.Notice{order}, r.orders)
	require.Empty(t, r.legacy)
}

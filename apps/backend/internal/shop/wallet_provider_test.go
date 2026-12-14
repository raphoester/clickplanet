package shop

import (
	"testing"

	"github.com/stretchr/testify/assert"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/walletmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func TestEveryPaymentMethodHasOneWireValue(t *testing.T) {
	for wire, want := range map[shopv1.WalletPaymentMethod]wallet.Method{
		shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD:         wallet.Card,
		shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PAYSAFECARD:  wallet.Paysafecard,
		shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PHONE_CREDIT: wallet.PhoneCredit,
		shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_EPIN:         wallet.Epin,
	} {
		got, ok := walletmessage.Method(wire)
		assert.True(t, ok)
		assert.Equal(t, want, got)
		assert.Equal(t, wire, walletmessage.MethodProto(got))
	}
	old, ok := walletmessage.Method(shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_UNSPECIFIED)
	assert.True(t, ok)
	assert.Equal(t, wallet.Card, old)
	_, ok = walletmessage.Method(99)
	assert.False(t, ok)
}

package shop

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func xsollaConfig() Config {
	c := walletConfig()
	c.Wallet.Xsolla = XsollaConfig{
		Enabled: true, ProjectID: 42, APIKey: "test-key", WebhookSecret: "test-secret",
		Items: []XsollaItem{{Shekels: 50, SKU: "cp_shekel_50"}, {Shekels: 125, SKU: "cp_shekel_125"}},
		Methods: []XsollaMethod{
			{Method: "paysafecard", PaymentMethodID: 57, Countries: []string{"PL", "DE"}, Packs: []uint32{50, 125}},
			{Method: "phone_credit", PaymentMethodID: 1738, Countries: []string{"DE"}, Packs: []uint32{50}},
		},
	}
	return c
}

func TestXsollaIsOffWithoutCredentials(t *testing.T) {
	gateway, routes, err := walletConfig().xsollaGateway()

	require.NoError(t, err)
	assert.Nil(t, gateway)
	assert.Empty(t, routes.Methods(wallet.Quote{Quantity: 50, Cents: 200}, "DE"))
}

func TestXsollaRoutesComeFromTheConfig(t *testing.T) {
	c := xsollaConfig()
	require.NoError(t, c.Validate())

	gateway, routes, err := c.xsollaGateway()

	require.NoError(t, err)
	assert.NotNil(t, gateway)
	assert.Equal(t, []wallet.Method{wallet.Paysafecard, wallet.PhoneCredit}, routes.Methods(wallet.Quote{Quantity: 50, Cents: 200}, "DE"))
	assert.Equal(t, []wallet.Method{wallet.Paysafecard}, routes.Methods(wallet.Quote{Quantity: 125, Cents: 400}, "PL"))
}

func TestXsollaSwitchedOffKeepsTheGatewayForEarlierOrders(t *testing.T) {
	c := xsollaConfig()
	c.Wallet.Xsolla.Enabled = false
	require.NoError(t, c.Validate())

	gateway, _, err := c.xsollaGateway()

	require.NoError(t, err)
	assert.NotNil(t, gateway)
}

func TestXsollaRefusesABadConfig(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"no wallet":            func(c *Config) { c.Wallet.Enabled = false },
		"no key":               func(c *Config) { c.Wallet.Xsolla.APIKey = "" },
		"no secret":            func(c *Config) { c.Wallet.Xsolla.WebhookSecret = "" },
		"no project":           func(c *Config) { c.Wallet.Xsolla.ProjectID = 0 },
		"two items for a pack": func(c *Config) { c.Wallet.Xsolla.Items[1].Shekels = 50 },
		"same SKU twice":       func(c *Config) { c.Wallet.Xsolla.Items[1].SKU = "cp_shekel_50" },
		"a pack without item":  func(c *Config) { c.Wallet.Xsolla.Methods[1].Packs = []uint32{350} },
		"the largest pack":     func(c *Config) { c.Wallet.Xsolla.Items[1].Shekels = 3000 },
		"card":                 func(c *Config) { c.Wallet.Xsolla.Methods[0].Method = "" },
		"unknown method":       func(c *Config) { c.Wallet.Xsolla.Methods[0].Method = "bank" },
		"one method twice":     func(c *Config) { c.Wallet.Xsolla.Methods[1].Method = "paysafecard" },
		"lower-case country":   func(c *Config) { c.Wallet.Xsolla.Methods[0].Countries = []string{"de"} },
		"method id zero":       func(c *Config) { c.Wallet.Xsolla.Methods[0].PaymentMethodID = 0 },
		"same method id":       func(c *Config) { c.Wallet.Xsolla.Methods[1].PaymentMethodID = 57 },
	} {
		t.Run(name, func(t *testing.T) {
			c := xsollaConfig()
			c.Wallet.Xsolla.Items = append([]XsollaItem(nil), c.Wallet.Xsolla.Items...)
			c.Wallet.Xsolla.Methods = append([]XsollaMethod(nil), c.Wallet.Xsolla.Methods...)
			change(&c)
			assert.ErrorContains(t, c.Validate(), "shop.wallet.xsolla")
		})
	}
}

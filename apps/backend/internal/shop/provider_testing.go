//go:build testing

package shop

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

type FakeProvider struct {
	stripe_gateway.Off
	expired   sync.Map
	cancelled sync.Map
	refunds   atomic.Bool
}

func NewModuleWithFakeProvider(config Config) (cpbootstrap.Module, *FakeProvider) {
	fake := &FakeProvider{}
	return newModule(config, func(Config) (gateway, error) { return fake, nil }), fake
}

func (f *FakeProvider) Expire(_ context.Context, id checkouts.SessionID) error {
	f.expired.Store(id.String(), true)
	return nil
}

func (f *FakeProvider) Cancel(_ context.Context, id renewals.SubscriptionID) error {
	f.cancelled.Store(id.String(), true)
	return nil
}

func (f *FakeProvider) Refund(context.Context, payments.IntentID) error {
	f.refunds.Store(true)
	return nil
}

func (f *FakeProvider) Expired(id string) bool {
	_, ok := f.expired.Load(id)
	return ok
}

func (f *FakeProvider) Cancelled(id string) bool {
	_, ok := f.cancelled.Load(id)
	return ok
}

func (f *FakeProvider) Refunded() bool {
	return f.refunds.Load()
}

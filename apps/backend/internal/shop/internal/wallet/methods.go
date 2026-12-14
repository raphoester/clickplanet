package wallet

import (
	"errors"
	"fmt"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Method is the buyer's way to pay. Its zero value keeps the Stripe card route of earlier orders.
type Method string

const (
	Card        Method = ""
	Paysafecard Method = "paysafecard"
	PhoneCredit Method = "phone_credit"
	Epin        Method = "epin"
)

type Provider string

const (
	Stripe Provider = "stripe"
	Xsolla Provider = "xsolla"
)

func (m Method) Provider() Provider {
	switch m {
	case Card:
		return Stripe
	case Paysafecard, PhoneCredit, Epin:
		return Xsolla
	default:
		return ""
	}
}

func (m Method) Known() bool { return m.Provider() != "" }

// Country is the buyer's ISO 3166-1 alpha-2 code in upper case, as Cloudflare sees the request.
// The empty value means unknown, and an unknown country pays by card only.
type Country string

func CountryOf(code string) Country {
	if len(code) != 2 || code == "XX" || code == "T1" {
		return ""
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return ""
		}
	}
	return Country(code)
}

func (c Country) Known() bool { return c != "" && CountryOf(string(c)) == c }

// Route is one card-free method, the countries that see it and the packs it sells.
type Route struct {
	Method    Method
	Countries []Country
	Packs     []uint32
}

// Routes is the operator's choice of card-free methods. No route leaves every buyer on cards.
type Routes struct {
	routes []Route
}

var ErrRoute = errors.New("invalid card-free route")

// The largest pack stays on cards, and a card-free route sells only fixed packs.
const maxCardFreeCents = 2400

func NewRoutes(routes []Route) (Routes, error) {
	seen := cpcolls.NewSet[Method]()
	for _, route := range routes {
		if route.Method.Provider() != Xsolla || seen.Contains(route.Method) {
			return Routes{}, fmt.Errorf("%w: method %q", ErrRoute, route.Method)
		}
		seen.Add(route.Method)
		for _, country := range route.Countries {
			if !country.Known() {
				return Routes{}, fmt.Errorf("%w: country %q", ErrRoute, country)
			}
		}
		for _, quantity := range route.Packs {
			if !slices.ContainsFunc(CardFreePacks(), func(q Quote) bool { return q.Quantity == quantity }) {
				return Routes{}, fmt.Errorf("%w: pack %d", ErrRoute, quantity)
			}
		}
	}
	return Routes{routes: slices.Clone(routes)}, nil
}

func CardFreePacks() []Quote {
	return slices.DeleteFunc(Packs(), func(q Quote) bool { return q.Cents > maxCardFreeCents })
}

// Methods lists the card-free methods for one pack and country, in the operator's order.
func (r Routes) Methods(q Quote, c Country) []Method {
	if !c.Known() || !slices.Contains(CardFreePacks(), q) {
		return nil
	}
	var methods []Method
	for _, route := range r.routes {
		if slices.Contains(route.Countries, c) && slices.Contains(route.Packs, q.Quantity) {
			methods = append(methods, route.Method)
		}
	}
	return methods
}

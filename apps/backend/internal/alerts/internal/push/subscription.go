package push

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/language"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
)

type SubscriptionID uuid.UUID

type AccountID = links.AccountID

// The push service's address for one browser: a capability, whoever holds it may send to that browser.
type Endpoint string

// The browser's keys, base64url: p256dh, its public key on P-256, and auth, the secret both sides mix in.
type Keys struct {
	P256dh string
	Auth   string
}

type Device string

const (
	DeviceAndroid Device = "android"
	DeviceIPhone  Device = "iphone"
	DeviceDesktop Device = "desktop"
	DeviceOther   Device = "other"
)

func (d Device) known() bool {
	switch d {
	case DeviceAndroid, DeviceIPhone, DeviceDesktop, DeviceOther:
		return true
	default:
		return false
	}
}

// A BCP 47 tag, canonical: the page's language when the browser subscribed.
type Language string

var (
	ErrInvalidSubscription = errors.New("the push subscription is invalid")
	ErrNoSubscription      = errors.New("no push subscription has this endpoint")
)

// The push services the browsers use: the server posts to no other host, so an endpoint is never a way to make it
// call an address of the caller's choice.
var pushHosts = []string{
	"fcm.googleapis.com",                // Chrome, Edge on Android, Samsung Internet, Opera
	"updates.push.services.mozilla.com", // Firefox
	"web.push.apple.com",                // Safari, and every browser on an iPhone
}

// Edge on Windows: wns2-<region>.notify.windows.com.
const windowsPushHosts = ".notify.windows.com"

const (
	maxEndpoint = 2048
	maxLanguage = 35
	p256dhBytes = 65
	authBytes   = 16
)

func validEndpoint(endpoint Endpoint) error {
	if len(endpoint) > maxEndpoint {
		return fmt.Errorf("%w: an endpoint of %d bytes", ErrInvalidSubscription, len(endpoint))
	}
	parsed, err := url.Parse(string(endpoint))
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" {
		return fmt.Errorf("%w: the endpoint is no https address", ErrInvalidSubscription)
	}
	host := parsed.Hostname()
	for _, known := range pushHosts {
		if host == known {
			return nil
		}
	}
	if strings.HasSuffix(host, windowsPushHosts) {
		return nil
	}
	return fmt.Errorf("%w: %q is no push service", ErrInvalidSubscription, host)
}

func validKey(key string, size int) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(key, "="))
	return err == nil && len(decoded) == size
}

func LanguageOf(tag string) (Language, error) {
	if len(tag) > maxLanguage {
		return "", fmt.Errorf("%w: a language of %d bytes", ErrInvalidSubscription, len(tag))
	}
	parsed, err := language.Parse(tag)
	if err != nil {
		return "", fmt.Errorf("%w: %q is no language", ErrInvalidSubscription, tag)
	}
	return Language(parsed.String()), nil
}

// One browser that wants its account's flag's attacks: the flag follows the account's pledge. No flag: the account
// never pledged one, or plays for a sold flag the alerts never heard, which no attack names.
type Subscription struct {
	id        SubscriptionID
	account   AccountID
	endpoint  Endpoint
	keys      Keys
	device    Device
	flag      nations.Flag
	language  Language
	createdAt time.Time
}

type Browser struct {
	Endpoint Endpoint
	Keys     Keys
	Device   Device
	Language Language
}

func Subscribe(id SubscriptionID, account AccountID, browser Browser, flag nations.Flag, now time.Time) (Subscription, error) {
	return SubscriptionSnapshot{
		ID: id, Account: account, Endpoint: browser.Endpoint, Keys: browser.Keys, Device: browser.Device, Flag: flag,
		Language: browser.Language, CreatedAt: now,
	}.Restore()
}

// The same browser subscribed again, maybe from another account: it moves to that account and takes its new keys.
func (s Subscription) Renewed(account AccountID, browser Browser, flag nations.Flag, now time.Time) (Subscription, error) {
	if browser.Endpoint != s.endpoint {
		return Subscription{}, fmt.Errorf("%w: another endpoint", ErrInvalidSubscription)
	}
	return Subscribe(s.id, account, browser, flag, now)
}

func (s *Subscription) Follow(flag nations.Flag) bool {
	if flag == s.flag {
		return false
	}
	s.flag = flag
	return true
}

// What the push service took for this browser: the send of one alert to it.
func (s Subscription) Sent(id SendID, ping pings.PingID, now time.Time) (Send, error) {
	return SendSnapshot{ID: id, Account: s.account, Device: s.device, Ping: ping, SentAt: now}.Restore()
}

type SubscriptionSnapshot struct {
	ID        SubscriptionID
	Account   AccountID
	Endpoint  Endpoint
	Keys      Keys
	Device    Device
	Flag      nations.Flag
	Language  Language
	CreatedAt time.Time
}

func (s Subscription) TakeSnapshot() SubscriptionSnapshot {
	return SubscriptionSnapshot{
		ID: s.id, Account: s.account, Endpoint: s.endpoint, Keys: s.keys, Device: s.device, Flag: s.flag,
		Language: s.language, CreatedAt: s.createdAt,
	}
}

func (s SubscriptionSnapshot) Restore() (Subscription, error) {
	if err := validEndpoint(s.Endpoint); err != nil {
		return Subscription{}, err
	}
	switch {
	case s.ID == SubscriptionID{}:
		return Subscription{}, fmt.Errorf("%w: no id", ErrInvalidSubscription)
	case s.Account == AccountID{}:
		return Subscription{}, fmt.Errorf("%w: no account", ErrInvalidSubscription)
	case !validKey(s.Keys.P256dh, p256dhBytes):
		return Subscription{}, fmt.Errorf("%w: p256dh is no P-256 key", ErrInvalidSubscription)
	case !validKey(s.Keys.Auth, authBytes):
		return Subscription{}, fmt.Errorf("%w: auth is no 16-byte secret", ErrInvalidSubscription)
	case !s.Device.known():
		return Subscription{}, fmt.Errorf("%w: unknown device %q", ErrInvalidSubscription, string(s.Device))
	case s.Language == "":
		return Subscription{}, fmt.Errorf("%w: no language", ErrInvalidSubscription)
	case s.CreatedAt.IsZero():
		return Subscription{}, fmt.Errorf("%w: no time", ErrInvalidSubscription)
	}
	return Subscription{
		id: s.ID, account: s.Account, endpoint: s.Endpoint, keys: s.Keys, device: s.Device, flag: s.Flag,
		language: s.Language, createdAt: s.CreatedAt,
	}, nil
}

// An account's browsers, the oldest first.
type Subscriptions []Subscription

// MostBrowsers an account keeps: a sixth browser forgets the oldest, so no account makes the server send to a
// crowd of endpoints.
const MostBrowsers = 5

// The ones a new subscription of the account pushes out, the oldest first.
func (s Subscriptions) Crowded(subscribing Endpoint) Subscriptions {
	var others Subscriptions
	for _, subscription := range s {
		if subscription.endpoint != subscribing {
			others = append(others, subscription)
		}
	}
	if len(others) < MostBrowsers {
		return nil
	}
	return others[:len(others)-MostBrowsers+1]
}

type Store interface {
	SubscriptionOf(ctx context.Context, endpoint Endpoint) (Subscription, error)
	// The oldest first.
	SubscriptionsOf(ctx context.Context, account AccountID) (Subscriptions, error)
	SubscriptionsOfFlag(ctx context.Context, flag nations.Flag) (Subscriptions, error)
	// By id, its endpoint once.
	SaveSubscriptions(ctx context.Context, subscriptions ...Subscription) error
	ForgetSubscriptions(ctx context.Context, ids ...SubscriptionID) error
	ForgetSubscriptionsOf(ctx context.Context, account AccountID) error
}

type IDProvider interface {
	NewSubscriptionID() (SubscriptionID, error)
	NewSendID() (SendID, error)
}

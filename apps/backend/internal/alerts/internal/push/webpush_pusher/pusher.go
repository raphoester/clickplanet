package webpush_pusher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/SherClockHolmes/webpush-go"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

var ErrRefused = errors.New("the push service refused the alert")

// webpush-go writes "mailto:" before any subject that is no https page, so a mailto address goes in without it.
func New(keys VAPID, subject string, client *http.Client) Pusher {
	return Pusher{keys: keys, subject: strings.TrimPrefix(subject, "mailto:"), client: client}
}

// Web Push (RFC 8030) with VAPID (RFC 8292) and the payload encrypted for the browser (RFC 8291).
type Pusher struct {
	keys    VAPID
	subject string
	client  *http.Client
}

// The endpoint is a capability: an error names its host alone.
func (p Pusher) Push(ctx context.Context, to push.Subscription, payload []byte) error {
	kept := to.TakeSnapshot()
	host := hostOf(kept.Endpoint)
	res, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: string(kept.Endpoint),
		Keys:     webpush.Keys{P256dh: kept.Keys.P256dh, Auth: kept.Keys.Auth},
	}, &webpush.Options{
		HTTPClient:      p.client,
		Subscriber:      p.subject,
		TTL:             int(push.TTL.Seconds()),
		Urgency:         webpush.UrgencyHigh,
		VAPIDPublicKey:  p.keys.Public,
		VAPIDPrivateKey: p.keys.Private,
	})
	if err != nil {
		return fmt.Errorf("failed to send an alert to %s: %w", host, scrubbed(err, kept.Endpoint))
	}
	defer func() { _ = res.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))

	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return nil
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return fmt.Errorf("%w: %s answered %d", push.ErrGone, host, res.StatusCode)
	case res.StatusCode >= 400 && res.StatusCode < 500 && res.StatusCode != http.StatusTooManyRequests:
		return fmt.Errorf("%w: %s answered %d", ErrRefused, host, res.StatusCode)
	}
	return fmt.Errorf("%s answered %d", host, res.StatusCode)
}

func hostOf(endpoint push.Endpoint) string {
	parsed, err := url.Parse(string(endpoint))
	if err != nil {
		return "the push service"
	}
	return parsed.Hostname()
}

// A url.Error names the whole endpoint.
func scrubbed(err error, endpoint push.Endpoint) error {
	var failed *url.Error
	if errors.As(err, &failed) && failed.URL == string(endpoint) {
		return fmt.Errorf("%s: %w", failed.Op, failed.Err)
	}
	return err
}

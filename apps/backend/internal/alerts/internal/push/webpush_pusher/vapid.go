package webpush_pusher

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidKey = errors.New("not a VAPID private key: 32 bytes on P-256, base64url")

// The server's VAPID pair. The private key is the secret; the public one is derived from it, and the browser
// subscribes with it.
type VAPID struct {
	Private string
	Public  string
}

func VAPIDOf(private string) (VAPID, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(private), "=")
	decoded, err := base64.RawURLEncoding.DecodeString(trimmed)
	if err != nil {
		return VAPID{}, fmt.Errorf("%w: %w", ErrInvalidKey, err)
	}
	key, err := ecdh.P256().NewPrivateKey(decoded)
	if err != nil {
		return VAPID{}, fmt.Errorf("%w: %w", ErrInvalidKey, err)
	}
	return VAPID{Private: trimmed, Public: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())}, nil
}

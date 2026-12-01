// The key of an account's Unsubscribe link, clickplanet.lol/emails?k=<key>: random, one per account, drawn the first
// time a mail needs it, and never expiring. The link names no account, so the key is the proof: whoever holds it may
// stop and resume that account's marketing emails, and nothing else.
package keys

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsecrets"
)

type AccountID = accounts.AccountID

var (
	ErrInvalidKey = errors.New("not an unsubscribe key: 32 lowercase hexadecimal characters")
	ErrUnknownKey = errors.New("no account holds this unsubscribe key")
)

// 128 random bits, as cpsecrets.RandomHex draws them.
type Key string

var shape = regexp.MustCompile(`^[0-9a-f]{32}$`)

func KeyOf(text string) (Key, error) {
	if !shape.MatchString(text) {
		return "", fmt.Errorf("%w: %d characters", ErrInvalidKey, len(text))
	}
	return Key(text), nil
}

// Draw is a new key, 128 random bits.
func Draw() (Key, error) {
	drawn, err := cpsecrets.RandomHex()
	if err != nil {
		return "", fmt.Errorf("failed to draw an unsubscribe key: %w", err)
	}
	return KeyOf(drawn)
}

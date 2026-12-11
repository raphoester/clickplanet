// Package guest is who plays: a guest named by a token the page keeps, with a generated name it may change.
package guest

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
)

var ErrUnknown = errors.New("no guest has this token")

type ID uuid.UUID

func (id ID) String() string {
	return uuid.UUID(id).String()
}

// Token is what the page keeps in its localStorage and sends on every call.
type Token string

// Hash is what the store keeps of a token.
func (t Token) Hash() []byte {
	sum := sha256.Sum256([]byte(t))
	return sum[:]
}

type Guest struct {
	ID        ID
	Name      Name
	CreatedAt time.Time
}

// Renamed is the guest under the name it picked.
func (g Guest) Renamed(name Name) Guest {
	g.Name = name
	return g
}

type Store interface {
	Save(ctx context.Context, guest Guest, token Token) error
	ByToken(ctx context.Context, token Token) (Guest, error)
	Rename(ctx context.Context, id ID, name Name) error
}

// Arrival is a new guest: its id, its token and its name ("Guest 4821"), all drawn at random.
type Arrival struct {
	Guest Guest
	Token Token
}

func NewArrival(now time.Time) (Arrival, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return Arrival{}, fmt.Errorf("failed to draw a guest id: %w", err)
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return Arrival{}, fmt.Errorf("failed to draw a token: %w", err)
	}
	name, err := drawName()
	if err != nil {
		return Arrival{}, err
	}
	return Arrival{
		Guest: Guest{
			ID:        ID(id),
			Name:      name,
			CreatedAt: now,
		},
		Token: Token(hex.EncodeToString(secret)),
	}, nil
}

var errNoNameDrawn = errors.New("drew no name a guest could pick")

// A drawn name can be a banned one: "Guest 1488".
func drawName() (Name, error) {
	for range 10 {
		number, err := rand.Int(rand.Reader, big.NewInt(9000))
		if err != nil {
			return "", fmt.Errorf("failed to draw a name: %w", err)
		}
		if name, err := NameOf(fmt.Sprintf("Guest %d", 1000+number.Int64())); err == nil {
			return name, nil
		}
	}
	return "", errNoNameDrawn
}

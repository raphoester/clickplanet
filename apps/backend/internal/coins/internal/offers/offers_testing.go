//go:build testing

package offers

import (
	"context"
	"sync"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func Seeded() []*coinsv1.BonusOffer {
	offer := func(kind planetv1.BonusKind, quantity uint32, price uint64) *coinsv1.BonusOffer {
		return &coinsv1.BonusOffer{Kind: kind, Quantity: quantity, Price: price}
	}
	return []*coinsv1.BonusOffer{
		offer(planetv1.BonusKind_BONUS_KIND_REFILL, 1, 25),
		offer(planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS, 4, 25),
		offer(planetv1.BonusKind_BONUS_KIND_SHIELDS, 20, 25),
		offer(planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS, 3, 50),
		offer(planetv1.BonusKind_BONUS_KIND_BOMB, 1, 50),
		offer(planetv1.BonusKind_BONUS_KIND_VIRUS, 1, 100),
		offer(planetv1.BonusKind_BONUS_KIND_MINE, 2, 100),
		offer(planetv1.BonusKind_BONUS_KIND_TRAP, 2, 100),
		offer(planetv1.BonusKind_BONUS_KIND_RALLY, 1, 100),
	}
}

type MemoryStore struct {
	mu   sync.Mutex
	kept Offers
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore(kept Offers) *MemoryStore {
	return &MemoryStore{kept: kept}
}

func (s *MemoryStore) Offers(context.Context) (Offers, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.kept, nil
}

func (s *MemoryStore) Save(_ context.Context, offers Offers) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kept = offers
	return nil
}

type FixedUnlocks []Kind

func (u FixedUnlocks) Unlocked(context.Context, cpsession.AccountID) ([]Kind, error) {
	return u, nil
}

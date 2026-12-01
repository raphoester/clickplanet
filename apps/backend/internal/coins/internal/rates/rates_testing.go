//go:build testing

package rates

import (
	"context"
	"sync"

	"google.golang.org/protobuf/proto"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
)

func Seeded() *coinsv1.Rules {
	rate := func(coins, per uint32) *coinsv1.CoinRate {
		return &coinsv1.CoinRate{Coins: proto.Uint32(coins), Per: proto.Uint32(per)}
	}
	return &coinsv1.Rules{Missions: &coinsv1.MissionCoins{
		TakeFor:       rate(1, 10),
		TakeFrom:      rate(1, 5),
		TakeIn:        rate(0, 1),
		TakeFromIn:    rate(3, 5),
		CatchBoxes:    rate(10, 1),
		AnswerQuizzes: rate(15, 1),
		BombIn:        rate(25, 1),
		ShieldTiles:   rate(20, 1),
		FortifyTiles:  rate(1, 1),
	}}
}

type MemoryStore struct {
	mu   sync.Mutex
	kept Rates
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore(kept Rates) *MemoryStore {
	return &MemoryStore{kept: kept}
}

func (s *MemoryStore) Rates(context.Context) (Rates, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.kept, nil
}

func (s *MemoryStore) Save(_ context.Context, rates Rates) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kept = rates
	return nil
}

package wallet

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

const (
	RepairSKU    = "repair"
	repairWindow = 24 * time.Hour
	afterCredit  = 30 * time.Minute
)

type BrokenStreak struct {
	LostOn string
	Days   uint32
}

type StreakRepair struct {
	BrokenStreak
	ExpiresAt time.Time
}

func (s *Service) StreakRepair(ctx context.Context, buyer orders.AccountID) (StreakRepair, error) {
	repair, err := s.repairAt(ctx, buyer, s.clock.Now())
	if err != nil || repair.LostOn == "" {
		return repair, err
	}
	purchased, err := s.store.RepairPurchased(ctx, buyer, repair.LostOn)
	if err != nil {
		return StreakRepair{}, fmt.Errorf("check prior repair: %w", err)
	}
	if purchased {
		return StreakRepair{}, nil
	}
	return repair, nil
}

// Closing the announcement never changes eligibility. Only a verified credit from a
// checkout started during the original window can extend it, once per credit.
func (s *Service) repairAt(ctx context.Context, buyer orders.AccountID, at time.Time) (StreakRepair, error) {
	if s.delivery == nil {
		return StreakRepair{}, ErrUnavailable
	}
	loss, err := s.delivery.BrokenStreak(ctx, buyer)
	if err != nil {
		return StreakRepair{}, fmt.Errorf("read broken streak: %w", err)
	}
	if loss.LostOn == "" {
		return StreakRepair{}, nil
	}
	start, err := time.Parse(time.DateOnly, loss.LostOn)
	if err != nil || loss.Days < 2 {
		return StreakRepair{}, ErrMismatch
	}
	end := start.Add(repairWindow)
	limit := end.Add(repairWindow)
	if at.Before(start) || !at.Before(limit) {
		return StreakRepair{}, nil
	}
	if !at.Before(end.Add(-afterCredit)) {
		credit, err := s.store.LastCredit(ctx, buyer, start, end)
		if err != nil {
			return StreakRepair{}, fmt.Errorf("check streak repair funding: %w", err)
		}
		if until := credit.Add(afterCredit); until.After(end) {
			end = until
			if end.After(limit) {
				end = limit
			}
		}
	}
	if !at.Before(end) {
		return StreakRepair{}, nil
	}
	return StreakRepair{BrokenStreak: loss, ExpiresAt: end}, nil
}

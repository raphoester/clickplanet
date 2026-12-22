package wallet

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Purchase struct {
	RepairDay string
	Buyer     orders.AccountID
	RequestID string
	SKU       string
	Cost      uint32
	Target    orders.Target
	StartsNow bool
}

type Receipt struct {
	RepairDay       string
	RepairExpiresAt time.Time
	ID              ID
	LiveMode        bool
	Buyer           orders.AccountID
	RequestID       string
	SKU             string
	Cost            uint32
	State           State
	Revoking        bool
	Target          orders.Target
	AgreedAt        time.Time
}

func (r Receipt) Matches(in Purchase) bool {
	return r.Buyer == in.Buyer && r.RequestID == in.RequestID && r.SKU == in.SKU && r.Cost == in.Cost &&
		r.Target == in.Target && r.RepairDay == in.RepairDay
}

type Delivery struct {
	RepairDay       string
	RepairExpiresAt time.Time
	ID              ID
	Buyer           orders.AccountID
	SKU             string
	Target          orders.Target
	AgreedAt        time.Time
}

func (r Receipt) Delivery() Delivery {
	return Delivery{
		ID: r.ID, Buyer: r.Buyer, SKU: r.SKU, Target: r.Target, AgreedAt: r.AgreedAt,
		RepairDay: r.RepairDay, RepairExpiresAt: r.RepairExpiresAt,
	}
}

// Preflight holds the choice between credit, legacy cash and Shekels until
// the first attempt finishes. Deliver and TakeBack must be idempotent by ID.
// Only a definitive refusal can release a debit after an ambiguous reply.
type Fulfillment interface {
	BrokenStreak(context.Context, orders.AccountID) (BrokenStreak, error)
	Preflight(ctx context.Context, d Delivery) (same []orders.Target, release func(), err error)
	Deliver(ctx context.Context, d Delivery) (refused bool, err error)
	TakeBack(ctx context.Context, d Delivery) error
}

func (s *Service) Receipt(ctx context.Context, buyer orders.AccountID, requestID string) (Receipt, error) {
	if !validID(requestID) {
		return Receipt{}, ErrInvalid
	}
	r, err := s.store.Receipt(ctx, buyer, requestID)
	if err != nil {
		return Receipt{}, fmt.Errorf("read wallet receipt: %w", err)
	}
	if r.LiveMode != s.live {
		return Receipt{}, ErrMismatch
	}
	return r, nil
}

func (s *Service) Spend(ctx context.Context, in Purchase) (Receipt, error) {
	if err := validate(in.Buyer, in.RequestID, in.StartsNow); err != nil {
		return Receipt{}, err
	}
	// A replay never depends on today's catalog, ownership or flag eligibility.
	value, err, _ := s.opening.Do(in.Buyer.String()+":"+in.RequestID, func() (any, error) {
		return s.purchase(ctx, in)
	})
	if err != nil {
		return Receipt{}, fmt.Errorf("spend Shekels: %w", err)
	}
	r := value.(Receipt)
	if !r.Matches(in) {
		return Receipt{}, ErrMismatch
	}
	return r, nil
}

func (s *Service) purchase(ctx context.Context, in Purchase) (Receipt, error) {
	previous, err := s.Receipt(ctx, in.Buyer, in.RequestID)
	if !errors.Is(err, ErrUnknown) {
		return previous, err
	}
	offer := s.offer(in.SKU)
	if offer.Cost == 0 || offer.Cost != in.Cost {
		return Receipt{}, ErrUnavailable
	}
	if strings.HasPrefix(in.SKU, "flag.") != (in.Target != (orders.Target{})) || (in.SKU == RepairSKU) != (in.RepairDay != "") {
		return Receipt{}, ErrInvalid
	}
	r := Receipt{
		ID: ID(uuid.NewString()), Buyer: in.Buyer, RequestID: in.RequestID, SKU: offer.SKU, Cost: offer.Cost,
		LiveMode: s.live, Target: in.Target, AgreedAt: s.clock.Now().UTC().Truncate(time.Microsecond), State: Delivered,
	}
	if in.SKU == RepairSKU {
		repair, err := s.repairAt(ctx, in.Buyer, r.AgreedAt)
		if err != nil {
			return Receipt{}, err
		}
		if repair.LostOn != in.RepairDay {
			return Receipt{}, ErrUnavailable
		}
		r.RepairDay, r.RepairExpiresAt = repair.LostOn, repair.ExpiresAt
	}
	var same []orders.Target
	if len(offer.Items) == 0 {
		if s.delivery == nil {
			return Receipt{}, ErrUnavailable
		}
		r.State = Processing
		var release func()
		same, release, err = s.delivery.Preflight(ctx, r.Delivery())
		if err != nil {
			return Receipt{}, fmt.Errorf("check eligibility: %w", err)
		}
		if release != nil {
			defer release()
		}
	}
	kept, err := s.store.Debit(ctx, r, offer, same)
	if err != nil {
		return Receipt{}, fmt.Errorf("commit debit: %w", err)
	}
	if kept.State == Processing && kept.ID == r.ID {
		// The receipt and retry are durable. A timeout is still processing,
		// and returning its identity lets a disconnected buyer resume.
		if err := s.deliver(ctx, kept.Delivery()); err == nil {
			return s.Receipt(ctx, in.Buyer, in.RequestID)
		}
	}
	return kept, nil
}

func (s *Service) deliver(ctx context.Context, d Delivery) error {
	if s.delivery == nil {
		return ErrUnavailable
	}
	refused, err := s.delivery.Deliver(ctx, d)
	if err != nil {
		return fmt.Errorf("deliver purchase: %w", err)
	}
	state := Delivered
	if refused {
		state = Refunded
	}
	if err := s.store.Finish(ctx, d, state, s.clock.Now()); err != nil {
		return fmt.Errorf("record delivery: %w", err)
	}
	return nil
}

// A submission can be rejected after the paid time was accepted. Take the time
// back first, including if delivery's reply was lost, then restore the debit.
func (s *Service) Reject(ctx context.Context, submission string, rejectedAt time.Time) error {
	if !validID(submission) || rejectedAt.IsZero() {
		return ErrInvalid
	}
	deliveries, err := s.store.Rejected(ctx, submission, rejectedAt)
	if err != nil {
		return fmt.Errorf("read rejected flag spends: %w", err)
	}
	for _, d := range deliveries {
		if err := s.revoke(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) revoke(ctx context.Context, d Delivery) error {
	if s.delivery == nil {
		return ErrUnavailable
	}
	if err := s.delivery.TakeBack(ctx, d); err != nil {
		return fmt.Errorf("revoke rejected flag time: %w", err)
	}
	if err := s.store.Restore(ctx, d, s.clock.Now()); err != nil {
		return fmt.Errorf("restore rejected spend: %w", err)
	}
	return nil
}

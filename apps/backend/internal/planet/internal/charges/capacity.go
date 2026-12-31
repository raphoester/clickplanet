package charges

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rules"
)

var ErrInvalidCapacity = errors.New("invalid permanent charge capacity upgrade")

const (
	storageLevels = 3
	basisPoints   = 10_000
)

// StorageRules holds the total bonus at each level, in basis points of the active base.
type StorageRules [storageLevels]int

func (s StorageRules) validate(path string, base int) error {
	var reasons []error
	previous := 0
	for i, field := range []string{"levelOneBps", "levelTwoBps", "levelThreeBps"} {
		name := path + "." + field
		reasons = append(reasons,
			rules.AtLeast(name, s[i], "the previous level", previous),
			rules.AtMost(name, s[i], "100%", basisPoints))
		previous = s[i]
	}
	if previous <= basisPoints {
		reasons = append(reasons, rules.AtMost(path, s.limit(base, storageLevels), "the largest stack", math.MaxInt32))
	}
	return errors.Join(reasons...)
}

func (s StorageRules) limit(base, level int) int {
	index := level - 1
	if index < 0 || index >= len(s) {
		return base
	}
	return base + base*s[index]/basisPoints
}

func (k Kind) ValidStorageLevel(level int) bool {
	var held Held
	return level > 0 && level <= storageLevels && held.storage(k) != nil
}

func (h Held) StorageLevel(kind Kind) int {
	if level := h.storage(kind); level != nil {
		return *level
	}
	return 0
}

func (h *Held) storage(kind Kind) *int {
	switch kind {
	case KindShields:
		return &h.ShieldStorageLevel
	case KindSpreadClicks:
		return &h.SpreadStorageLevel
	case KindEncloseClicks:
		return &h.EncloseStorageLevel
	case KindRefill:
		return &h.RefillStorageLevel
	case KindVirus:
		return &h.VirusStorageLevel
	case KindTrap:
		return &h.TrapStorageLevel
	case KindBomb:
		return &h.BombStorageLevel
	case KindMine:
		return &h.MineStorageLevel
	case KindRally:
		return &h.RallyStorageLevel
	}
	return nil
}

func (r Rules) limit(kind Kind, level int) int {
	base := r.Size(kind)
	if level == 0 || r.Off(kind) {
		return base
	}
	switch kind {
	case KindShields:
		return r.Shield.Storage.limit(base, level)
	case KindSpreadClicks:
		if !r.Spread.Unlimited {
			return r.Spread.Storage.limit(base, level)
		}
	case KindEncloseClicks:
		if !r.Enclose.Unlimited {
			return r.Enclose.Storage.limit(base, level)
		}
	case KindRefill:
		return r.Refill.Storage.limit(base, level)
	case KindVirus:
		return r.Virus.Storage.limit(base, level)
	case KindTrap:
		return r.Trap.Storage.limit(base, level)
	case KindBomb:
		return r.Bomb.Storage.limit(base, level)
	case KindMine:
		return r.Mine.Storage.limit(base, level)
	case KindRally:
		return r.Rally.Storage.limit(base, level)
	}
	return base
}

// StorageLimits gives the page exactly the limits used by grants, in level order.
func (r Rules) StorageLimits(kind Kind) []uint32 {
	limits := make([]uint32, storageLevels)
	for i := range limits {
		limits[i] = uint32(r.limit(kind, i+1)) //nolint:gosec // validated against the stack's integer column.
	}
	return limits
}

// Expand accepts the next level only if it adds room under the rules in force at delivery.
func (c Charges) Expand(ctx context.Context, holder Holder, kind Kind, level int) (Gain, error) {
	if !kind.ValidStorageLevel(level) {
		return Gain{}, ErrInvalidCapacity
	}
	if holder == NoHolder {
		return Gain{}, nil
	}
	var gain Gain
	if err := c.store.Change(ctx, holder, func(held Held) (Held, error) {
		gain = Gain{Before: held, After: held}
		rules := c.rules()
		if held.StorageLevel(kind)+1 != level || rules.limit(kind, level) <= rules.limit(kind, level-1) {
			return held, nil
		}
		*gain.After.storage(kind) = level
		return gain.After, nil
	}); err != nil {
		return Gain{}, fmt.Errorf("failed to increase %s's capacity for %s: %w", holder, kind, err)
	}
	return gain, nil
}

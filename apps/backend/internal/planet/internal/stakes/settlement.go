package stakes

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type Receiver struct {
	Account   AccountID
	Share     uint32
	Epicentre uint32
}

type Settlement struct {
	receivers []Receiver
}

func NewSettlement(receivers []Receiver) (Settlement, error) {
	if len(receivers) == 0 {
		return Settlement{}, fmt.Errorf("%w: a settlement names its receivers", ErrInvalid)
	}
	accounts := cpcolls.NewSet[AccountID]()
	total := uint64(0)
	for _, receiver := range receivers {
		if receiver.Account == cpsession.NoAccount || receiver.Epicentre == 0 || accounts.Contains(receiver.Account) {
			return Settlement{}, fmt.Errorf("%w: receiver %s around tile %d", ErrInvalid, receiver.Account, receiver.Epicentre)
		}
		accounts.Add(receiver.Account)
		total += uint64(receiver.Share)
	}
	if total == 0 {
		return Settlement{}, fmt.Errorf("%w: the shares add up to nothing", ErrInvalid)
	}
	ordered := slices.Clone(receivers)
	slices.SortFunc(ordered, func(a, b Receiver) int {
		if c := cmp.Compare(b.Share, a.Share); c != 0 {
			return c
		}
		return cmp.Compare(a.Account.String(), b.Account.String())
	})
	return Settlement{receivers: ordered}, nil
}

func (s Settlement) Divide(positions clicks.Positions, losers []uint32) ([]clicks.Award, error) {
	quotas := s.quotas(len(losers))
	left := slices.Clone(losers)
	awards := make([]clicks.Award, 0, len(s.receivers))
	for i, receiver := range s.receivers {
		if quotas[i] == 0 {
			continue
		}
		nearest, err := clicks.NearestFirst(positions, receiver.Epicentre, left)
		if err != nil {
			return nil, fmt.Errorf("failed to give receiver %s its tiles: %w", receiver.Account, err)
		}
		taken := cpcolls.NewSet(nearest[:quotas[i]]...)
		awards = append(awards, clicks.Award{Account: receiver.Account, Tiles: nearest[:quotas[i]]})
		left = slices.DeleteFunc(left, taken.Contains)
	}
	return awards, nil
}

func (s Settlement) quotas(tiles int) []int {
	total := uint64(0)
	for _, receiver := range s.receivers {
		total += uint64(receiver.Share)
	}
	quotas := make([]int, len(s.receivers))
	remainders := make([]uint64, len(s.receivers))
	given := 0
	for i, receiver := range s.receivers {
		part := uint64(tiles) * uint64(receiver.Share) //nolint:gosec // a count of tiles.
		quotas[i] = int(part / total)                  //nolint:gosec // at most tiles.
		remainders[i] = part % total
		given += quotas[i]
	}
	order := make([]int, len(s.receivers))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(remainders[b], remainders[a]) })
	for _, i := range order[:tiles-given] {
		quotas[i]++
	}
	return quotas
}

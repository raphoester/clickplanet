package save_inputs_usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/currency"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce"
)

const (
	MaxCosts  = 20
	maxAmount = 100_000_000_000_000
)

var (
	ErrInvalid = errors.New("invalid monthly figures")
	ErrChanged = errors.New("these figures changed, reload the month before saving")
)

type Cost struct {
	Name   string
	Amount int64
}

type In struct {
	Month    string
	Currency string
	Costs    []Cost
	Complete bool
	Net      *int64
	Revision uint32
	Operator cpsession.AccountID
}

type Store interface {
	Save(ctx context.Context, start time.Time, in In) error
}

type UseCase struct {
	store Store
	clock cptime.Clock
}

func New(store Store, clock cptime.Clock) UseCase {
	return UseCase{store: store, clock: clock}
}

func (u UseCase) Execute(ctx context.Context, in In) error {
	start, err := commerce.MonthStart(in.Month, u.clock.Now())
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	unit, err := currency.ParseISO(in.Currency)
	if err != nil || unit == (currency.Unit{}) || in.Currency != strings.ToLower(unit.String()) {
		return fmt.Errorf("%w: give a lowercase ISO currency code", ErrInvalid)
	}
	if in.Operator == cpsession.NoAccount {
		return fmt.Errorf("%w: missing operator", ErrInvalid)
	}
	if in.Net != nil && (*in.Net < -maxAmount || *in.Net > maxAmount) {
		return fmt.Errorf("%w: settlement out of range", ErrInvalid)
	}
	if len(in.Costs) > MaxCosts || (in.Complete && len(in.Costs) == 0) {
		return fmt.Errorf("%w: at most %d costs, at least one to confirm the total", ErrInvalid, MaxCosts)
	}
	seen := cpcolls.NewSetWithCapacity[string](len(in.Costs))
	for _, cost := range in.Costs {
		name := strings.ToLower(cost.Name)
		if name == "" || strings.TrimSpace(name) != name || utf8.RuneCountInString(name) > 60 ||
			strings.IndexFunc(name, unicode.IsControl) >= 0 || seen.Contains(name) {
			return fmt.Errorf("%w: give each cost a distinct name of 1 to 60 characters", ErrInvalid)
		}
		seen.Add(name)
		if cost.Amount < 0 || cost.Amount > maxAmount {
			return fmt.Errorf("%w: cost out of range", ErrInvalid)
		}
	}
	if err := u.store.Save(ctx, start, in); err != nil {
		return fmt.Errorf("failed to save monthly figures: %w", err)
	}
	return nil
}

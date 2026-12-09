package match

import (
	"errors"
	"time"
)

var (
	ErrNoRefill  = errors.New("the seat holds no refill")
	ErrStockFull = errors.New("the seat's clicks are already full")
)

type Refilling struct {
	Seat    int
	Budget  Budget
	Charges Charges
}

func (m *Match) UseRefill(guest string, now time.Time) (Refilling, error) {
	seat := m.SeatOf(guest)
	if seat < 0 {
		return Refilling{}, ErrNotSeated
	}
	if m.phase != Playing {
		return Refilling{}, ErrNotPlaying
	}
	if m.out[m.seats[seat].Nation] {
		return Refilling{}, ErrOut
	}
	if now.After(m.watch.at) {
		m.watch.at = now
	}
	if err := m.refillable(seat); err != nil {
		return Refilling{}, err
	}
	return m.refill(seat), nil
}

func (m *Match) refillable(seat int) error {
	if stock := m.stock(seat); stock.Tokens >= float64(stock.Capacity) {
		return ErrStockFull
	}
	if m.seats[seat].charges.Refills == 0 {
		return ErrNoRefill
	}
	return nil
}

func (m *Match) refill(seat int) Refilling {
	m.seats[seat].charges.Refills--
	_, state := m.clicks.Fill(m.seats[seat].payer)
	return Refilling{Seat: seat, Budget: Budget{State: state}, Charges: m.seats[seat].charges}
}

package locks

import (
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type Transfer struct {
	id    TransferID
	moved int
	at    time.Time
}

type TransferSnapshot struct {
	ID    TransferID
	Moved int
	At    time.Time
}

func Transferred(id TransferID, moved int, at time.Time) Transfer {
	return Transfer{id: id, moved: moved, at: at.UTC()}
}

func (s TransferSnapshot) Restore() (Transfer, error) {
	if s.ID == (TransferID{}) || s.Moved < 0 {
		return Transfer{}, fmt.Errorf("%w: transfer %s moved %d", ErrInvalid, s.ID, s.Moved)
	}
	return Transfer{id: s.ID, moved: s.Moved, at: s.At.UTC()}, nil
}

func (t Transfer) TakeSnapshot() TransferSnapshot {
	return TransferSnapshot{ID: t.id, Moved: t.moved, At: t.at}
}

func CheckTransfer(locks []ID, items []clicks.Handover) error {
	if len(locks) == 0 || len(items) > MostTiles*len(locks) {
		return fmt.Errorf("%w: %d items over %d locks", ErrInvalid, len(items), len(locks))
	}
	seen := cpcolls.NewSet[ID]()
	for _, lock := range locks {
		if seen.Contains(lock) {
			return fmt.Errorf("%w: lock %s named twice", ErrInvalid, lock)
		}
		seen.Add(lock)
	}
	for _, item := range items {
		if item.To == cpsession.NoAccount || item.Country == "" {
			return fmt.Errorf("%w: tile %d goes to nobody", ErrInvalid, item.Tile)
		}
	}
	return nil
}

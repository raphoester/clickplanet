package stakes

import (
	"context"
	"fmt"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Desk struct {
	Config Config
	Lock   *sync.Mutex
	Store  Store
	Clock  cptime.Clock
}

func (d Desk) Hold(ctx context.Context, id ID, do func(Stake) error) error {
	if !d.Config.Enabled {
		return ErrOff
	}
	d.Lock.Lock()
	defer d.Lock.Unlock()

	stake, found, err := d.Store.Stake(ctx, id)
	if err != nil {
		return fmt.Errorf("could not read stake %s: %w", id, err)
	}
	if !found {
		stake = Opened(id, d.Clock.Now())
	}
	return do(stake)
}

func (d Desk) Keep(ctx context.Context, stake Stake) error {
	if err := d.Store.Save(ctx, stake); err != nil {
		return fmt.Errorf("could not keep stake %s: %w", stake.id, err)
	}
	return nil
}

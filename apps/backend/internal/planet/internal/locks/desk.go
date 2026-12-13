package locks

import (
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Desk struct {
	Mutex *sync.Mutex
	Store Store
	Clock cptime.Clock
}

func (d Desk) Hold(do func() error) error {
	d.Mutex.Lock()
	defer d.Mutex.Unlock()

	return do()
}

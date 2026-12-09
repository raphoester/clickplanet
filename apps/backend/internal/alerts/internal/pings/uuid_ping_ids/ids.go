package uuid_ping_ids

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
)

type Provider struct{}

var _ pings.IDProvider = Provider{}

func (Provider) NewPingID() (pings.PingID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return pings.PingID{}, fmt.Errorf("failed to generate a uuidv7: %w", err)
	}
	return pings.PingID(id), nil
}

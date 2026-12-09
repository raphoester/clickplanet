package uuid_push_ids

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

type Provider struct{}

var _ push.IDProvider = Provider{}

func (Provider) NewSubscriptionID() (push.SubscriptionID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return push.SubscriptionID{}, fmt.Errorf("failed to generate a uuidv7: %w", err)
	}
	return push.SubscriptionID(id), nil
}

func (Provider) NewSendID() (push.SendID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return push.SendID{}, fmt.Errorf("failed to generate a uuidv7: %w", err)
	}
	return push.SendID(id), nil
}

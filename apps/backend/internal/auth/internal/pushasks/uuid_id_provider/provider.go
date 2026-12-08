package uuid_id_provider

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

type Provider struct{}

var _ pushasks.IDProvider = Provider{}

func (Provider) NewID() (pushasks.AskID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return pushasks.AskID{}, fmt.Errorf("failed to generate a uuidv7: %w", err)
	}
	return pushasks.AskID(id), nil
}

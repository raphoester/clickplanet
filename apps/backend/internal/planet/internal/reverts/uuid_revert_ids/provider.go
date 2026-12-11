package uuid_revert_ids

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
)

type Provider struct{}

var _ reverts.IDProvider = Provider{}

func (Provider) NewID() (reverts.ID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return reverts.ID{}, fmt.Errorf("failed to generate a uuidv7: %w", err)
	}
	return reverts.ID(id), nil
}

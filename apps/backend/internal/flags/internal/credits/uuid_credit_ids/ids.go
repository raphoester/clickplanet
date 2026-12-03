package uuid_credit_ids

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
)

type Provider struct{}

var _ credits.IDProvider = Provider{}

// NewID is a credit the operator gives: operator: and a random uuid.
func (Provider) NewID() (credits.CreditID, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("failed to draw a credit id: %w", err)
	}
	return credits.CreditID("operator:" + id.String()), nil
}

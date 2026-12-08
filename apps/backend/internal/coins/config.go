package coins

import (
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Config struct {
	Database cppg.Config
	Redis    cpredis.Config
}

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("coins.database: %w", err)
	}
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("coins.redis: %w", err)
	}
	return nil
}

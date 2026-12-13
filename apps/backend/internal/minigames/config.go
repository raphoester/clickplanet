package minigames

import (
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

type Config struct {
	Database cppg.Config
	Practice PracticeConfig
	Inputs   cpratelimit.Config
	Seats    cpratelimit.Config
}

const (
	defaultInputsPerSecond = 20
	defaultInputsBurst     = 10
	defaultSeatsPerSecond  = 1
	defaultSeatsBurst      = 3
)

func (c Config) withDefaults() Config {
	if c.Inputs.PerSecond <= 0 {
		c.Inputs.PerSecond = defaultInputsPerSecond
	}
	if c.Inputs.Burst <= 0 {
		c.Inputs.Burst = defaultInputsBurst
	}
	if c.Seats.PerSecond <= 0 {
		c.Seats.PerSecond = defaultSeatsPerSecond
	}
	if c.Seats.Burst <= 0 {
		c.Seats.Burst = defaultSeatsBurst
	}
	return c
}

type PracticeConfig struct {
	Enabled    bool
	Board      string
	Province   uint16
	StartDelay time.Duration
}

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("minigames.database: %w", err)
	}
	if !c.Practice.Enabled {
		return nil
	}
	if c.Practice.Board == "" || c.Practice.Province == 0 {
		return errors.New("minigames.practice: an enabled practice names its board and province")
	}
	if c.Practice.StartDelay <= 0 {
		return errors.New("minigames.practice.startDelay: a practice battle starts after a delay above zero")
	}
	return nil
}

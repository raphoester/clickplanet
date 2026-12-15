package loops

const (
	Tick      = 1.0 / 30
	substep   = 0.1
	homeTries = 8
	homeDepth = 12
	homeBand  = 8
)

type Rules struct {
	Speed          float64
	TurnPerSpeed   float64
	RoundSeconds   float64
	TilesPerPlayer float64
	HomeRadius     float64
	RespawnSeconds float64
	SelfGrace      int
}

func DefaultRules() Rules {
	return Rules{
		Speed:          10.5,
		TurnPerSpeed:   2.33,
		RoundSeconds:   120,
		TilesPerPlayer: 1600,
		HomeRadius:     5.6,
		RespawnSeconds: 2,
		SelfGrace:      3,
	}
}

package planes

type Rules struct {
	Speed           float64
	TurnRate        float64
	BombRadius      float64
	Bombs           int
	Reload          float64
	AntiAir         float64
	RoundSeconds    float64
	TilesPerPlayer  float64
	LoopAngle       float64
	LoopRecharge    float64
	Knockout        float64
	Forts           int
	Shield          float64
	SafeComeback    bool
	DeathCostsBombs bool
	FortLead        bool
	Pads            bool
	Loop            bool
}

func DefaultRules() Rules {
	return Rules{
		Speed:           12,
		TurnRate:        4.4,
		BombRadius:      4,
		Bombs:           4,
		Reload:          1.5,
		AntiAir:         1,
		RoundSeconds:    120,
		TilesPerPlayer:  1800,
		LoopAngle:       120,
		LoopRecharge:    5,
		Knockout:        6,
		Forts:           3,
		Shield:          2,
		SafeComeback:    true,
		DeathCostsBombs: true,
		FortLead:        true,
		Pads:            true,
		Loop:            true,
	}
}

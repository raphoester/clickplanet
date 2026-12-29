package decisions

import (
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

var ErrNoPrice = errors.New("a model with no known price")

// Both adapters report ordinary input, cache writes, cache reads and output separately.
type Usage struct {
	Input      int64
	CacheWrite int64
	CacheRead  int64
	Output     int64
}

type Price func(Usage) float64

var prices = map[string]Price{
	cpopenai.DefaultModel: func(used Usage) float64 { return cpopenai.Usage(used).Dollars() },
	"claude-haiku-5-5":    claudePrice(0.10, 0.50),
	"claude-sonnet-5-5":   claudePrice(2, 10),
	"claude-opus-5-5":     claudePrice(4, 20),
}

func PriceOf(model string) (Price, error) {
	price, known := prices[model]
	if !known {
		return nil, fmt.Errorf("%w: %q", ErrNoPrice, model)
	}
	return price, nil
}

func claudePrice(input, output float64) Price {
	return func(used Usage) float64 {
		return (float64(used.Input)*input + float64(used.CacheWrite)*input*1.25 + float64(used.CacheRead)*input*0.1 +
			float64(used.Output)*output) / 1e6
	}
}

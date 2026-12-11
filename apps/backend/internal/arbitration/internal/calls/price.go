package calls

import (
	"errors"
	"fmt"
)

var ErrNoPrice = errors.New("a model with no known price")

// In dollars per million tokens. A cache write costs 1.25 times the input, a cache read 0.1 times.
type Price struct {
	Input  float64
	Output float64
}

var prices = map[string]Price{
	"claude-haiku-5-5":  {Input: 0.10, Output: 0.50},
	"claude-sonnet-5-5": {Input: 2, Output: 10},
	"claude-opus-5-5":   {Input: 4, Output: 20},
}

func PriceOf(model string) (Price, error) {
	price, known := prices[model]
	if !known {
		return Price{}, fmt.Errorf("%w: %q", ErrNoPrice, model)
	}
	return price, nil
}

type Usage struct {
	Input      int64
	CacheWrite int64
	CacheRead  int64
	Output     int64
}

func (p Price) Dollars(used Usage) float64 {
	return (float64(used.Input)*p.Input + float64(used.CacheWrite)*p.Input*1.25 + float64(used.CacheRead)*p.Input*0.1 +
		float64(used.Output)*p.Output) / 1e6
}

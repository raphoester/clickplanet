package recent_history_query

import "context"

type Runner struct {
	Next func(context.Context) error
}

func (Runner) Name() string { return "planet-recent-map-history" }

func (r Runner) Run(ctx context.Context) {
	for ctx.Err() == nil {
		_ = r.Next(ctx)
	}
}

// Command eval compares proposed moderation instructions with the deployed policy.
// The remote server owns the cases, the model credentials, the spend limits and the decision code.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/cmd/eval/internal/comparison"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Minute)
	err := run(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	opts := comparison.ParseFlags()
	reports, err := comparison.Compare(ctx, opts)
	return errors.Join(err, comparison.Display(os.Stdout, reports))
}

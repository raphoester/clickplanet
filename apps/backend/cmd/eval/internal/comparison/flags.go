package comparison

import (
	"flag"
	"os"
)

type Options struct {
	Task, Root, Base, Host, Mode, Key string
	Dollars                           float64
}

func ParseFlags() Options {
	var o Options
	flag.StringVar(&o.Task, "task", "all", "flags, chat or all")
	flag.StringVar(&o.Root, "root", "../..", "repository with the proposed instructions and VPS settings")
	flag.StringVar(&o.Base, "base", "", "trusted repository before the change, to skip unrelated edits and check deployment drift")
	flag.StringVar(&o.Host, "ssh", os.Getenv("CLICKPLANET_SSH"), "user@host of the VPS")
	flag.StringVar(&o.Mode, "mode", "preview", "preview (free), tune (one pass per arm), gate (three passes per arm)")
	flag.StringVar(&o.Key, "key", "", "reuse the run for this change and this pair of policies, e.g. a pull request number")
	flag.Float64Var(&o.Dollars, "max-dollars", 1, "maximum spend per task, subject to server limits")
	flag.Parse()
	return o
}

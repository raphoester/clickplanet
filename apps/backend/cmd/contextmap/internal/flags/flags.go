package flags

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

const usage = `usage:
  contextmap read -dir <backend> -out <map.json>
  contextmap docs -dir <backend> -out <docs folder>
  contextmap draw -before <map.json> -after <map.json> -out <folder>
  contextmap comment -before <map.json> -after <map.json> -images <url> [-body <file>] [-stale] -out <comment.md>

read writes the arrows between the backend's modules, read from its code. docs writes the full map's picture and its
table of arrows. draw writes the local map of what changed (local.svg) and the full map after (full.svg). comment
writes a pull request's comment, with the pictures at -images, and checks that the PR body (-body) names each arrow
that changed.`

type Command string

const (
	Read    Command = "read"
	Docs    Command = "docs"
	Draw    Command = "draw"
	Comment Command = "comment"
)

var ErrArguments = errors.New("wrong arguments")

type Config struct {
	Command Command
	Dir     string
	Out     string
	Before  string
	After   string
	Images  string
	Body    string
	Stale   bool
}

func Parse(args []string) (Config, error) {
	if len(args) == 0 {
		return Config{}, misused(errors.New("no command"))
	}
	config := Config{Command: Command(args[0])}
	set := flag.NewFlagSet("contextmap "+args[0], flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.StringVar(&config.Out, "out", "", "where to write")
	switch config.Command {
	case Read, Docs:
		set.StringVar(&config.Dir, "dir", ".", "the backend's folder")
	case Draw, Comment:
		set.StringVar(&config.Before, "before", "", "the map before")
		set.StringVar(&config.After, "after", "", "the map after")
		set.StringVar(&config.Images, "images", "", "the address of the pictures")
		set.StringVar(&config.Body, "body", "", "the PR body's file")
		set.BoolVar(&config.Stale, "stale", false, "the committed map is stale")
	default:
		return Config{}, misused(fmt.Errorf("unknown command %q", args[0]))
	}
	if err := set.Parse(args[1:]); err != nil {
		return Config{}, misused(err)
	}
	if set.NArg() > 0 {
		return Config{}, misused(errors.New("too many arguments"))
	}
	required := []string{config.Out}
	if config.Command == Draw || config.Command == Comment {
		required = append(required, config.Before, config.After)
	}
	if config.Command == Comment {
		required = append(required, config.Images)
	}
	for _, value := range required {
		if value == "" {
			return Config{}, misused(errors.New("a required flag is missing"))
		}
	}
	return config, nil
}

func misused(err error) error {
	return fmt.Errorf("%w: %w\n%s", ErrArguments, err, usage)
}

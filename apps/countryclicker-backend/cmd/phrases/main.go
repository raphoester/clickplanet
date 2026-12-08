// Command phrases copies ClickPlanet's banned chat phrases (messages.DefaultBannedPhrases, in apps/backend) into
// generated/phrases/banned.txt, one a line, which the chat embeds: the list is ClickPlanet's, never kept by hand here.
// With -check it fails when the copy differs from the source instead.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
)

const listName = "DefaultBannedPhrases"

var errStale = errors.New("the copy is not ClickPlanet's list: run 'make phrases'")

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("phrases", flag.ContinueOnError)
	from := flags.String("from", "", "ClickPlanet's Go file that declares "+listName)
	to := flags.String("to", "", "the copy, one phrase a line")
	check := flags.Bool("check", false, "fail when the copy differs, write nothing")
	if err := flags.Parse(args); err != nil {
		return err //nolint:wrapcheck // the flags say how to call the command.
	}
	if *from == "" || *to == "" {
		return errors.New("-from and -to are both needed")
	}

	phrases, err := read(*from)
	if err != nil {
		return err
	}
	copied := []byte(strings.Join(phrases, "\n") + "\n")
	if !*check {
		if err := os.WriteFile(*to, copied, 0o600); err != nil {
			return fmt.Errorf("failed to write %s: %w", *to, err)
		}
		return nil
	}
	kept, err := os.ReadFile(*to)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", *to, err)
	}
	if !bytes.Equal(kept, copied) {
		return errStale
	}
	return nil
}

// read is the strings of the list's literal, in their order.
func read(path string) ([]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", path, err)
	}
	var (
		phrases []string
		found   bool
		failed  error
	)
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != listName || len(spec.Values) != 1 {
			return true
		}
		list, ok := spec.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		found = true
		for _, element := range list.Elts {
			literal, ok := element.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				failed = fmt.Errorf("%s holds something other than a string literal", listName)
				return false
			}
			phrase, err := strconv.Unquote(literal.Value)
			if err != nil {
				failed = fmt.Errorf("failed to read %s: %w", literal.Value, err)
				return false
			}
			phrases = append(phrases, phrase)
		}
		return false
	})
	if failed != nil {
		return nil, failed
	}
	if !found || len(phrases) == 0 {
		return nil, fmt.Errorf("no %s in %s", listName, path)
	}
	return phrases, nil
}

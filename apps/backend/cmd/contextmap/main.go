// Command contextmap reads the arrows between the backend's modules from its code and draws them (docs/context-map.md).
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/comment"
	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/docs"
	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/drawing"
	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/flags"
)

var errUnknownCommand = errors.New("unknown command")

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	config, err := flags.Parse(args)
	if err != nil {
		return err //nolint:wrapcheck // the flags already say how to call the command.
	}
	switch config.Command {
	case flags.Read:
		return readMap(config)
	case flags.Docs:
		return writeDocs(config)
	case flags.Draw:
		return drawMaps(config)
	case flags.Comment:
		return writeComment(config)
	default:
		return fmt.Errorf("%w: %q", errUnknownCommand, config.Command)
	}
}

func readMap(config flags.Config) error {
	m, err := arrows.Read(config.Dir)
	if err != nil {
		return err //nolint:wrapcheck // it names the folder.
	}
	encoded, err := m.Encoded()
	if err != nil {
		return err //nolint:wrapcheck // it says what failed.
	}
	return writeFile(config.Out, encoded)
}

func writeDocs(config flags.Config) error {
	m, err := arrows.Read(config.Dir)
	if err != nil {
		return err //nolint:wrapcheck // it names the folder.
	}
	if err := writeFile(filepath.Join(config.Out, docs.PictureFile), drawing.Full(m)); err != nil {
		return err
	}
	return writeFile(filepath.Join(config.Out, docs.TableFile), []byte(docs.Table(m)))
}

func drawMaps(config flags.Config) error {
	before, after, err := mapsOf(config)
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(config.Out, "local.svg"), drawing.Local(arrows.Compare(before, after).Local())); err != nil {
		return err
	}
	return writeFile(filepath.Join(config.Out, "full.svg"), drawing.Full(after))
}

func writeComment(config flags.Config) error {
	before, after, err := mapsOf(config)
	if err != nil {
		return err
	}
	body := ""
	if config.Body != "" {
		read, err := os.ReadFile(config.Body)
		if err != nil {
			return fmt.Errorf("failed to read the PR body: %w", err)
		}
		body = string(read)
	}
	images := comment.Images{Local: config.Images + "/local.svg", Full: config.Images + "/full.svg"}
	return writeFile(config.Out, []byte(comment.Text(arrows.Compare(before, after), images, body, config.Stale)))
}

func mapsOf(config flags.Config) (arrows.Map, arrows.Map, error) {
	before, err := mapIn(config.Before)
	if err != nil {
		return arrows.Map{}, arrows.Map{}, err
	}
	after, err := mapIn(config.After)
	if err != nil {
		return arrows.Map{}, arrows.Map{}, err
	}
	return before, after, nil
}

func mapIn(path string) (arrows.Map, error) {
	file, err := os.Open(path) //nolint:gosec // the caller names the map to read.
	if err != nil {
		return arrows.Map{}, fmt.Errorf("failed to open %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()
	return arrows.Decode(file) //nolint:wrapcheck // it says what failed.
}

func writeFile(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("failed to make %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil { //nolint:gosec // a document anyone may read.
		return fmt.Errorf("failed to write %s: %w", path, err)
	}
	return nil
}

package flags

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

const usage = `usage:
  letterhead [-out <folder>] [-to <address> -account <cloudflare account id> [-from support@clickplanet.lol]]

Writes a mail of each shape the letterhead draws (a letter with a code, a letter quoting a note, a card of one flag,
of several, and each card on sale) into -out, as HTML and text. With -to, mails each to that address through
Cloudflare Email Sending, from -from, with the token in CLOUDFLARE_EMAIL_TOKEN and the account -account (production's
is support.email.cloudflare.accountId in deploy/vps/backend.yaml), to look at them in real mail clients.`

var ErrArguments = errors.New("wrong arguments")

type Config struct {
	Out string
	// Empty: nothing is sent.
	To         cpmail.Address
	From       cpmail.Named
	Cloudflare cpmail.CloudflareConfig
}

func Parse(args []string, token string) (Config, error) {
	var config Config
	var to, from string
	set := flag.NewFlagSet("letterhead", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.StringVar(&config.Out, "out", filepath.Join(os.TempDir(), "clickplanet-letterhead"), "the samples' folder")
	set.StringVar(&to, "to", "", "the address to mail them to")
	set.StringVar(&from, "from", "support@clickplanet.lol", "the address they come from")
	set.StringVar(&config.Cloudflare.AccountID, "account", "", "the Cloudflare account that sends them")
	if err := set.Parse(args); err != nil {
		return Config{}, misused(err)
	}
	if set.NArg() > 0 {
		return Config{}, misused(nil)
	}
	if to == "" {
		return config, nil
	}

	var err error
	if config.To, err = cpmail.AddressOf(to); err != nil {
		return Config{}, misused(err)
	}
	sender, err := cpmail.AddressOf(from)
	if err != nil {
		return Config{}, misused(err)
	}
	config.From = cpmail.Named{Address: sender, Name: "ClickPlanet"}
	config.Cloudflare.APIToken = token
	if config.Cloudflare.AccountID == "" || token == "" {
		return Config{}, misused(errors.New("-to needs -account and CLOUDFLARE_EMAIL_TOKEN"))
	}
	return config, nil
}

func misused(err error) error {
	if err != nil {
		return fmt.Errorf("%w: %w\n%s", ErrArguments, err, usage)
	}
	return fmt.Errorf("%w\n%s", ErrArguments, usage)
}

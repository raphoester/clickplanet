// Package run_round_usecase is a round of the marketing mails: it reads each audience once and the sale, decides with
// rounds.Plan, and applies it: the sequences started, ended and skipped, then each mail kept and sent.
package run_round_usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type AccountID = accounts.AccountID

type Scenarios interface {
	All(ctx context.Context) ([]scenarios.Scenario, error)
}

type OptOuts interface {
	All(ctx context.Context) ([]AccountID, error)
}

// Addressees is where and in what language to write to an account.
type Addressees interface {
	Email(ctx context.Context, account AccountID) (cpmail.Address, bool, error)
	Languages(ctx context.Context, accounts []AccountID) (map[AccountID]scenarios.Tag, error)
}

type Keys interface {
	KeyFor(ctx context.Context, account AccountID) (keys.Key, error)
}

type IDs interface {
	sequences.IDProvider
	mailings.IDProvider
}

type Ports struct {
	Scenarios  Scenarios
	Audiences  map[audiences.Name]audiences.Audience
	Sale       sales.Reader
	Sequences  sequences.Store
	Mailings   mailings.Store
	Bounces    bounces.Store
	OptOuts    OptOuts
	Leavers    departures.Leavers
	Addressees Addressees
	Keys       Keys
	Mailer     cpmail.Mailer
}

// Letterhead is who a marketing mail is from and where its links go.
type Letterhead struct {
	From    cpmail.Named
	ReplyTo cpmail.Address
	Links   mails.Links
}

func New(
	ports Ports, letterhead Letterhead, transactioner cpatomic.Transactioner, ids IDs, clock cptime.Clock,
	logger *slog.Logger,
) UseCase {
	return UseCase{ports: ports, letterhead: letterhead, transactioner: transactioner, ids: ids, clock: clock, logger: logger}
}

type UseCase struct {
	ports         Ports
	letterhead    Letterhead
	transactioner cpatomic.Transactioner
	ids           IDs
	clock         cptime.Clock
	logger        *slog.Logger
}

func (u UseCase) Execute(ctx context.Context) error {
	now := u.clock.Now()
	facts, err := u.read(ctx, now)
	if err != nil {
		return err
	}
	decided := rounds.Plan(facts, u.ids)

	var errs []error
	unsaved := cpcolls.NewSet[sequences.SequenceID]()
	for _, changed := range [][]sequences.Sequence{decided.Started, decided.Ended, decided.Skipped} {
		for _, sequence := range changed {
			if err := u.ports.Sequences.Save(ctx, sequence); err != nil {
				unsaved.Add(sequence.ID())
				errs = append(errs, fmt.Errorf("failed to save the sequence of %s in %s: %w", sequence.Account(),
					sequence.Scenario(), err))
			}
		}
	}

	addressed := make([]AccountID, 0, len(decided.Sends))
	for _, send := range decided.Sends {
		addressed = append(addressed, send.Sequence.Account())
	}
	languages := map[AccountID]scenarios.Tag{}
	if len(addressed) > 0 {
		if languages, err = u.ports.Addressees.Languages(ctx, addressed); err != nil {
			return errors.Join(append(errs, err)...)
		}
	}
	counted := map[mailings.Outcome]int{}
	for _, send := range decided.Sends {
		if unsaved.Contains(send.Sequence.ID()) {
			continue
		}
		outcome, err := u.send(ctx, send, languages[send.Sequence.Account()], facts.Sale, now)
		if err != nil {
			errs = append(errs, err)
		}
		counted[outcome]++
	}

	u.logger.InfoContext(ctx, "a round of the marketing mails", slog.Int("started", len(decided.Started)),
		slog.Int("ended", len(decided.Ended)), slog.Int("skipped", len(decided.Skipped)),
		slog.Int("held", decided.Held), slog.Int("sent", counted[mailings.Sent]),
		slog.Int("failed", counted[mailings.Failed]), slog.Int("bounced", counted[mailings.Bounced]),
		slog.Int("unaddressed", counted[unaddressed]))
	return errors.Join(errs...)
}

// What the round read, once.
func (u UseCase) read(ctx context.Context, now time.Time) (rounds.Facts, error) {
	facts := rounds.Facts{Now: now, Members: map[audiences.Name]audiences.Members{}}
	var err error
	if facts.Scenarios, err = u.ports.Scenarios.All(ctx); err != nil {
		return rounds.Facts{}, fmt.Errorf("failed to read the scenarios: %w", err)
	}
	if facts.Sale, err = u.ports.Sale.Sale(ctx); err != nil {
		return rounds.Facts{}, err //nolint:wrapcheck // the adapter names it.
	}
	everyone := cpcolls.NewSet[AccountID]()
	for _, scenario := range facts.Scenarios {
		if _, read := facts.Members[scenario.Audience()]; read || !scenario.On() {
			continue
		}
		audience, ok := u.ports.Audiences[scenario.Audience()]
		if !ok {
			return rounds.Facts{}, fmt.Errorf("%w: %s, of the scenario %s", audiences.ErrUnknownAudience,
				scenario.Audience(), scenario.Name())
		}
		members, err := audience.Members(ctx, now)
		if err != nil {
			return rounds.Facts{}, fmt.Errorf("failed to read the audience %s: %w", scenario.Audience(), err)
		}
		facts.Members[scenario.Audience()] = members
		for account := range members {
			everyone.Add(account)
		}
	}
	if facts.Running, err = u.ports.Sequences.Running(ctx); err != nil {
		return rounds.Facts{}, err //nolint:wrapcheck // the store names it.
	}
	for _, sequence := range facts.Running {
		everyone.Add(sequence.Account())
	}
	if facts.LastEnded, err = u.ports.Sequences.LastEnded(ctx); err != nil {
		return rounds.Facts{}, err //nolint:wrapcheck // the store names it.
	}
	if facts.LastMailed, err = u.ports.Mailings.LatestByEntry(ctx); err != nil {
		return rounds.Facts{}, err //nolint:wrapcheck // the store names it.
	}
	if facts.Mailed, err = u.ports.Mailings.LatestSince(ctx, now.Add(-rounds.Cap)); err != nil {
		return rounds.Facts{}, err //nolint:wrapcheck // the store names it.
	}
	out, err := u.ports.OptOuts.All(ctx)
	if err != nil {
		return rounds.Facts{}, fmt.Errorf("failed to read the accounts out of the marketing mails: %w", err)
	}
	facts.OptedOut = cpcolls.NewSet(out...)
	var asked []AccountID
	everyone.ForEach(func(account AccountID) { asked = append(asked, account) })
	leaving, err := u.ports.Leavers.Leaving(ctx, asked)
	if err != nil {
		return rounds.Facts{}, fmt.Errorf("failed to read the accounts leaving: %w", err)
	}
	facts.Leaving = cpcolls.NewSet(leaving...)
	return facts, nil
}

// unaddressed is a step skipped for an account with no address: no mail, no outcome kept.
const unaddressed mailings.Outcome = "unaddressed"

// errKeptAlready: another round kept the step's mail.
var errKeptAlready = errors.New("the step's mail was kept already")

// send keeps the step's mail and moves the sequence on in one transaction, then sends it: a crash between the two
// loses the mail, and none is ever sent twice.
func (u UseCase) send(
	ctx context.Context, send rounds.Send, language scenarios.Tag, sale *sales.Sale, now time.Time,
) (mailings.Outcome, error) {
	account, steps := send.Sequence.Account(), send.Scenario.Steps()
	moved := send.Sequence.Moved(now, steps)
	address, ok, err := u.ports.Addressees.Email(ctx, account)
	if err != nil {
		return "", err //nolint:wrapcheck // the adapter names it.
	}
	if !ok {
		return unaddressed, u.ports.Sequences.Save(ctx, moved) //nolint:wrapcheck // the store names it.
	}
	bounced, err := u.ports.Bounces.Bounced(ctx, address)
	if err != nil {
		return "", err //nolint:wrapcheck // the store names it.
	}
	if bounced {
		return mailings.Bounced, u.ports.Sequences.Save(ctx, send.Sequence.Closed(sequences.Bounced, now)) //nolint:wrapcheck // the store names it.
	}

	words, read, err := send.Scenario.Words(send.Sequence.Step(), send.Kind, language)
	if err != nil {
		return "", err //nolint:wrapcheck // the scenario names it.
	}
	key, err := u.ports.Keys.KeyFor(ctx, account)
	if err != nil {
		return "", err //nolint:wrapcheck // the store names it.
	}
	id := u.ids.NewMailID()
	composed, err := u.letterhead.Links.Compose(mails.Letter{
		Words: words, Kind: send.Kind, Items: send.Items, More: u.ports.Audiences[send.Scenario.Audience()].More(),
		Sale: sale, Mail: id, Key: key, Now: now,
	})
	if err != nil {
		return "", err //nolint:wrapcheck // the composer names it.
	}

	mailing := mailings.New(id, send.Sequence, send.Kind, read, send.Items, now)
	err = u.transactioner.InTx(ctx, func(ctx context.Context) error {
		kept, err := u.ports.Mailings.Keep(ctx, mailing)
		if err != nil {
			return err //nolint:wrapcheck // the store names it.
		}
		if err := u.ports.Sequences.Save(ctx, moved); err != nil {
			return err //nolint:wrapcheck // the store names it.
		}
		if !kept {
			return errKeptAlready
		}
		return nil
	})
	switch {
	case errors.Is(err, errKeptAlready):
		// Its step went already: the sequence was moved on, and no mail is sent twice.
		return "", u.ports.Sequences.Save(ctx, moved) //nolint:wrapcheck // the store names it.
	case err != nil:
		return "", fmt.Errorf("failed to keep the mail of %s in %s: %w", account, send.Scenario.Name(), err)
	}

	_, err = u.ports.Mailer.Send(ctx, cpmail.Mail{
		From: u.letterhead.From, To: address, ReplyTo: u.letterhead.ReplyTo, Subject: composed.Subject,
		Text: composed.Text, HTML: composed.HTML, Headers: composed.Headers,
	})
	outcome := mailings.Sent
	switch {
	case errors.Is(err, cpmail.ErrBounced):
		outcome = mailings.Bounced
		err = errors.Join(u.ports.Bounces.Keep(ctx, address, account, now),
			u.ports.Sequences.Save(ctx, moved.Closed(sequences.Bounced, now)))
	case err != nil:
		outcome = mailings.Failed
		err = fmt.Errorf("the mail %s to %s in %s was not sent, and will not be again: %w", id, account,
			send.Scenario.Name(), err)
	}
	if settled := u.ports.Mailings.Settle(ctx, id, outcome); settled != nil {
		err = errors.Join(err, settled)
	}
	u.logger.InfoContext(ctx, "a marketing mail", slog.String("mail", id.String()), slog.String("account", account.String()),
		slog.String("scenario", string(send.Scenario.Name())), slog.Int("step", send.Sequence.Step()+1),
		slog.String("version", string(send.Kind)), slog.String("language", string(read)),
		slog.String("outcome", string(outcome)))
	return outcome, err
}

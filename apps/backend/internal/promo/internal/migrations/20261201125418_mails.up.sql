-- The marketing mails' scenarios, one document each, read whole and saved whole as the operator edits them: an
-- audience (code), on or off, the re-entry, and the steps, each a wait and a mail in four versions per language. The
-- document is promo.v1.Scenario as protojson.
CREATE TABLE scenarios (
    name     text        PRIMARY KEY CHECK (name ~ '^[a-z0-9-]{1,40}$'),
    document jsonb       NOT NULL,
    saved_at timestamptz NOT NULL
);

-- A player's way through a scenario, one row per account and scenario run: when it started (its oldest item's
-- moment) and when the round started it, the step it waits on and the moment that step's wait counts from, and when
-- and why it ended.
CREATE TABLE sequences (
    sequence_id uuid        PRIMARY KEY,
    account_id  uuid        NOT NULL,
    scenario    text        NOT NULL REFERENCES scenarios (name),
    started_at  timestamptz NOT NULL,
    entered_at  timestamptz NOT NULL,
    step        integer     NOT NULL CHECK (step >= 0),
    waits_from  timestamptz NOT NULL,
    ended_at    timestamptz,
    end_reason  text        CHECK (end_reason IN ('finished', 'left', 'opted_out', 'bounced', 'leaving', 'step_removed')),
    CHECK ((ended_at IS NULL) = (end_reason IS NULL))
);

-- One running sequence per account and scenario.
CREATE UNIQUE INDEX sequences_running ON sequences (account_id, scenario) WHERE ended_at IS NULL;
CREATE INDEX sequences_ended ON sequences (account_id, scenario, ended_at) WHERE ended_at IS NOT NULL;

-- Each marketing mail, kept before it is sent, keyed by its sequence and its step: none is sent twice, and a crash
-- between the two loses one. Its id is the m of its links. Its items are what it was about, as the audience named
-- them, [{"id", "name"}].
CREATE TABLE mailings (
    mail_id     uuid        PRIMARY KEY,
    sequence_id uuid        NOT NULL REFERENCES sequences (sequence_id) ON DELETE CASCADE,
    step        integer     NOT NULL CHECK (step >= 0),
    account_id  uuid        NOT NULL,
    scenario    text        NOT NULL,
    version     text        NOT NULL CHECK (version IN ('one', 'several', 'saleOne', 'saleSeveral')),
    language    text        NOT NULL,
    items       jsonb       NOT NULL,
    kept_at     timestamptz NOT NULL,
    outcome     text        NOT NULL DEFAULT 'kept' CHECK (outcome IN ('kept', 'sent', 'failed', 'bounced')),
    clicked_at  timestamptz,
    UNIQUE (sequence_id, step)
);

-- The cap reads each account's latest mail, the operator's list the latest first.
CREATE INDEX mailings_account ON mailings (account_id, kept_at);
CREATE INDEX mailings_kept ON mailings (kept_at);

-- Every address Cloudflare answered as a permanent bounce, in lower case, with the account whose mail bounced: it
-- gets no marketing mail again, and leaves with its account.
CREATE TABLE bounced (
    address    text        PRIMARY KEY,
    account_id uuid        NOT NULL,
    bounced_at timestamptz NOT NULL
);

CREATE INDEX bounced_account ON bounced (account_id);

-- The first scenario: a flag approved and never paid for. On at once: the owner chose no dry run, and every account
-- whose flag waits, from the last 30 days, is mailed at the first round.
INSERT INTO scenarios (name, document, saved_at) VALUES ('flag-waiting', $document$
{
  "name": "flag-waiting",
  "audience": "flag-waiting",
  "on": true,
  "reenterAfter": "604800s",
  "steps": [
    {
      "wait": "7200s",
      "words": {
        "en": {
          "one": {
            "subject": "{flag} is waiting!",
            "headline": "{flag} is waiting!",
            "line": "Approved. Pay and it goes on the map at its capital.",
            "button": "Open my flag",
            "fine": "Until it's paid, another player can take the name."
          },
          "several": {
            "subject": "Your flags are waiting!",
            "headline": "Your flags are waiting!",
            "line": "Approved. Pay and they go on the map at their capitals.",
            "button": "Open",
            "fine": "Until they're paid, other players can take the names.",
            "more": "and {flags.more} more"
          },
          "saleOne": {
            "subject": "−{sale.percent}% on {flag}",
            "headline": "−{sale.percent}% on {flag}",
            "line": "Approved. Pay and it goes on the map at its capital. The sale ends in {sale.endsIn}.",
            "button": "Open my flag",
            "fine": "Until it's paid, another player can take the name."
          },
          "saleSeveral": {
            "subject": "−{sale.percent}% on your flags",
            "headline": "−{sale.percent}% on your flags",
            "line": "Approved. Pay and they go on the map at their capitals. The sale ends in {sale.endsIn}.",
            "button": "Open",
            "fine": "Until they're paid, other players can take the names.",
            "more": "and {flags.more} more"
          }
        }
      }
    },
    {
      "wait": "259200s",
      "lastCall": true,
      "words": {
        "en": {
          "one": {
            "subject": "Claim {flag} before someone else does",
            "headline": "Claim {flag} before someone else does",
            "line": "Approved. Pay and it goes on the map at its capital.",
            "button": "Open my flag",
            "fine": "Until it's paid, another player can take the name."
          },
          "several": {
            "subject": "Claim your flags before someone else does",
            "headline": "Claim your flags before someone else does",
            "line": "Approved. Pay and they go on the map at their capitals.",
            "button": "Open",
            "fine": "Until they're paid, other players can take the names.",
            "more": "and {flags.more} more"
          },
          "saleOne": {
            "subject": "Last day: −{sale.percent}% on {flag}",
            "headline": "Last day: −{sale.percent}% on {flag}",
            "line": "Approved. Pay and it goes on the map at its capital. The sale ends in {sale.endsIn}.",
            "button": "Open my flag",
            "fine": "Until it's paid, another player can take the name."
          },
          "saleSeveral": {
            "subject": "Last day: −{sale.percent}% on your flags",
            "headline": "Last day: −{sale.percent}% on your flags",
            "line": "Approved. Pay and they go on the map at their capitals. The sale ends in {sale.endsIn}.",
            "button": "Open",
            "fine": "Until they're paid, other players can take the names.",
            "more": "and {flags.more} more"
          }
        }
      }
    }
  ]
}
$document$, now());

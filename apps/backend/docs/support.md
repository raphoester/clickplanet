# Support (`internal/support/`)

What a player sends the operator (a suggestion, a bug report, a report of another player), the operator's answers by
email, the player's replies, and the letters the operator writes first. It tells one event, `PlayerReported`, and
answers `DecideReport` to close a report. An automatic closure carries its decision id so the operator can inspect the evidence. A person replacing that closure clears the link. The temporary `LinkReportDecisions` call only fills a missing link on an existing closure with the same outcome and comment. Support asks player for names and addresses, never auth.

## Notes

A note is a suggestion or a bug report.

- **A note has one shape, whatever its kind.** `kind` is a label and nothing depends on it. A thing that needs a field
  of its own is a concept of its own, with its own table, as a player report is.
- **Every note carries the page's diagnostics** (the build, the viewport, the graphics card as WebGL names it, and the
  server-read User-Agent). **Nothing in them is trusted**: the page writes them, so they help read a note and decide
  nothing. A page cannot read `chrome://gpu`; the WebGL names are what it can read.
- **A note's text keeps its lines**, which a chat message's does not.
- **A note is anonymized, never deleted.** The text is worth keeping; who sent it is the personal part. Anonymizing
  blanks the account and the reply address, and keeps the diagnostics, files and text: a device with no account
  describes no person. It happens 90 days after the note (`support.retention`) and at `PlayerForgotten`. **What stays
  is free text and files**: a player who wrote a name or showed one left it there. The privacy page says so.
- **No IP address is kept.** The account is enough to find a player again; the limiters hold the IP in memory only.
- **Nothing of a note is pushed.** No event tells a note: the operator asks.
- **Limits, in memory** (a restart forgets them): three sends at once, then one a minute per address; ten notes a day per
  account and per address together, so neither a new guest on one network nor one account on many networks sends more.
- **The session check runs before the limiter.** The page answers a refused token by minting and sending again, and that
  first try must not cost a send.

## The files a note carries

- **The files are in an S3 bucket (Cloudflare R2), never on the server.** The box has little memory and disk, Cloudflare
  cuts a proxied body at 100 MB, Caddy passes Connect routes alone, and the operator reads on a loopback listener.
- **The files first, the note after**, so a note never reaches the operator without the files that explain it. The page
  puts each file straight in the bucket through a signed link; no byte passes through the server.
- **The server reads each file's type and size from the bucket**, never from the page.
- **A file's id is a random UUID, not a v7**: it is the only thing that lets a note name a file, so only the page that
  uploaded it may know it.
- **SVG is not taken**: it can run scripts.
- **The bucket never holds more than `maxStoredBytes`** (9 GiB, under R2's free 10 GB). **Every signed link takes its room
  first**, whether its file comes or not, since a link cannot be taken back. One advisory lock for the whole table, so
  two links never both take the last room.
- **A file no note named in a day is deleted.** `keepUnsent` must outlast `uploadTTL`, or the boot is refused: a file
  deleted while its link still works could come back with no room taken.
- **A note keeps its files for good**, anonymized or not. Decided 2026-10-14.
- **Known risks**: a picture or a video can show who sent it, and nothing blanks that; R2's request fees are not capped
  (a link can be used again until it expires); a full bucket stays full until the operator deletes files or raises the
  cap.
- **Switch the files off only once no note carries one**: `ListNotes` fails on a note with a file when the bucket is off.

## The address a note is answered at

- **Every new note has an address**: the one the page sends, or else the account's verified one, which support asks
  player for. A note with neither is refused, and the page shows its email field.
- **The address is blanked with the account** when the note is anonymized.

## Answering a note

- **What is said after a note is its conversation, a concept of its own**: the operator's answers, the player's replies,
  and the last close.
- **Mailed, then kept.** A mail that did not go keeps nothing (`Unavailable`), and the operator sends again. A mail that
  went and could not be kept would go twice if sent again.
- **The answer's Reply-To is the note's own address**, `support+<note id>@clickplanet.lol`, and each answer after the
  first is threaded (`In-Reply-To`, `References`), so the player's client keeps one thread.
- **An answer has no Unsubscribe**: it is not marketing. It wears the letterhead's letter.
- **"Open" means the player wrote last** (the note, or a reply after the last answer and the last close). The rule is the
  query's: no command needs it.

## Replies coming in

The mailroom Worker posts each mail sent to a `support+…` address to `POST /mailroom/replies` on the admin listener. The
Worker is a dumb pipe; **all reading is here, in Go**.

- **A bearer secret, compared in constant time.** A secret shorter than 32 characters refuses the boot; with none, no
  endpoint is mounted.
- **The answer codes drive the Worker**: 202 kept; 200 a stray mail, which the Worker forwards to the operator's
  mailbox; 413 past the size cap, a rejection for good; 500 not kept, so the sending server tries again.
- **A reply is kept once per Message-ID**, without the history it quotes.
- **A stray mail is kept nowhere here**: unreadable, a recipient that names no note, a note not kept, or an anonymized
  note. Why a forward and not a stray kept for the backoffice: [the mailroom](../../mailroom/docs/mailroom.md).

## Writing to a player first

The operator writes to a player first about a flag submission (to ask more, or to explain a verdict).

- **A letter is a concept of its own, not a kind of note.** A note's account is its sender; a letter's is the player
  written to.
- **One letter per submission.** A founder of two flags has two conversations, and a reply about one is never read as the
  other's. The rule is `NewDraft`'s, and a unique index holds it too. Two first mails at the same moment both go and the
  second is not kept: accepted, since one operator writes.
- **Support imports nothing of the flags module** and does not check that the submission exists.
- **A letter's Reply-To is `support+l-<letter id>@…`.** The `l-` tag means a letter's address never reads as a note's.
  A reply is offered to the letters first, then to the notes.
- **Mailed, then kept, and anonymized as notes are.** What was written stays, and so does the submission it is about.

## Player reports

- **A report is a concept of its own**, not a third kind of note: it names a second account, has a reason, and can be
  abused.
- **A report names the account, never a name.** A rename frees a name and another account can take it, so a report by
  name could land on the wrong player. Nothing checks that the account exists.
- **A report is forgotten, where a note is anonymized.** It names two accounts and its text is about the second one, so
  blanking one account would leave a text about a player.
- **A report is never deleted by age**, only forgotten with either account: the chat judge's evals need what it was
  asked. Notes and letters still use `support.retention` (90 days); reports do not read it.
- **No report of oneself.**
- **Distinct messages from the same player can be reported immediately, decided in `NewReport`.**
  The same reporter cannot report the same message twice; player-level reports with the same reason wait five minutes. The database holds no part of the rule, so
  two reports sent at the very same moment can both be kept. Accepted: a report does nothing by itself.
- **A report does nothing by itself, and nothing counts reports.** A guest account is free to make and countries are
  rivals, so a threshold would be a weapon. The operator and the chat's judge act on what was said, never on how many
  reported it.
- **The message id is not checked against the chat**: it is a pointer for the operator.
- **Every report kept is told (`PlayerReported`) through the outbox**, in the transaction that keeps it. The chat's judge
  hears it (see [Chat moderation](../../../docs/moderation.md)). Support never names the chat.
- **`InternalService/DecideReport` is keyed by the report's id**: a report decided already, by the operator or by the
  same call made before, keeps its decision, and the call answers with no error. The operator's
  `AdminService/DecideReport` still replaces any decision.
- **A report no longer kept is `FailedPrecondition`, never `NotFound`.** A caller reads only `FailedPrecondition` and
  `InvalidArgument` as a refusal for good, and tries any other error again, for a report that never comes back.

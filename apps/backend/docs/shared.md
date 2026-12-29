# Shared (`internal/shared/`)

The platform's packages. Every module may import them, and none holds a module's state.

## What goes here

- **A package belongs here when it would read the same in any other program, and two modules actually import it.**
  "Shared" names the symptom: a directory admitted on a weaker reading becomes a dumping ground. Code that one module
  uses stays in that module (the Turnstile client is `auth/internal/attestation/turnstile`).
- **A few packages are the game's own and still belong here**, because many modules read them and no module owns
  them: `cpflags` (the flags the game ships with, and the shape of a flag opened since), `cpboards` (the board assets), `cpterrain` (the immutable geometry shared by Planet and Void) and
  `cpletterhead` (the look of every mail). Reading `cpflags` is no dependency on the flags module, so it draws no arrow
  on the [context map](context-map.md).
- **`cpsessionverifier` knows `auth.v1.InternalService`, against the bar.** `cpbootstrap` builds it once per process and
  hands it to every module as `props.Sessions`. The other choice was one copy in each module, and a fix to one copy
  missed the others.
- **Every package here is prefixed `cp`, and a new one must be.** A call site then says the dependency is this layer's
  (`cptime.SystemClock{}`), and an unprefixed name in a module is that module's own package. The prefix also avoids
  collisions: `cptime` beside `time`, `cpconnect` beside `connectrpc.com/connect`. Name a package for what it is
  (`cpctx`), never "utilities for X".
- **There is no logging package, on purpose.** A constructor that logs takes the standard `*slog.Logger`. The old wrapper
  turned every structured value into a string. A slog handler is the way to change where logs go, and
  `slog.New(slog.DiscardHandler)` is the no-op logger.

## Decisions inside the packages

- **`cpcheckpoint` encodes trusted server snapshots.** Planet and Void each own their schema and version.
  The codec pools the zlib working space and checks the end of each stream before accepting a save.

- **`cpbootstrap` knows nothing about this game.** It builds each module, mounts what the modules claimed and serves.
  The one thing it builds for them is the click token's check, since every module verifies the token the same way (see
  [The composite layer](composite-layer.md)).
- **`cpsecrets` invents only values that never leave memory** (the player module's tag salt, the boot id). The click
  token's key is never invented: a key made up at boot could not verify a token minted before a restart (see
  [Sessions](sessions.md)).
- **`cpratelimit` keeps its buckets in this process**, like the tile map it protects: with one API instance, a shared
  counter buys nothing. It forgets a bucket that refilled to capacity, which is free: that bucket holds what a new one
  would.
- **`cpipscope` keys every throttle on the address over IPv4, and on its /64 over IPv6.** A subscriber gets at least a
  /64, so a bucket per IPv6 address lets one home connection pick a new address and get a new budget. The session token
  binds to the same unit. **Blocking does not use it**: the VPN and datacenter lists are exact prefixes, and widening a
  hit to its /64 would refuse neighbours.
- **`cpcolls.Set` is the only set: never a `map[T]struct{}` or a `map[T]bool`.** `make lint` refuses both outside
  `cpcolls` through [the conventions check](../tools/conventions). A nil `*Set` reads as empty.
- **`cpzernio` is generated: nothing in it is written by hand but its two config files.** `make zernio-spec` refreshes
  the OpenAPI document, and `make zernio` writes `client.gen.go`. The linters and `make deadcode` skip it by its
  generated header. It knows nothing of this game: the publishing module holds what is ours.
- **`cpopenai` sends strict JSON schemas to Responses with `store: false`.** One client serves the editor, narrator,
  name screening and arbitration. Each caller chooses its timeout and retry count. Permanent request errors and
  refusals have no retry. A provider failure never hands a request to the other provider. Only arbitration retains
  the raw reply. Public errors omit the request, response and key.
- **`cpanthropic` is dormant until explicitly selected.** Each caller sets the model, prompt and timeout, so one client serves calls of
  any length. **Log a failed call through `Redacted`**: the SDK's error holds the request it failed on, key and all.
- **`cps3` signs its links itself (AWS Signature Version 4), with no SDK, and knows keys, not files.** Each module keeps
  its objects under its own prefix and config block, which may name the same bucket.
- **`cpmail.ErrBounced` is a permanent bounce, apart from every other refusal.** Promo then never sends that address a
  marketing mail again; auth and support treat it as any failure.
- **`cprules` keeps named rule sets over a `default`, and knows no rule.** Each module hands it its parts, and keeps its
  fixtures, tests and migrations. A key the message no longer has is dropped on read. It replaced a copy of the same
  code in three modules.

## `cpscripts` and `cpphrases`: what the chat and the names refuse

- **A historic script is UTS #39's `Exclusion` type alone** (cuneiform, runes, Linear B…). `Obsolete` is left out on
  purpose: it holds letters people still type, like the Arabic tatweel (ـ). `Limited_Use` scripts are living, and pass.
  `make historic-scripts` vendors the list.
- **`cpphrases` folds the text and the phrase the same way**: decomposed (a fancy or fullwidth letter is its letter), no
  accent, lower case, a Cyrillic or Greek look-alike as the Latin letter it passes for, and no separator between letters.
- **Leetspeak folds the text alone**: "14 88" says "1488", and "Koala88" says nothing.
- **Each letter of a phrase takes one or more of itself, and the text's repeated letters are never collapsed.** So a
  slur with its letters doubled is found, and "Niger" does not match a phrase with a double g.
- **The caller picks where a phrase may begin and end.** `InWords`, for sentences: a phrase starts where a word does
  ("snigger" passes); a phrase of one word takes any ending; any other phrase is whole ("white power" does not match
  "the white powers of Europe", and "1488" does not match "14880"). `Anywhere`, for a name, which is one word ("xXHitlerXx" is found).
  A phrase that folds to nothing is dropped, since it would match every text.

## `cpletterhead`: the look of every mail

- **It holds no rule and no words but the game's name.** Each caller passes its words, already in its language.
- **Its colours are copied by hand from `packages/ui/src/tokens.css` into `colors.go`**, since the backend cannot read the
  page's files ([Independence of the apps](../../../docs/app-independence.md)). Change a colour there, change it here.
  The sale's mixes of gold are worked out too, since a mail client draws no `color-mix()`.
- **It draws the way mail clients draw**: tables and inline styles, 600 px wide at most, no web font, no script, no
  `<link>`, alt text on every picture, and a plain-text twin always. **The hard shadow is a thicker bottom border**,
  since a `box-shadow` is not drawn everywhere.
- **The wordmark is a picture**, since Gmail draws no web font. The page's `npm run mail:wordmark` draws it into its
  content-addressed files, kept for good. `wordmark.go` holds its URL and size, written by hand.
- **A letter (a sign-in code, a support answer) has no Unsubscribe**: it is not marketing. A card's footer, with the
  Unsubscribe link, is there only when the caller gives one.
- **`cmd/letterhead`** writes each shape of mail, or sends it to one address, to look at it in real mail clients.

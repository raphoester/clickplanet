# Player (`internal/player/`)

Who an account is to the other players: its username or guest code, its color, whether it is an admin, who is
playing now, when a player was last seen, the names it left, the language it reads, and whether its player asked to
delete it. What an account did and earned is [Progression](progression.md).

## Its place among the modules

- **Player is the other modules' one source on an account; auth is player's detail.** Only player and alerts hear or
  ask auth (alerts needs it for a Discord join's token), and the connector asks it for a bearer token's operator.
  `TestOnlyPlayerAlertsAndTheConnectorSpeakAuthsLanguage` pins it. So a change in auth touches one module, not ten.
- **Player is upstream of every game module, and progress lives in progression.** The whole game asks player who a
  player is, while progress hears the whole game. Held together, they made cycles (see [Why a module of its
  own](progression.md#why-a-module-of-its-own)).
- **Every event player tells goes through its outbox, in the transaction of what it tells.** A lost event would leave
  a module disagreeing with player for good.
- **No foreign key to `auth.accounts`.** Each module owns its schema; an event is how a deletion crosses.

## Usernames

- **`players.NameOf` is the rule, and it checks only a name being given.** A name kept before stays; the daily audit
  handles it (see [Chat moderation](../../../docs/moderation.md)).
- **3 to 15 characters, counted in code points after NFC**, as postgres' `char_length` counts, so Go and the table
  agree. The name is put in NFC and trimmed of U+0020 at its ends, nothing else; it keeps the case typed.
- **Only letters of any script, combining marks after a letter (3 in a row at most), decimal digits, `_`, and single
  U+0020 spaces.** So emojis, punctuation, symbols and every other space are refused. Invisible characters that Unicode
  counts as letters or marks (Hangul fillers, variation selectors) are refused by name. Letters of historic scripts
  (`cpscripts.Historic`: cuneiform, hieroglyphs, runes) are refused, because players used them for spam.
- **A slur or a Nazi reference is refused anywhere in the name, however it is spelled** (`players.DefaultBannedNames`,
  matched `Anywhere`). A name is one word with no sentence around it, so "Hitler" alone is refused here, though the
  chat lets it pass in a sentence. Plain words hidden inside others (`nazi` in `Nazir`) and bare numbers (`88`) are not
  listed: the audit renames what the list misses. The error never says the phrase.
- **One script per name**, or a mix that UTS #39 calls highly restrictive (Latin with Han and Kana, Han with
  Bopomofo, Han with Hangul). This stops one lookalike letter swapped in (`Adа`, with a Cyrillic `а`).
- **Known risk: a name wholly in a script that looks like another** (`Аԁа`, all Cyrillic) can live beside `Ada`. The
  fix is the UTS #39 skeletons (`confusables.txt`, vendored by a make target) folded into the unique key. Nothing on
  screen tells the two apart.
- **No name may start with `guest_` once folded**: the chat writes that before every guest's name. The fold also
  catches `ＧＵＥＳＴ_x` and `gueſt_x`.
- **Usernames are unique ignoring case, by NFKC_Casefold, computed in Go and stored in `profiles.name_folded`.**
  Postgres' `lower()` depends on the database's locale and does not fold `ß` or full-width letters, so an index on it
  would disagree with Go. Uniqueness is the unique index on `name_folded`, not a read before the write, so two players
  who ask for one name at once cannot both get it.
- **The table's `CHECK` holds only what it can say without the locale**: the length, NFC, the spaces, the ASCII
  classes, the controls and invisible format characters, and the `guest_` prefix. Letter categories and scripts are
  Go's alone, since postgres' regex classes depend on the locale.
- **Only a linked account may hold a username.** `SetName` checks the name first (no call for a name nobody may hold),
  then asks auth on every call, because an account links at any time and names change rarely. A failure to ask auth is
  an error, never read as a guest.
- **A player changes its name at most once every 7 days**, so a name chosen to pass for another player must be kept.
  The first name is free: a name drawn at sign-in, or the first `SetName` of an account with no profile, starts no
  wait. The 7 days live only in `players.NameChoice`: `GetProfile` asks it through a port, not in SQL. Two `SetName`
  calls at the same moment can both pass; the last one saved wins.
- **A signed-in account with no username gets one drawn** (`BraveFox42`) on `auth.v1.SignedIn`, so every signed-in
  player has a name. `CreateProfile` refuses an account that has a profile, so it never replaces a name the player
  chose at the same moment. The generator's test reads every name it can draw against `NameOf`.
- **`CreateProfile` raises no error inside its transaction**: it inserts with `ON CONFLICT DO NOTHING`, then reads to
  tell `ErrProfileExists` from `ErrNameTaken`. A unique violation would abort the transaction, and the next draw could
  not run in it.
- **An account with a profile is a player.** `PlayerCreated` is told in the transaction that makes the profile, once
  per profile.
- **The operator's rename (`AdminService/RenamePlayer`) keeps every rule but the wait, and clears the wait**: it was
  not the player's choice. It needs a reason, and is kept in `player.renames` for 90 days with the operator, for the
  moderation history. It keeps no past name (below). Nothing pushes it: the chat names a sender when it shows a
  message, and the roster takes it at the player's next announce.

## Colors, guest codes and admins

- **A color is a `player.v1.NameColor` number, stored as is: never renumber or reuse a value.** The proto enum is the
  list. Only a username has a color; the page draws a guest grey whatever it holds.
- **`SaveProfile` never writes the color or `admin`**, so a rename keeps both.
- **A guest code is 6 hex characters, unique, drawn the first time an account is shown, and kept until the account
  goes.** It does not change with the network and says nothing of the account or its address. A linked account keeps
  it until it picks a name.
- **An admin is `player.profiles.admin`, which the game never sets.** It is read when a message is shown, not stamped
  on it, so a player that stops being an admin stops looking like one on what it said. Only a username can be an admin.

To make a player an admin, on the VPS in `/opt/clickplanet/deploy/vps`:

1. Read the id:
   `docker compose exec postgres psql -U clickplanet -c "SELECT account_id, name FROM player.profiles WHERE name = 'TheUsername'"`.
2. Check that it is the player you mean.
3. Write by the id:
   `docker compose exec postgres psql -U clickplanet -c "UPDATE player.profiles SET admin = true WHERE account_id = '<account_id>'"`.

Act on the id, never the name: a rename frees a name, and another account can take it between the read and the write.

## Reads of a player

- **The account id is the only thing that names a player.** A chat line, a roster line and a standing each carry it,
  so a card opened from one is that account's. A rename frees a name, and its next holder would get the first one's
  card.
- **Every read answers one `player.v1.Player`, with no badge.** Streaks and worn titles are progression's
  `GetBadges`, which the page reads beside the name.
- **`IntroducePlayer` writes; `GetPlayers` and `GetNameplates` do not.** `IntroducePlayer` gives a guest its code the
  first time it is shown (the chat about to show a sender, the roster's announce), so the chat and the roster show one
  name. `GetPlayers` is a pure read that draws no code, so a read path never writes. That is why both exist.
- **The page reads every name by account id from `GetNameplates`**, not from copies in the chat's or scoring's
  answers. When those answers carried names, every board waited on player and a change of `Player` touched both. Their
  old name fields are `reserved`. `GetNameplates` runs `GetPlayers`' own query, so a name draws the same everywhere.
  It answers `no-store`: the page is the cache, and an answer kept on the way could undo a rename the page learned of.
- **An account the others may not name is left out, never an error**: unknown, never shown, deleted, or asked
  deleted. The caller decides what stands in its place (the page draws `[deleted]`).
- **`created_at` is auth's, so only `GetPlayer` (one card) asks auth for it.** The bulk reads answer 0 rather than ask
  auth on every message and board.
- **`GetPlayerByName` matches the whole name by its fold, through the unique index**, for a player's shared address.
  It never answers a guest or an account asked deleted.
- **`SearchPlayersByEmail` shows players' addresses to the operator and to Claude**: the admin gate's log keeps the
  text searched, never the answer. Player keeps no address; it asks auth.
- **The tag (a salted hash of the address) never leaves the server**: it only caps the roster's visits per address.
  No address, and no hash of one, is on a roster line.

## Who is playing

- **A temporary allegiance overrides the country on the same roster line.** Planet sends the
  active assignments at startup and after changes. Updates run outside the map lock. They can
  be combined and retried. They never extend a visit. An announcement cannot grant an event flag.

- **The roster lives in memory only.** A visit counts for 90 s (`presence.TTL`), so a hidden tab whose timers fire
  once a minute stays on; the page announces every 30 s. A restart empties it, and the pages fill it again within one
  interval.
- **A visitor with no click token is not listed**: announcing must not cost a Turnstile mint.
- **One line per account**, so the tabs and devices of one player are one line. A line's `key` says nothing of the
  account; its `account_id` says which player it is.
- **Caps against a script that mints accounts**: 10 accounts per tag (a new one pushes out the oldest) and 10,000 in
  all (a new one is not recorded).
- **A sign-in, a new name, a sign-out and a deletion change the roster at once, with no announce.** The page drops its
  click token on each, and the next waits for a click, so waiting for an announce left a stale guest line, or two
  lines, for up to 90 s.
- **A stream subscriber 256 changes behind is closed, not skipped.** A skipped change would leave its roster wrong
  for good; a closed stream reconnects and starts from the whole roster. The snapshot and the subscription are taken
  under one lock, so nothing is lost between them.
- **When a player was last seen is a read projection (`player.last_seen`)**. The player card shows it, and the clash
  reconciler reads it over loopback when there is no current visit. An announce writes it only when the time kept is
  more than a minute old, so a player online costs one write a minute. Only named accounts are written. The visit is
  recorded before the write and kept if the write fails, so the roster never waits on postgres.

## The names a player left

**A card shows the last 5 usernames a player chose to leave**, so the others can tell who a player was: one that took
a name to pass for another, or a rival back under a new name.

- **Kept from an event, after the save.** `SetName` tells `NameLeft` through the outbox in the save's transaction, and
  player hears it itself. So the save never waits on the history or fails with it, and a refused name tells nothing.
  It is the one player event that carries a name: once it is told, the profile no longer holds the old one.
- **An event for an account forgotten since keeps nothing.** The card's query joins `profiles`, so a row that a race
  leaves for a deleted account is never shown.
- **An operator's rename keeps no past name.** The audit renames a name for its words, and a name taken off must not
  come back on the card. The operator reads every name an account held, renames included, with
  `AdminService/GetPlayer`.
- **Public and not audited**: the audit reads only the names held now. A bad name that a player held for its 7 days
  and then left shows until the account goes (see [Chat moderation](../../../docs/moderation.md#not-built-yet)).
- **Kept until the account is forgotten, with no retention**: a name changes once every 7 days at most.

## The language an account reads

**Player keeps the language each signed-in account reads the game in**, so a module can write to the account away from
the page (promo's emails) in that language.

- **Why player**: it is per account, and player already tells the other modules what they need of an account, so none
  asks auth. Nothing else in player reads it: a concept of its own, with its own store and forget.
- **The tag is the page's own code** (its catalogue file's name, what `Accept-Language` sends), so a reader picks its
  words with no mapping table.
- **A language added to the page needs its tag in `languages.Tags` and an `ALTER TYPE language_tag ADD VALUE`
  migration.** Until then the server refuses it, and the account keeps the one it had.
  `TestTheTableKeepsExactlyThePagesLanguages` pins the list to the enum.
- **Signed-in accounts only**: a guest has no address to write to, and `Accept-Language` says its language on every
  call. The check is the token's `linked` claim, with no call to auth.
- **A pick in the settings is never replaced by the browser's language**, so a phone with no pick cannot undo a pick
  made on a computer. The read, decision and write run under an advisory lock per account, so two pages at once
  cannot undo a pick either.

## What player tells the others

- **`PlayerSignedIn` is told on every sign-in; `PlayerCreated` once per profile.** Missions pays a guest's finished
  missions at its sign-in, so it needs every one: a switch to another account, and a sign-in where no name could be
  drawn, too.
- **`PlayerNamed` carries no name.** Its listeners (alerts, clips) ask `GetPlayers` for the name now, so two events
  close together, or one told twice, leave each with the latest.
- **`PlayerLeaving` and `PlayerReturned` are told for every decision, applied or not.** They come on two streams, so a
  listener keeps the latest by `decided_at` and needs every one to do so.
- **`PlayerForgotten` is told for every account auth deletes, even one player kept nothing about**: a guest with no
  profile can still have takes, stats or missions in other modules.
- **`GetLeaving` answers which accounts are leaving now**, for promo: its own record of `PlayerLeaving` misses the
  accounts asked deleted before it listened.

## An account asked deleted

**Auth keeps an account its player asked to delete for 30 days; to every other player it is deleted at once** (see
[Auth](auth.md)). Player decides it, since every name another player reads comes from here, and tells each decision so
progression and scoring hide the account too.

- **The latest decision wins** (`Departure.Decided`): the request and the restore come on two streams, in any order,
  maybe twice. A decision with no time is refused, so a broken event is buried rather than read as the oldest.
- **`GetNameplates`, `GetPlayers`, `GetPlayer` and `GetPlayerByName` leave a leaving account out, exactly as a deleted
  one.** Nothing is deleted, so a restore shows it again as it was. The caller's own reads and the operator's still
  see it.
- **The roster drops it at the request**: its sessions are gone, so it would only age out.

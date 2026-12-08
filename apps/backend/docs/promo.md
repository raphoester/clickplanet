# The promo module (`internal/promo/`)

**Promo is how the game reaches out: a battle's teaser, and the marketing emails.** The emails are concepts of their
own beside the teasers, and share no type with the cards. Their design is the root's [Marketing
emails](../../../docs/emails.md); what is built is [The marketing emails' consent](#the-marketing-emails-consent) below,
and the engine that sends them, its scenarios, sequences, mailings and round, and each mail's funnel (sent → clicked →
Stripe's page opened → paid), in [The marketing mails](promo-mails.md).

**What the game shows of a battle before it starts: a teaser of cards, each a background and words over it.** The
cards are data, kept per rule set under the set's name, the way planet, the antibot and the offers keep their rules (the owner,
2026-11-05: "game modes and battle kinds should be represented as data"). A battle that plays `urf` is teased with
`urf`'s cards, whichever entry or season's finale plays it.

```
internal/promo/
  module.go                         Config (database, redis, backgrounds), NewModule: the server's
  job.go                            JobConfig, ListDue, PostTeasers: the teasers job's (cmd/teasers), see teasers-job.md
  internal/
    teasers/                        a battle's teaser as a post: when it goes out, its words, the post through
                                    publishing's InternalService (see teasers-job.md)
    teaser_job/                     the teasers job's alone, which the server never builds (see teasers-job.md)
    migrations/                     backgrounds, cards; optouts, keys, departures; scenarios, sequences, mailings,
                                    bounced (the mails', see promo-mails.md, with audiences/, scenarios/, sequences/,
                                    mailings/, bounces/, sales/, rounds/ and mails/)
    accounts/                       AccountID, IDOf: the account every concept of the emails names
    optouts/                        ErrGuest; MemoryStore behind the testing tag
      postgres_optout_store/        Keep (a second no keeps the first's time) and Forget
      usecases/set_emails_usecase/  the caller's own yes or no, a signed-in account only (the token's linked claim)
      usecases/set_emails_by_key_usecase/   the yes or no of the account a key names, with no token
      usecases/forget_optout_usecase/
    keys/                           Key, KeyOf (32 lowercase hex), ErrInvalidKey, ErrUnknownKey; MemoryStore (testing)
      postgres_key_store/           AccountOf (the account a key names) and Forget
      usecases/forget_key_usecase/
    departures/                     Departure, Decision (Leaves, Returns), Decided: the latest wins; StoreContractSuite
      postgres_departure_store/     Change under an advisory lock of promo's own, Forget
      inmemory_departure_store/     behind the testing tag
      usecases/decide_departure_usecase/  usecases/forget_departure_usecase/
    subscribers/                    player_leaving_subscriber, player_returned_subscriber, player_forgotten_subscriber,
                                    log_subscriber
    unsubscribecontroller/
      one_click_handler/            POST /promo/unsubscribe (RFC 8058), a plain handler on the public listener
    placeholders/                   RulePaths, BattlePaths, Battle, Played, Check, Fill: `{path}` in a card's words,
                                    filled with a value of planet.v1.Rules, of bonuses.v1.Rules (`bonuses.…`), of
                                    quizzes.v1.Rules (`quizzes.…`) or of the battle
      rpc_scoring_points/           a battle's points by its times, from scoring.v1.InternalService
    backgrounds/                    BackgroundID, MediaType, File, Rules (FileError), Background (Keep, TakeSnapshot),
                                    BackgroundSnapshot (Restore); the IDProvider port; fakes behind the testing tag
      s3_background_bucket/         the files, in the bucket under promo/backgrounds/<id>: upload links, what a file
                                    uploaded is, its deletion, and its public URL
      postgres_background_store/    Keep (a background kept again takes its new name) and Remove, refused while a card
                                    shows it
      uuid_id_provider/             a random UUID per background
      usecases/create_upload_usecase/   draws an id, checks the type and the size, signs the upload link
      usecases/keep_background_usecase/ reads the file back from the bucket, keeps the background with what it holds
      usecases/remove_background_usecase/ the row, then the file
    cards/                          SetName, Draft, Card, Deck (NewDeck, TakeSnapshot), DeckSnapshot; fakes behind the
                                    testing tag
      postgres_card_store/          Save: a set's cards replaced, in a transaction
      rpc_rule_sets/                the sets planet keeps and the values each plays, planet's, the offers' and the
                                    quizzes', from planet.v1, bonuses.v1 and quizzes.v1 InternalService
      usecases/save_cards_usecase/  checks the cards and that planet keeps the set, then replaces its cards
    promov1controller/              AdminService, PromoService and EmailService (bags), NewCacheInterceptor,
                                    NewSessionInterceptor (EmailService's)
      promoread/                    Filled: a card as players read it
      caller/                       AccountOf: the account the session interceptor read off the token
      get_emails_handler/emails_query/   PostgresQuery: whether the caller is in (no row means in)
      set_emails_handler/  stop_emails_handler/  resume_emails_handler/
      create_background_upload_handler/  keep_background_handler/  remove_background_handler/  save_cards_handler/
      list_backgrounds_handler/backgrounds_query/   PostgresQuery: the library, the newest first, with public URLs
      get_cards_handler/cards_query/   PostgresQuery: every set planet keeps, its cards as written and as read
      get_teaser_handler/teaser_query/ PostgresQuery: a battle's cards, filled
        rpc_gamemaster_battles/     the set and the times a battle plays, from gamemaster.v1.InternalService
      list_teasers_handler/teasers_query/   the battles to come with their cards, from gamemaster.v1's GetTimeline
      list_due_teasers_handler/due_teasers_query/   those within 36 hours no post teases, from publishing's ListPosts
      post_teaser_handler/          PostTeaser: the teaser's outcome on the wire
```

## A card

**A card is a background of the library, a headline and a line** (`cards.Draft`): a headline of 1 to 40 characters
and a line of 120 at most, both measured as written, and a set shows 0 to 5 of them, in order (`cards.NewDeck`, every
reason at once, `ErrInvalidCards`). **None is a set whose battles are not teased**: the client shows no teaser at all
with no cards (the owner: "If there is no carousel let's just not tease anything").

**Words name a rule's value with a placeholder**, `{path}`, the path of a field of `planet.v1.Rules` as protojson
writes it, of the bonuses' `bonuses.v1.Rules` under `bonuses.`, of the boxes' `boxes.v1.Rules` under `boxes.`, or of
the quizzes' `quizzes.v1.Rules` under `quizzes.`: `Clicks refill {clicks.tempo}× faster`,
`A box every {boxes.minInterval}` (`placeholders.RulePaths`, `Check`). **`bonuses.` is where the offers'
values sat in planet's rules** until they were a module of their own (2026-11-11), so a card written before reads as it
did. A `{bonuses.…}` reads the bonuses' set of the battle's name (`bonuses.v1.InternalService/GetRuleSet`), every other
path planet's, the wallet's `charges.*` included; a set the module keeps none of fills no `{bonuses.…}` (`ErrNoValue`). A
`{boxes.…}` and a `{quizzes.…}` read the boxes' and the quizzes' sets the same way (`boxes.v1` and
`quizzes.v1.InternalService/GetRuleSet`). The quiz's values were `{bonuses.quiz.…}` until 2026-11-13, and no card named
one; the boxes' were `{bonuses.boxes.…}`, `{bonuses.offerTtl}`, `{bonuses.missRetry}`, `{bonuses.activeWithin}` and
`{bonuses.welcome.…}` until 2026-11-15, and promo's migration `20261115104725_boxes_paths` renamed them in the stored
cards: `urf`'s `every {boxes.minInterval} to {boxes.maxInterval}` reads `every 30 s to 1 min` as before. **Only a number or a duration**: a boolean, a list (the toll's steps) or a whole
message reads as no word in a sentence, and is refused. A brace that opens or closes no placeholder is refused too.

**Words name the battle's points too** (`placeholders.BattlePaths`): `{battle.times}`, the battle's points' times (1
to 10), and `{battle.points.first}`, `{battle.points.second}`, `{battle.points.third}`, what the first three ranks of
its round score. `1st place wins {battle.points.first} points` reads `75` in a ×3 battle and `50` in a ×2 one, with
nothing to edit. A set's cards follow every battle that plays it, so the words never hold the number. **The lengths
count the placeholder as written**: `1st place wins {battle.points.first} points` is 43 characters, a line and not a
headline.

**The values are read when a player reads the cards, never written into them** (`placeholders.Fill`): a number with
no trailing zero (`3`, `0.2`), a duration in its largest whole unit (`1 h`, `2 min`, `90 s`, `500 ms`, `0 s`). A save
of the set in planet or in the offers, or of the battle's times in the schedule, shows on the next read, with no event and no lag. An earlier design rendered the words into the
images and re-rendered them on each rule change; the owner dropped it as over-engineered (2026-11-05).

**A set's cards are kept under its name**, and only for a set planet keeps (`save_cards_usecase` asks planet's
`GetRuleSetNames`, `ErrUnknownSet`). Cards kept for a set planet later deletes stay, read by nobody.

## The battle's points

**Scoring keeps the one table of points** (`books.points`: 25, 18, 15, 12, 10, 8, 6, 4, 2, 1, times the round's
`times`), and promo asks it (`scoring.v1.InternalService/GetRankPoints(times)`) rather than keeping a copy that would
drift the day scoring changes it. The gamemaster cannot answer the points: it only sends scoring the times, and scoring's
round does not exist before the battle starts, so `GetRound` cannot either. `GetRankPoints` is scoring's rule for any
times, not a read of a round.

## The backgrounds

**A library of images every set's cards pick from**, uploaded on the backoffice's Promo page, the clip videos' way
(see [Clip videos](clip-videos.md)): `CreateBackgroundUpload(content_type, size_bytes)` answers an id and a link, the
page sends the file there with one `PUT`, then `KeepBackground(background_id, name)` reads it back with a `HEAD` and
keeps the type and the size the bucket holds. **A JPEG, a PNG or a WebP of 2 MiB at most**
(`promo.backgrounds.maxBytes`), and a name of 1 to 100 characters. A card shows it cropped to a 3:4 portrait frame.

- **In the support module's bucket, `clickplanet-media`, under `promo/backgrounds/<id>`**, with the same key. **Public
  on `media.clickplanet.lol`**, which Cloudflare serves for `/promo/*` alone, cached a year: an id is drawn once and
  its file never changes, so a URL can be kept for good. The support files and the clip videos at the same bucket stay
  private (see `deploy/vps/README.md`, "Battle teasers"). `ListBackgrounds` and every card answer that public URL,
  never a signed link.
- **A background a card shows is not removed** (`ErrShown`, `FailedPrecondition`, naming the sets): the operator
  changes those cards first. The cards' foreign key holds it too.
- **A removal deletes the row, then the file**, so no card ever shows a file the bucket no longer holds. A file the
  bucket then will not delete stays there, listed nowhere; Cloudflare may serve a removed file from its cache for a
  while.
- **An upload never kept leaves its file in the bucket**, as a clip video's does.
- **Off** (`promo.backgrounds.enabled: false`), every background call is `FailedPrecondition` and the bucket block is
  not read. With no background no card can be saved, so no battle is teased.

## The teaser

**`promo.v1.PromoService/GetTeaser(battle_id)`, on the public router, is a battle's cards as players read them**: the
id the gamemaster's timeline names the battle by, its entry's id or `season-N/finale` for a season's finale. The query
asks the gamemaster what the battle plays (`gamemaster.v1.InternalService/GetBattle`: its set and its times), reads the
set's cards, asks planet and the offers what the set plays (`planet.v1` and `bonuses.v1` `InternalService/GetRuleSet`)
and scoring what each rank of a
round of those times scores (`scoring.v1.InternalService/GetRankPoints`), and fills them. It answers **no cards** for a
set with none, and **NotFound** for a battle the schedule does not hold. Never the set's name.

- **A card whose words no longer fill is left out**, logged at Error (`a teaser card does not fill`, with the set, the
  card and the battle), and the other cards still show: a rule renamed after the cards were written, or a value
  neither the set nor default holds. **A set planet no longer keeps teases nothing**, logged the same way.
- **A cached GET**: `NO_SIDE_EFFECTS`, so Connect sends it as an HTTP GET, and `NewCacheInterceptor` sets
  `Cache-Control: public, max-age=60, s-maxage=60`. A card, a rule or a battle's times changed reaches a page within a
  minute.

## The operator

`promo.v1.AdminService`, on the console and admin listeners (see [Operator tools](admin.md)), for the backoffice's
Promo page: `CreateBackgroundUpload`, `KeepBackground`, `ListBackgrounds`, `RemoveBackground` for the library;
**`GetCards`**, every set planet keeps with its cards as written and as players read them now (`filled`, or a
`problem` saying why not), and every placeholder of the rules with default's value as an example, for the page's
picker. **A set plays in no battle of its own**, so `GetCards` fills its cards as in an example battle of 3 times, the
Final Battle's (`example_battle`: its times, and each battle placeholder with its value there); and
**`SaveCards(rule_set, cards)`**, which replaces a set's cards (none removes them): `InvalidArgument` for cards the
rules refuse, `FailedPrecondition` for a set planet does not keep or a background not in the library.

## The teasers on TikTok and YouTube

**`promo.v1.AdminService/ListTeasers(within)` is each battle that starts within the window, by start, with its cards as
players read them now** (2026-11-09). Each `Teaser` is the id `GetTeaser` takes (the entry's, or the finale's round), the battle's start and end,
the schedule's words for it, its points' times, whether it is a season's Final Battle, and its cards, filled by the
teaser's own query (`teaser_query`). **A battle whose set has no card is left out**, as the game teases nothing of it,
and so is one the schedule dropped since its timeline was read. The battles come from the gamemaster's `GetTimeline`
(`teasers_query/rpc_gamemaster_timeline`): the ones the players see coming. `InvalidArgument` for a window of nothing,
or of more than a week. A read-only tool for Claude too (see [Claude as a connector](connector.md)).

**Promo posts each battle's teaser itself**, about a day before the battle, through the [publishing
module](publishing.md): a carousel of the cards on TikTok, a slideshow of them on YouTube. **`ListDueTeasers`** is the
battles within 36 hours that no post teases yet; **`PostTeaser(battle_id, photo_urls, video_url)`** checks the battle is
still due, writes the words, plans the slot and posts it, and answers posted, held, skipped, busy or failed. The
teasers job only renders the cards, which needs a browser, and uploads them. **The job is in this package too**, a
second root beside the module (`job.go`, `internal/teaser_job/`): its own binary, `cmd/teasers`. The clips job was the
same until 2026-12-02, and lives under `cmd/clips/internal/` now (see [Bounded contexts](bounded-contexts.md)). See [Battle teasers on TikTok and YouTube](teasers-job.md).

## The marketing emails' consent

**Slice 2 of [Marketing emails](../../../docs/emails.md), built 2026-11-30: the "no" and the links.** Every signed-in
player is in, the ones from before too, and nothing was backfilled: the owner chose an opt-out. Slice 3 (2026-12-01)
sends the mails and reads all of this: see [The marketing mails](promo-mails.md).

### The opt-out

- **No row means in** (`promo.optouts`, one row an account, with the time it said no), as the clips keep their own
  `opt_outs` (see [The players a clip names](clip-appearances.md)). Auth and player never hear of it: a module that
  sends nothing has no reason to know who said no.
- **`promo.v1.EmailService/GetEmails` and `SetEmails(on)`** are the caller's own, on the public router, with the
  identity token (`NewSessionInterceptor`, `Identified`): they write nothing but the caller's state, so a resumed
  session sends them with no Turnstile check. **A signed-in account only**: the token's `linked` claim, as player's
  `SetLanguage` reads it (see [Player](player.md)), with no call to auth; a guest has no address, and is
  `PermissionDenied` (`optouts.ErrGuest`). `SetEmails(false)` keeps a row (a second keeps the first one's time);
  `SetEmails(true)` deletes it. `GetEmails` is a query (`emails_query`), true with no row.
- **The page calls them** from the box at sign-in, left unticked (`SetEmails(false)` once the sign-in lands; a ticked
  box writes nothing, so a returning player who once said no stays at no), and from the switch in You (the frontend's
  [Sign-in](../../frontend/docs/sign-in.md#the-marketing-emails)).

### The key and the page a mail links to

- **The key** (`promo.keys`): random, one per account, never expiring, so the link names no account and works for
  good. 32 lowercase hexadecimal characters, 128 random bits (`keys.KeyOf` checks the shape; the table's check holds it
  too), unique. **It is drawn the first time a mail needs it**, by the round and by `PreviewMail` and `SendTestMail`
  (`draw_key_usecase`, see [The marketing mails](promo-mails.md#the-mail)).
- **`StopEmails(key)` and `ResumeEmails(key)` take no token: the key is the proof** (`set_emails_by_key_usecase`).
  Whoever holds the key, a forward of the mail included, may stop and resume that account's marketing emails, and
  nothing else: no link signs anyone in. `NotFound` for a key no account holds (never drawn, or forgotten with its
  account), `InvalidArgument` for one that is not a key's shape. The page that calls them is the frontend's
  `/emails?k=<key>` ([Pages and routes](../../frontend/docs/routes.md)): one button, never a stop on load, since mail
  scanners open links before people do.
- **The one-click unsubscribe (RFC 8058)**: every marketing mail will carry `List-Unsubscribe:
  <https://api.clickplanet.lol/promo/unsubscribe?k=<key>>` and `List-Unsubscribe-Post: List-Unsubscribe=One-Click`, so
  Gmail and Yahoo show their own Unsubscribe and post it from their servers. **`POST /promo/unsubscribe?k=` stops the
  mails whatever the body is, and answers 200 whether or not the key is known**, or is one (`one_click_handler`): the
  answer says nothing of which keys exist. A stop that was not kept (the database down) is a 500, logged, so the
  mailbox may try again. **A GET never unsubscribes**: it is a 303 to the page, `<httpServer.allowedOrigin>/emails?k=`,
  and its button. Another method is a 405. It is a plain handler on the **public** listener (`props.HTTP`, see [The
  composite layer](composite-layer.md)), not the admin one Stripe's webhook is on: Caddy routes `/promo/*` to it with no
  CORS (`deploy/vps/caddy/Caddyfile`), as no page calls it.

### An account asked deleted, and one forgotten

**Promo hears player's `PlayerLeaving`, `PlayerReturned` and `PlayerForgotten`, and so depends on player**
(`cmd/api/modules_test.go`'s `TestPromoHearsPlayerAndNoModuleSpeaksPromosLanguage`; see [Twenty bounded contexts, one
process](bounded-contexts.md)). Each listener takes a fact twice, late or out of order (see [The composite
layer](composite-layer.md#every-listener-takes-a-fact-twice-late-or-out-of-order)):

- **A leaving and a return are kept with the time each was decided at, and the latest wins** (`promo.departures`,
  `departures.Departure.Decided`, `promo-departures-leaving`, `promo-departures-returns`), as player, progression and
  scoring keep theirs. The time is the event's own `decided_at`, the moment player decided it. A fact told again is the
  same decision; a leaving heard after a later return, from the other stream, changes nothing; a return heard before
  its leaving is kept, and the leaving finds it later. `Change` reads, decides and writes under an advisory lock of
  promo's own (`0x70646570`), not the `0x64657061` the other three share. **The round reads it**: a leaving account gets no
  marketing mail. A decision with no time is refused (`departures.ErrNoTime`).
- **A forgotten account loses its opt-out, its key and its departure** (`promo-optouts-forgotten`,
  `promo-keys-forgotten`, `promo-departures-forgotten`), and its sequences, mailings and bounced addresses (see [The
  marketing mails](promo-mails.md#an-account-forgotten)), each deleting what is left, which is nothing the second time. A mail's link that named the key then reads as a key no account holds.
- **What stays uncertain, on purpose**: a leaving or a return told after the forget would keep a departure row again,
  for an account that no longer exists. It cannot come that late: the purge forgets an account 30 days after its last
  decision, and a fact is tried four minutes today, 24 hours at most once [How long a fact is
  tried](composite-layer.md#how-long-a-fact-is-tried) is built. Such a row names no address and would say `leaving`,
  which mails nothing. A `SetEmails` after the forget cannot come either: a token lives an hour.
- **The accounts asked deleted before this deploy are not heard leaving.** The new groups read what is left of
  player's streams, and the trim took the `PlayerLeaving`s every other group had handled. **So the round asks player
  too** (`InternalService/GetLeaving`, see [The marketing mails](promo-mails.md#what-no-scenario-changes)): no mail goes
  to an account asked deleted, whenever it was.

### The deploy

- `promo.redis` in the configuration, the planet's Redis (`TestEveryModuleOfProductionTalksToTheSameRedis`).
- Caddy: `/promo.v1.EmailService/*` with the game's CORS, `/promo/*` with none, both to the public listener.
- **To try the page**, `SendTestMail` mails you a step with your own key; its Unsubscribe link opens it.

## Kept

`promo` schema, migration `20261105120000_promo`: `backgrounds(background_id, name, media_type, size_bytes,
kept_at)` and `cards(rule_set, position, background_id, headline, line)`, keyed by the set and the position, with a
foreign key to the background. Migration `20261130172953_consent`: `optouts(account_id, opted_out_at)`,
`keys(account_id, key, drawn_at)`, the key unique and of its shape, and `departures(account_id, leaving, decided_at)`.
Migration `20261201125418_mails`: the mails' `scenarios`, `sequences`, `mailings` and `bounced` (see [The marketing
mails](promo-mails.md#kept)). One pool, `promo.database`, and one Redis connection, `promo.redis`, for player's facts:
both close after the eight subscribers and the round's runner return (`cppg.CloseAfter` around `cpredis.CloseAfter`), not as closers, which run before the runners stop.

## Who it asks and hears

**Promo depends on planet, the offers, the gamemaster, scoring, publishing, player, flags and the shop, and nothing
depends on promo**, which sends every marketing mail. It hears player's `PlayerLeaving`, `PlayerReturned` and
`PlayerForgotten` (see [An account asked deleted, and one forgotten](#an-account-asked-deleted-and-one-forgotten)); each
round of the mails asks flags the flags that wait (`ListUnpaidSubmissions`), the shop its sale (`GetSale`) and player the
accounts leaving, then each mail's address and language (`GetLeaving`, `GetEmail`, `GetLanguages`; see [The marketing
mails](promo-mails.md)). Each `ListMailings` asks the shop, once for the mails it lists, the Stripe pages their visits
opened and the ones paid (`GetSourceFunnel`, see [The marketing mails](promo-mails.md#the-funnel)). It asks publishing
the posts that tease a battle (`ListPosts`, on each `ListDueTeasers` and `PostTeaser`), a teaser's slot (`PlanPost`
with `by`) and the post (`SchedulePost`), on its `InternalService` (see [Battle teasers on TikTok and
YouTube](teasers-job.md)). It asks planet the sets it
keeps (`GetRuleSetNames`, on each `SaveCards` and `GetCards`) and the values one plays (`GetRuleSet`, on each teaser
read and once per set with cards on each `GetCards`), the offers what their set of that name plays (their
`GetRuleSet`, beside each of planet's), the gamemaster what a battle plays (`GetBattle`, on each teaser
read) and the battles to come (`GetTimeline`, on each `ListTeasers`), and scoring what each rank of a round of its times scores (`GetRankPoints`, on each teaser read with cards, and
once for the example battle on each `GetCards`). The gamemaster stays unaware of promo: the client asks promo for a battle's cards when it shows the
teaser, rather than the gamemaster's timeline carrying them every second.

## Tests

`placeholders`' tests pin the paths (numbers and durations, no boolean, list or message; the battle's, which no rule
shares), the words filled (a number, a duration in each unit, a battle's points at ×3 and ×2), a value the set does not
play, a rank the battle does not score, and every refusal. `cards`' pin the deck (order, none, every
reason at once, characters and not bytes), `backgrounds`' the file rules, the name and the id. The use cases run on
the memory fakes: a background kept as the bucket holds it, a file never sent, a background a card shows that stays
with its file, the cards of a set planet does not keep. The stores and queries run on postgres: a background kept again
renamed, removed, refused with the sets named; a save that replaces a set's cards, none that removes them, a card on a
background not kept; the library newest first with its URLs; every set with its cards as written and as read in the ×3 example battle, its battle placeholders, a card
that does not fill, a set planet will not tell; a battle's cards filled (an entry, a finale), its own points (×3 and
×2), none, no battle, a card left out and logged, a set planet no longer keeps. `cache_interceptor_test.go` pins the GET and its header. The smoke
test `TestAnOperatorWritesASetsCardsAndAPageReadsTheBattlesTeaserFilled` gives planet `rush`, uploads a background
to the fake bucket, saves `rush`'s cards on the console listener, reads season 0's finale's teaser on the public
listener, filled with rush's values and the finale's points (`1st place wins 75 points`, ×3), and is refused the
background's removal.

**The consent's**: the key's shape (`keys`), the account id (`accounts`); the use cases on the memory stores (a no kept
with its first time, a yes that forgets it, a guest refused; a key's stop and resume, twice once, a key no account
holds or one forgotten changing nothing, a store failure that is no unknown key; each forget twice); the departures'
decisions told twice, in the other order on each stream, and with no time, and their store contract on memory and on
postgres; each listener's fact delivered twice and in the other order (`player_leaving_subscriber`,
`player_returned_subscriber`: a return heard before its leaving, a leaving heard after a later return), the forget of
each concept twice, a forget of an account promo keeps nothing of, and an event with no account; the stores and the
query on postgres (a no kept once with its first time, the table's one key per account and one account per key of its
shape, no row means in); the handlers (the caller's own with the linked claim, a guest `PermissionDenied`, no account
`Unauthenticated`; a key stopped and resumed with no token, `NotFound`, `InvalidArgument`); the session interceptor
(the caller's own takes either token, the key's calls none); the one-click handler (a POST that stops whatever its
body, twice once, 200 for a key unknown, malformed or missing, a GET or HEAD a 303 to the page with the key escaped,
another method a 405, a stop not kept a 500). cpbootstrap's `public_http_test.go` pins `props.HTTP`: served on the
public listener alone with no CORS or boot header, a pattern claimed twice or over a service refusing the boot. The
smoke test `TestAPlayersNoIsPromosAndItsMailsLinksNeedNoToken` says no with the identity token, turns the mails back on
by key with none, stops them with the one-click POST on the public listener, and sees the account heard leaving, then
forgotten with nothing kept.

The teasers' tests, the server's and the job's, are in [Battle teasers on TikTok and YouTube](teasers-job.md#tests).

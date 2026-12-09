# Configuration

**`shared/cpconfigs` owns loading**, the way `cpbootstrap` owns running: the binary asks for the config it wants and never for the flag, the parser, or the precedence between file and environment.

```go
var config Config
err := configs.Load(&config, configs.FromFlag())
```

Where the file comes from is an option — `FromFlag()` reads `-config`, which is how the container runs it; `FromFile(path)` names one outright and lives behind the `testing` tag, because two test packages need it and no production caller does (see [Testing](testing.md)). **An empty path is not an error**: every field keeps its zero value and the environment alone can carry a whole config.

Config is loaded from a YAML file, with environment variables overriding it — `.` is the nesting delimiter, so `database.password=...` in the environment overrides the file. See `cmd/api/example.yaml` for the full schema.

**A string value may be an anchor rather than a literal.** `secret: env://SESSION_SECRET` reads that variable at load; anything carrying no known scheme is left exactly as written. This is what keeps a config file that is in git self-contained — it names where each secret comes from, at the point the secret is used, instead of a table elsewhere mapping one name onto another. `EnvResolver` is the only scheme today; a second one is another `SecretResolver` in `cpconfigs` and no change to any config struct or call site.

**An anchored variable that is not set fails the load**, naming the field and the variable. That is deliberately not the same as one set to the empty string, which is a value and reaches the block's own `Validate` — so `SESSION_SECRET` missing is a fault, and `SESSION_SECRET=` is a setting the session block then refuses on its own terms.

**A config that implements `Validate() error` is asked to check itself**, and the load fails with its sentence wrapped in `cpconfigs.ErrValidation`. That is where a bad setting is refused out loud rather than becoming a zero value nothing reports.

**Every block validates its own, and `cmd/api` only fans out:**

```go
func (c Config) Validate() error {
	return errors.Join(
		c.HTTPServer.Validate(),
		c.Planet.Validate(),
		c.AntiBot.Validate(),
		c.Chat.Validate(),
		c.Auth.Validate(),
		c.Player.Validate(),
		c.Progression.Validate(),
		c.Scoring.Validate(),
		c.Gamemaster.Validate(),
		c.Missions.Validate(),
		c.Bonuses.Validate(),
		c.Support.Validate(),
		c.Clips.Validate(),
		c.Alerts.Validate(),
		c.Promo.Validate(),
		c.Publishing.Validate(),
		c.MCP.Validate(),
	)
}
```

The binary never reads inside a block to check it, so a new bound is added in the module that owns it and nothing here changes. `errors.Join` also means a broken file reports **everything** wrong at once rather than one line per restart.

- `cpbootstrap.ServerConfig` — `bindAddress` empty; `consoleBindAddress` set to anything but loopback
- `shared/cpredis.Config` — an `address` that is not a `host:port`, or a negative limit. Each module checks its own `redis` block, as it checks its database block
- `shared/cppg.Config` — a connection setting or the schema left empty, or a schema that is not a plain lowercase identifier. Each module checks its own block, starting with `planet.Config`
- `antibot.Config` — with `antiBot.enabled`, an incomplete `antiBot.database` or `antiBot.redis` block, and the cohort's prefix bits. Its rules are checked when a set is saved and when one is read (see [The antibot's rules](antibot-rules.md))
- `shared/cpsession.SignerConfig` — `secret` empty, not hex or not 32 bytes while `enabled`, and a negative `ttl`. Checked by `auth.Config`, which is the only block that declares it. `cpsession.VerifierConfig`, which planet declares, has nothing to check: one switch and no key
- `chat.Config` — an incomplete `chat.database` block. Every other chat setting has a usable default
- `progression.Config` — an incomplete `progression.database` or `progression.redis` block
- `bonuses.Config` — an incomplete `bonuses.database` or `bonuses.redis` block
- `boxes.Config` — an incomplete `boxes.database` or `boxes.redis` block
- `flags.Config` — an incomplete `flags.database` or `flags.redis` block; with `flags.pictures.enabled`, an incomplete bucket block, a `publicBaseURL` that is no https origin, or an upload link good for more than 7 days
- `shop.Config` — an incomplete `shop.database` or `shop.redis` block; one of `shop.stripe.secretKey` and `webhookSecret` without the other; with both, a key that is no `sk_` or `rk_`, a secret that is no `whsec_`, a `returnURL` that is no https page (or localhost), or a plan with no `price_` id, no amount or no three-letter currency; a `shop.stripe.sale` given in part, of a coupon id
that is no Stripe id, of a percent off not from 1 to 99, or that ends before it starts
- `support.Config` — an incomplete `support.database` block; a `support.email` that `cpmail.Config` refuses; a `support.mailroom.secret` under 32 characters; with `support.attachments.enabled`, an incomplete bucket block, or a link good for more than 7 days. Every other support setting has a usable default

There is no struct-tag validation and therefore no validator dependency — a hook the config implements covers this app's needs.

**Each module owns its own config struct** — `planet.Config`, `chat.Config`, `auth.Config`, … — and `cmd/api`'s `Config` is every module's plus `httpServer`. The planet keys stayed at the top level of the file rather than moving under a `planet:` section: `Config` squashes that struct (`koanf:",squash"`), so the file and every `deploy/` environment variable are unchanged.

- `httpServer.bindAddress` — the encoding is negotiated per request, so there is no format setting.
- `redis` — each module's own block (`redis` at the top level for planet, `auth.redis`, `antiBot.redis`, `chat.redis`, `announcements.redis`, `player.redis`, `progression.redis`, `scoring.redis`, `support.redis`, `missions.redis`, `flagMissions.redis`, `gamemaster.redis`, `bonuses.redis`, `boxes.redis`, `alerts.redis`, `clips.redis`): the Redis it tells the others what happened through and hears them on (see [Telling other modules what happened](composite-layer.md#telling-other-modules-what-happened)). **Every block names the same Redis**, or a module publishes where nobody listens; `TestEveryModuleOfProductionTalksToTheSameRedis` pins it for `deploy/vps/backend.yaml`. Each module connects on its own, and one that cannot reach Redis refuses the boot
- `redis.address`, `redis.password` — production reads the password from `REDIS_PASSWORD`
- `redis.maxLen` — the most entries one stream keeps (100k), for a stream whose subscriber stopped; the trim keeps them far fewer while every subscriber keeps up
- `redis.publishTimeout` — how long a click or any other publish waits on Redis (500ms); past it the event is lost and counted
- `redis.retryAfter`, `redis.maxDeliveries` — the first wait before a module's failed event is handled again (2s, doubling up to 64 times that), and how many tries before it is buried in `events:dead` (8)
- `httpServer.streamHeartbeat` — how often a silent live stream sends a heartbeat (default 30s), after the one it opens with. **Must stay well under the proxy's idle cut**: Cloudflare answers 524 at ~125s, and a stream that never speaks is one it kills.
- `httpServer.startupTimeout` — how long building every module may take, the loads included (default 1m). A boot that passes it fails, and the container's restart policy boots it again. See [Durability](durability.md) for why it is not 5s.
- `httpServer.consoleBindAddress` — where the operator services listen for a shell on the box, with no session (see [Operator tools](admin.md)); empty serves none, and a non-loopback address refuses the boot
- `httpServer.adminBindAddress` — where the admin services listen again, behind the admin gate, for the admin page (see [Operator tools](admin.md)); empty serves none, and set with no gate refuses the boot
- `auth.admin.origin` — the admin page's exact origin, the only one the gate answers; empty builds no gate and offers no admin sign-in, and set with `auth.enabled` false refuses the boot. In production it comes from `ADMIN_ORIGIN`
- `auth.admin.redirectUrl`, `auth.admin.google.clientId`, `auth.admin.google.clientSecret` — the admin page's own Google client and callback; with an origin, a missing one refuses the boot. The secret is `env://ADMIN_GOOGLE_CLIENT_SECRET`
- `auth.admin.sessionTTL` — how long an admin session lasts, never extended (12h)
- `auth.connector.*` and `mcp.*` — the connector: see [Claude as a connector](connector.md#configuration)
- `httpServer.internalBindAddress` — where the services other modules call listen (see [Calling another module](composite-layer.md#calling-another-module)); empty serves none, a caller that dials it then fails, and a non-loopback address refuses the boot
- `httpServer.allowedOrigin` — the frontend's exact origin (`scheme://host[:port]`, no path). The public router answers CORS for it alone, with `Access-Control-Allow-Credentials: true`, so the `cp_sid` cookie travels on the web client's mint. **Empty, `*` or anything that is not an origin refuses the boot**: a browser drops a credentialed answer that allows every origin, so a wrong value would only show up as every mint starting a new guest. In production it comes from `FRONTEND_ORIGIN`, the value the Caddyfile allows, which sets the same headers and overwrites these.
- **No tile count**: each board's manifest says how many tiles it has, and planet's row of it says which board it is
  (see [Boards and eras](boards-and-eras.md)). `gameMap.maxIndex` went on 2026-11-18, when the backend began to carry
  more than one board; a file that still sets it is read as before, the key ignored.
- `database.host`, `port`, `user`, `password`, `dbName`, `sslMode`, `schema`, `pool.maxOpenConns` — the planet module's postgres and the schema its tables live in; any of them but `password` and `pool` empty refuses the boot. `database.password` belongs in the environment. `pool.maxOpenConns` is the most connections the module's pool opens, and the pool keeps each one it opened (idle = open); unset is unbounded, which only tests do
- `tilesStorage.flushInterval` — how often the tiles changed since the last flush are written to postgres (1s)
- `ledger.retention`, `ledger.sweepInterval` — how long the operator tools can trace and revert a take (72h). Less than
  24.5h refuses the boot: `GetRecentMapHistory` reads postgres from the ledger's head (see [The map's last 24
  hours](recent-map-history.md))
- `ledgerStorage.flushInterval` — how often new takes are written to postgres (1s, and on shutdown)
- `ledgerStorage.maxTakes` — the most takes kept (4M, ~100 MiB); past it the oldest go before the retention
- `ledgerArchive.enabled`, `.bucket.*` — the files of the ledger's rows before a map reset, under
  `planet/ledger-archive/`: off, `ArchiveLedger` answers FailedPrecondition and no row leaves postgres. On, the same five
  bucket keys as `support.attachments.bucket` (production names the same bucket and key), any of them empty refusing the
  boot. See [The ledger's archive](ledger-archive.md)
- `tilesStorage.subscriberBuffer` — per-subscriber channel capacity, which is now per connected client rather than per fanout; a subscriber that falls that far behind is closed, never blocked on or skipped
- **Every game rule is the rule set's, kept in postgres** (`planet.rule_sets`), not a key here: the refill, the bank
  and the scope multipliers, the toll and the charges. See [Rules](rules.md). The boxes and the welcome box are the boxes'
  sets (`boxes.rule_sets`), what they hold the bonuses' (`bonuses.rule_sets`), the quizzes the quizzes'
  (`quizzes.rule_sets`): see [The boxes](boxes-module.md#its-rule-sets), [The bonuses](bonuses.md#its-rule-sets) and
  [The quizzes](quizzes-module.md#its-rule-sets)
- `rateLimiter.sweepInterval` — how often the click limiter forgets a bucket that is full (1m)
- `vpnBlocklist.enabled`, `vpnBlocklist.includeDatacenters`, `vpnBlocklist.allow` — the VPN refusal (see [VPN blocklist](vpn-blocklist.md)); disabled parses nothing and allocates nothing
- `antiBot` — the antibot module's block (`antibot.Config`, beside `planet.Config` in `cmd/api`). It holds the machine only: **every bound the antibot judges with is a rule set in postgres**, edited from the backoffice (see [The antibot's rules](antibot-rules.md)). A rule left in the file is read by nothing, and `TestEveryAntibotKeyIsOneTheConfigReads` refuses it
- `antiBot.enabled` — off builds no module: nothing is heard, nothing is refused, and `antibot.v1.AdminService` 404s
- `antiBot.database` — the antibot's own `cppg.Config`, `schema: antibot`; required when `antiBot.enabled`. A failed connection, migration, rule set or load refuses the boot
- `antiBot.redis` — the antibot's own `cpredis.Config`, the same Redis as every module's: what it hears planet's facts on and sends planet's commands through
- `antiBot.jury.trackWindow`, `sweepInterval` — how long a silent caller is remembered, and how often the jury forgets and sets its gauges
- `antiBot.evidence.saveInterval`, `retention` — how often every watchdog's evidence and the jury's record are written to `antibot.evidence` (1m, and on shutdown), and the oldest kept (72h) on load and in memory. Also how long `UnbanPlayer` holds the jury off. See [What survives a restart](antibot.md#what-survives-a-restart)
- `antiBot.<watchdog>` — one block per watchdog (`retaker`, `sequencer`, `metronome`, `defender`, `catcher`, `cohort`, `scraper`, `churner`, `hopper`, `rotator`). Every watchdog is built: whether its reading counts is the rule `<watchdog>.enabled`
- every watchdog takes `trackWindow` and `sweepInterval` — how far back its evidence counts, and how often what can no longer matter is forgotten. The retaker, the sequencer, the defender, the scraper and the hopper count their rule over `trackWindow`; the cohort keeps at least the rules' `chainWindow`, the churner `window` plus `relay.handoff`. The catcher's must hold `minCatches` boxes at the slowest box pace plus the offers' rule set's `offerTtl`
- `antiBot.metronome.stamina.slice`, `antiBot.rotator.slot` — the length the evidence is counted in, saved with it: a section saved under another length is dropped on load
- `antiBot.cohort.v4Bits`, `v6Bits`, `antiBot.churner.relay.v4Bits`, `v6Bits` — the wider prefix a scope or an account is indexed by when first seen (a /24 and a /44, a /24 and a /32). A prefix wider than an address refuses the boot (the cohort's)
- `auth.enabled` — off registers nothing, so `auth.v1` 404s and clicks are judged on address alone
- `auth.secret` — the Ed25519 seed the tokens are signed with, 32 bytes as 64 hex characters (`openssl rand -hex 32`); **required once `auth.enabled` is true**, and an empty or malformed one refuses the boot rather than being invented. It is the only key in the file: `planet` asks `auth` for the verifying half over the internal listener
- `auth.ttl` — how long a minted token is accepted (default 1h)
- `auth.rateLimiter.*` — the per-IP throttle on `CreateSession` and every sign-in call together (the admin page's too), same shape as `rateLimiter`
- `auth.resumeLimiter.*` — the per-IP throttle on `ResumeSession`, same shape; its defaults suit it
- `auth.turnstile.enabled` — off mints for anyone who asks, which is how a local backend runs without a widget
- `auth.turnstile.secret` — the widget's secret half, from the environment
- `auth.turnstile.hostnames` — the frontend origins siteverify must report; **empty refuses the boot** rather than accepting any token, and a production value must not include `localhost`
- `auth.turnstile.action` — must match the widget's `data-action` (default `session`)
- `auth.turnstile.timeout` — how long a siteverify call may take (default 10s)
- `auth.database.*` — accounts and their sessions, same shape as `database`, schema `auth`; required when `auth.enabled`. `auth.database.password` belongs in the environment
- `auth.sessions.guestTTL`, `auth.sessions.linkedTTL`, `auth.sessions.extendEvery` — how long an idle guest keeps its cookie (90 days), how long an idle signed-in account does (30 days), and how often using a session extends it (24h)
- `auth.signIn.enabled` — off, `StartSignIn` and `CompleteSignIn` answer `Unimplemented` (404). On, at least one provider needs a `clientId`
- `auth.signIn.redirectUrl` — the frontend callback page, registered with every provider exactly (production `https://clickplanet.lol/auth/callback`); not an absolute URL, or one with a query, refuses the boot
- `auth.google.clientId`, `auth.discord.clientId` — a provider is offered once its id is set
- `auth.google.clientSecret`, `auth.discord.clientSecret` — from the environment; empty beside a set `clientId` refuses the boot
- `auth.discord.joinServer` — every Discord sign-in also asks `guilds.join`, and auth keeps the token sealed ten minutes and tells `DiscordJoinGranted`, for the alerts module to join the game's Discord server with; off by default, and off whenever `alerts.enabled` is (see [Discord pings](alerts.md))
- `auth.email.enabled` — off, `StartEmailSignIn` and `CompleteEmailSignIn` answer `Unimplemented` (404) and `GetSignInOptions` does not list email. Apart from `auth.signIn`: it needs no provider
- `auth.email.delivery` — `cloudflare`, or `log` for a local backend; anything else refuses the boot while email is on. The block is a `cpmail.Config` (see [Shared](shared.md)), as `support.email` is
- `auth.email.from`, `auth.email.fromName` — the sender, on a domain onboarded to Cloudflare Email Sending; not an address refuses the boot
- `auth.email.cloudflare.accountId` — the account the domain is onboarded on, written in `deploy/vps/backend.yaml` as it is: it is not a secret
- `auth.email.cloudflare.apiToken` — `env://CLOUDFLARE_EMAIL_TOKEN` in `deploy/vps/backend.yaml`; it or the account id empty, with email on and `delivery: cloudflare`, refuses the boot
- `auth.email.sendLimiter.*` — the per-address throttle on codes, same shape as `rateLimiter` (default 3, then one every 20 minutes)
- `auth.prune.idleFor`, `auth.prune.interval` — how long a guest goes unused before it is deleted (default `guestTTL`, never less), and how often the prune runs (1h)
- `auth.deletion.grace`, `auth.deletion.interval` — how long an account whose player asked to delete it is kept for a sign-in to bring it back (default 30 days, which the privacy policy names), and how often the purge runs (1h)
- `chat.database.host`, `port`, `user`, `password`, `dbName`, `sslMode`, `schema`, `pool.maxOpenConns` — the chat module's postgres, same shape as `database`; any of them but `password` and `pool` empty refuses the boot. `chat.database.password` belongs in the environment
- `chat.storage.historySize`, `chat.storage.retention`, `chat.storage.pruneInterval`, `chat.storage.subscriberBuffer`
- `chat.storage.moderationRetention` — how long the moderation history keeps a mute, an unmute and a removal, with the
  removed message's copy (default 90 days). See [The moderation history](chat.md#the-moderation-history)
- `chat.service.maxTextLength` — the bound on a message in runes (280)
- `chat.service.bannedPhrases` — phrases refused at send, on top of `messages.DefaultBannedPhrases`, folded as those are
  (case, accents, look-alikes, leetspeak, separators, repeated letters). See [Chat](chat.md)
- `chat.rateLimiter.*` — the per-IP `SendMessage` throttle, same shape as `rateLimiter`
- `chat.reactionLimiter.*` — the per-IP `React` throttle, same shape; its defaults suit it
- `chat.seenLimiter.*` — the per-IP `MarkSeen` throttle, same shape; its defaults suit it
- `chat.judge.anthropic.apiKey` — the judge's key to Anthropic's API, from the environment
  (`env://ANTHROPIC_API_KEY` in production); empty sends nothing and leaves every report to the operator.
  `chat.judge.anthropic.baseURL` is a test's fake. See [The judge](chat.md#the-judge)
- `chat.judge.model` — the judge's model (`claude-haiku-5-5`)
- `chat.judge.callsPerHour` — the most reports the model judges in an hour (6); the rest are left open
- `chat.blockedIPs` — prefixes refused every chat RPC, parsed by `shared/cpipblock` exactly as `vpnBlocklist.allow` is
- `announcements.redis` — where the announcements module hears the game's facts it has the chat show; it has no switch
  and no database. See [The announcements](announcements.md)
- `player.tagSalt` — salts the hash of an address the roster caps its visits with. It is never shown, so empty, which generates one at boot, costs nothing. Production reads it from `CHAT_TAG_SALT`, the chat's old variable
- `player.database.*` — profiles, guest codes, departures and the operator's renames, same shape as `database`, schema `player`; required. `player.database.password` belongs in the environment
- `player.renameRetention`, `player.pruneInterval` — how long an operator's rename is kept (`ListRenames`, default 90
  days), and how often the older ones are deleted (1h)
- `progression.database.*` — the levels, the stats, the titles, the titles worn, the finales fought, the nameplates and the departures, same shape as `database`, schema `progression`; required. `progression.database.password` belongs in the environment. Its first migration moves four tables out of schema `player`, so its user must own them, as production's one user does (see [Progression](progression.md#the-tables-and-their-move))
- `bonuses.database.*` — the bonuses' rule sets and the set they play, same shape as `database`, schema `bonuses`, one
  connection in production; required. `bonuses.database.password` belongs in the environment. See [The
  bonuses](bonuses.md)
- `boxes.database.*` — the boxes' rule sets and the outbox, schema `boxes`, one connection in production; required.
  Nothing of a box in flight is written: the schedule is memory only. See [The boxes](boxes-module.md)
- `boxes.offers.forgetAfter`, `boxes.offers.sweepInterval` — how long a caller with no stream open is remembered
  (5m), and how often the boxes are swept (1s). Until 2026-11-11 they were planet's top-level `bonus.forgetAfter` and
  `bonus.sweepInterval`, and until 2026-11-15 `bonuses.offers.*`
- `quizzes.database.*` — the quizzes' rule sets, the answers counted, each question's rating and the outbox, schema
  `quizzes`, one connection in production; required. See [The quizzes](quizzes-module.md)
- `quizzes.offers.forgetAfter`, `quizzes.offers.sweepInterval` — the same as the boxes', for the quizzes (5m, 1s)
- `coins.database.*` — the coin rates, each account's wallet, its goals paid and its ledger, schema `coins`, one
  connection of its own in production; required. See [Coins](coins.md)
- `missions.database.*` — the briefs, the sheets, the progress, the payments and the days, same shape as `database`, schema `missions`; required. `missions.database.password` belongs in the environment
- `flagMissions.database.*` — the flags' days, their missions, the days told and the numbers a flag's mission is drawn with, same shape as `database`, schema `flagmissions`; required. `flagMissions.database.password` belongs in the environment. In production its pool holds 1 connection of its own, and missions keeps its 2
- `scoring.database.*` — the standings and the rounds, same shape as `database`, schema `scoring`; required. `scoring.database.password` belongs in the environment
- `gamemaster.dailyCutoff` — the time of day, UTC, every day of a season ends at, as a duration from midnight (`21h`); 0s
  to under 24h. A day is a round the gamemaster tells scoring to score, and tells the flag missions as it starts (see [The gamemaster module](gamemaster.md))
- `gamemaster.arenaFinishGrace` — how long a battle runs on after its arena finished (30s unset): its entry's end moves to the finish plus this. See [An arena that finishes early](gamemaster.md#an-arena-that-finishes-early)
- `gamemaster.database.*` — the rule schedule's entries, the seasons, same shape as `database`, schema `gamemaster`; required. `gamemaster.database.password` belongs in the environment. See [The gamemaster module](gamemaster.md)
- `gamemaster.replays.enabled`, `.bucket.*` — the snapshot of each ended season's replay, under `gamemaster/season-replays/`: off, none is built and `GetSeasonReplay` answers NotFound. On, the same five bucket keys as `support.attachments.bucket` (production names the same bucket and key), any of them empty refusing the boot. See [An ended season's replay](gamemaster.md#an-ended-seasons-replay)
- `flags.database.*`, `flags.redis.*` — the flags opened since the game shipped and the outbox of what is told of them, same shape as `database`, schema `flags`; required. See [The flags module](flags.md)
- `flags.pictures.enabled`, `.bucket.*`, `.publicBaseURL`, `.maxBytes`, `.uploadTTL` — the pictures of the flags opened since: off, no flag can be opened. On, uploaded under `flags/uploads/` (5 MB and a 10-minute link by default), drawn again under `flags/pictures/`, read by the pages from `publicBaseURL` (`https://media.clickplanet.lol`). A player's submission is held under `flags/submissions/` until its review
- `flags.submissionUploads.burst`, `.perSecond` — the pictures of flags an account and an address upload in a day for a submission: 20 a day by default, refilled over the day
- `flags.paidReview` — set by `main` from the shop, never in the YAML: while the shop sells, the operator's review lists a waiting submission only once it is paid for
- `flags.judge.anthropic.apiKey` (`ANTHROPIC_API_KEY`), `.baseURL`, `flags.judge.model` — the Claude model that reviews each flag sent ([The judge](flags.md#the-judge)); no key, no judge, and the operator reviews every flag; the model unset is Claude Haiku 5.5
- `shop.database.*`, `shop.redis.*` — what the shop sold (payments, renewals, the Stripe events acted on) and the outbox of the flags' commands, same shape as `database`, schema `shop`; required. See [The shop](shop.md)
- `shop.stripe.secretKey`, `.webhookSecret`, `.returnURL`, `.plans.{week,month,year}.{priceId,amount,currency}` — Stripe Managed Payments: a restricted key (`rk_`, Checkout Sessions and Subscriptions written, Invoices read) or a secret key (`sk_`), `env://STRIPE_SECRET_KEY`; the webhook endpoint's signing secret, `env://STRIPE_WEBHOOK_SECRET`; the game's page Stripe sends the buyer back to (`https://clickplanet.lol/play`); each plan's Stripe price and what it charges with VAT, in the currency's smallest unit (400, 1000, 6000 eur), as the page shows it. Either secret empty: the shop is off, no plan is on sale and `/stripe/webhook` is not served
- `shop.stripe.sale.{coupon,percentOff,from,until}` — a sale over every plan: the Stripe coupon each checkout gets from
  `from` until `until` (excluded, the coupon's `redeem_by`), and the percent off it takes, as the page shows it; none, no
  sale. See [The shop](shop.md#a-sale)
- `support.database.*` — what players send the operator, same shape as `database`, schema `support`; required. `support.database.password` belongs in the environment
- `alerts.enabled`, `alerts.database.*` (schema `alerts`), `alerts.redis.*`, `alerts.gameUrl`, `alerts.backofficeUrl` (where a warning to the staff links, `https://backoffice.clickplanet.lol`), `alerts.discord.*` — the game's Discord server: off, nothing is read. On, `botToken` (`env://DISCORD_BOT_TOKEN`, the bot of `auth.discord`'s application) and the three Discord ids are required; `staffChannelId`, the staff's private channel, is not: empty, nobody is told of a flag that waits on a person. `auth.discord.joinServer` makes every Discord sign-in join it. `alerts.push.*` — the attack alerts sent to browsers: `enabled` (off by default; off, `GetPushOffer` offers none, `SubscribePush` is refused and nothing is sent), `vapidPrivateKey` (`env://PUSH_VAPID_PRIVATE_KEY`, base64url, required on; the public key is derived from it), `subject` (an https page or a mailto address, `https://clickplanet.lol` by default). See [Discord pings](alerts.md) and [Web push](../../../docs/web-push.md)
- `vandalSquad.enabled`, `vandalSquad.database.*`, `vandalSquad.redis.*`, `vandalSquad.gameUrl`, `vandalSquad.window`, `vandalSquad.lookBack`, `vandalSquad.interval`, `vandalSquad.bannedWords` — the squad that flags the swastikas and the banned words players paint: off, nothing is read. On, every `interval` (1m, at most the window) it reads in planet's ledger what each flag's players painted in the last `window` (1h, at most 72h, the most the ledger reads at once), asking planet over the internal listener, and a new graffiti's takes of the last `lookBack` (6h, from the window to 72h) for the player who painted it first; `gameUrl` is the page a graffiti's link opens (`https://clickplanet.lol/play`). `database` is the graffiti it flagged, same shape as `database`, schema `vandalsquad`; `redis` is where it hears `PlayerForgotten`; `bannedWords` adds to the words a writing is flagged for (`writings.DefaultWords`, player's banned names and "nigga"), none by default. See [The vandal squad](vandalsquad.md)
- `clips.database.*` — the casts, who each post names, the opt-outs, the videos and the name verdicts, same shape as `database`, schema `clips`; required. `clips.database.password` belongs in the environment
- `support.retention`, `support.pruneInterval` — how long a note keeps its sender (default 90 days; the text is kept after) and how long a report is kept, and how often the prune runs (1h)
- `support.rateLimiter.*` — the per-IP throttle on the notes and the reports, same shape as `rateLimiter` (default one a minute, three in hand)
- `support.noteLimiter.*` — suggestions and bug reports a day, per account and per address together, same shape (default a burst of 10, refilled over a day: unset, `perSecond` is the burst over a day)
- `support.uploadLimiter.*` — files a day, per account and per address together, same shape (default 100 a day)
- `support.email.delivery`, `from`, `fromName`, `cloudflare.accountId`, `cloudflare.apiToken` — where the operator answers notes from, as `auth.email`: `log` unless set (each answer written to the log at Warn), `support@clickplanet.lol` and `ClickPlanet`. Each note's replies come back to its own address under `from` (`support+<note id>@…`). Production sends through Cloudflare with `env://CLOUDFLARE_EMAIL_TOKEN`, auth's token. See [Support](support.md#answering-a-note)
- `support.mailroom.secret` — the mailroom Worker's: `env://MAILROOM_SECRET` in `deploy/vps/backend.yaml`, the repository's Actions secret, and the Worker's own secret of the same name. Empty: `/mailroom/replies` is not served and no reply is taken. Under 32 characters refuses the boot. See [Support](support.md#replies-coming-in)
- `support.mailroom.maxBytes` — the largest mail taken (26214400, 25 MiB, Email Routing's own cap)
- `support.attachments.enabled` — off, a note carries no file and the bucket block is not read
- `support.attachments.maxPerNote`, `support.attachments.maxBytes` — the most files a note carries (10) and the most bytes of one (52428800, 50 MiB). The page reads both from `GetAttachmentRules`
- `support.attachments.maxStoredBytes` — the most bytes the bucket holds, the files notes carry and the files that may still come (9 GiB)
- `support.attachments.keepUnsent` — how long a file waits for the note that names it before it is deleted (24h); not past `uploadTTL` refuses the boot
- `support.attachments.uploadTTL`, `support.attachments.linkTTL` — how long an upload link is good for (10m), and a link the operator opens a file with (1h). More than 7 days refuses the boot: no bucket takes it. The server reads a file back over a link of its own, good for a minute
- `support.attachments.bucket.endpoint`, `region`, `name`, `accessKeyId` — the S3 endpoint (a scheme and a host), the region the links are signed for (`auto` on R2), the bucket, and the key's id, which is in every link and is not a secret. Any of them empty with attachments on refuses the boot
- `support.attachments.bucket.secretAccessKey` — `env://MEDIA_BUCKET_SECRET` in `deploy/vps/backend.yaml`; empty with attachments on refuses the boot
- `clips.videos.enabled` — off, every video call of `clips.v1.AdminService` is refused and the bucket block is not read (see [Clip videos](clip-videos.md))
- `clips.videos.maxBytes` — the most bytes of one video (524288000, 500 MiB)
- `clips.videos.uploadTTL`, `clips.videos.linkTTL` — how long an upload link is good for (30m), and a view or download link (6h). More than 7 days refuses the boot
- `clips.videos.bucket.*` — the same five keys as `support.attachments.bucket`; production names the same bucket and key. Any of them empty with videos on refuses the boot
- `clips.judge.anthropic.apiKey` — the name judge's key to Anthropic's API, `env://ANTHROPIC_API_KEY` in production, the chat judge's own; empty sends nothing, no cast names anyone, and the module does not hear the names set (`PlayerNamed`). `clips.judge.anthropic.baseURL` is a test's fake. See [The names a post may show](clip-name-verdicts.md)
- `clips.judge.model` — the name judge's model (`claude-haiku-5-5`)
- `promo.database.*` — the teasers' backgrounds and each rule set's cards, and the marketing emails' opt-outs, keys, departures, scenarios, sequences, mailings and bounces, same shape as `database`, schema `promo`; required. `promo.database.password` belongs in the environment. See [Promo](promo.md)
- `promo.redis.*` — player's facts of an account's departure (`PlayerLeaving`, `PlayerReturned`, `PlayerForgotten`), same shape as `redis`; required, and production names the planet's Redis
- `promo.backgrounds.enabled` — off, every background call of `promo.v1.AdminService` is refused and the bucket block is not read, so no card is saved and no battle is teased
- `promo.backgrounds.maxBytes` — the most bytes of one background (2097152, 2 MiB)
- `promo.backgrounds.uploadTTL` — how long an upload link is good for (10m). More than 7 days refuses the boot
- `promo.backgrounds.publicBaseURL` — the public domain's origin the backgrounds are read from, `https://media.clickplanet.lol` in production: an `https` scheme and a host, no path. Anything else with backgrounds on refuses the boot
- `promo.backgrounds.bucket.*` — the same five keys as `support.attachments.bucket`; production names the same bucket and key. Any of them empty with backgrounds on refuses the boot
- `promo.emails.delivery`, `from`, `fromName`, `cloudflare.accountId`, `cloudflare.apiToken` — the marketing mails'
  sender, a `cpmail.Config` as `support.email`: `log` unless set (each mail written to the log, and a warning at boot),
  `news@clickplanet.lol` and `ClickPlanet`. Production sends through Cloudflare with `env://CLOUDFLARE_EMAIL_TOKEN`,
  auth's token. See [The marketing mails](promo-mails.md)
- `promo.emails.replyTo` — where a reply goes (`support@clickplanet.lol`); not an address refuses the boot
- `promo.emails.oneClickURL` — the one-click unsubscribe as Gmail's and Yahoo's servers reach it, every mail's
  `List-Unsubscribe` with `?k=<key>` (`https://api.clickplanet.lol/promo/unsubscribe`); not `https`, or with a query,
  refuses the boot. The Unsubscribe link and the items' links are on `httpServer.allowedOrigin`
- `promo.emails.interval` — how often a round runs (10m)
- `publishing.zernio.apiKey` — the posting service's key, `env://ZERNIO_API_KEY` in `deploy/vps/backend.yaml`, the repository's Actions secret, which only the deploy reads since 2026-11-10; empty leaves the module off, every call of `publishing.v1.AdminService` refused, and the server runs. See [Publishing](publishing.md)
- `publishing.zernio.baseURL` — a test's fake; empty is Zernio's own API. One that is no `http` or `https` address refuses the boot
- `publishing.database.*` — the daily snapshots of the posts' numbers, same shape as `database`, schema `publishing`, one connection in production. No host: no snapshot is taken and the two lists are refused, and posting still works. See [The posts' numbers](post-stats.md)

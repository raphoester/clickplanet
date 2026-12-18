# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

A Go backend for a collaborative map-clicking game, in **hexagonal architecture (ports & adapters)**. This file is
only an index (see the root [Docs rule](../../CLAUDE.md#docs-rule)). Read the doc of an area before you change it.

## Working on it

- [Commands](docs/commands.md) — what the Makefile does not say: Docker for tests, buf, vendored files, tools outside make.
- [Configuration](docs/configuration.md) — how config loads, `env://` secrets, each block checks itself, rules for a new setting.
- [Testing](docs/testing.md) — three test levels, `e2e/` holds smoke tests only, one postgres per run, test traps.
- [Linting](docs/linting.md) — pinned golangci-lint on go.mod's Go, gofumpt, the `//nolint` policy, linters off and why.
- [Migrations](docs/migrations.md) — UTC-time versions, what golang-migrate skips, columns on huge tables, the checks.
- [Git hooks](../../docs/git-hooks.md) and [Protobuf](../../docs/proto.md) — shared with the other apps.

## How the code is shaped

- [Bounded contexts](docs/bounded-contexts.md) — module boundaries, no cycles, where a concept belongs, jobs outside.
- [The context map](docs/context-map.md) — arrows read from the code, the PR comment, the `## Context map` section
  ([picture](docs/context-map.svg), [every arrow](docs/context-map-arrows.md), generated: never edit by hand).
- [The composite layer](docs/composite-layer.md) — modules wire themselves, call over loopback, tell facts on Redis
  Streams; outboxes, idempotent receivers, the call rule.
- [Inside the planet module](docs/planet-module.md) — one directory per concept, ports declared by the caller, the click chain.
- [Reads are queries](docs/queries.md) — reads skip the write model: a query package per read, parity tests.
- [Adapters](docs/adapters.md) — one package per handler, errors mapped in handlers, one router, committed `generated/`.
- [Transactions](docs/transactions.md) — the smallest transaction plus events; postgres only through `db.On(ctx)`.
- [Verbs and nouns](docs/verbs-and-nouns.md) — verbs change state, nouns read; every id is a named type.
- [A command's `run`](docs/command-run.md) — a CLI's `run` only wires named stages; typed flags.
- [Shared](docs/shared.md) — what belongs in `internal/shared/`, the `cp` prefix, each package's traps.
- [The error net](docs/error-net.md) — no raw error reaches the wire; the shared interceptors and their order.
- [Durability](docs/durability.md) — the map in memory, written every second; a schema and pool per module.
- [A server restart reloads the page](../../docs/reload-on-restart.md) — a wire change is a hard switch.

## The tile game (planet)

- [Rules](docs/rules.md) — `default` holds every value, sets overlay it; one jsonb row; a new rule needs a migration.
- [Boards and eras](docs/boards-and-eras.md) — board rows by positions hash, the boot guard, `SwitchBoard`, sizes read the board.
- [Map geography](docs/map-geography.md) — the server owns adjacency, from the lattice; bit-exact positions; boot checks.
- [The map's version](docs/map-version.md) — one counter under the tiles lock; `GetMap` as a cached GET; ETag and 304.
- [The map reset](docs/map-reset.md) — waits for the book before it, wipes once on a detached context, a new epoch.
- [The map's last 24 hours](docs/recent-map-history.md) — rewound from memory, a size budget, no accounts.
- [A claim is one lock](docs/tile-claim.md) — owner, shields and holder are one aggregate; why a lock, not versions.
- [Who holds the tiles](docs/tile-holders.md) — the holder is a field of the tile, not a ledger view.
- [A shield's way to the tile](docs/placements.md) — the placement row between the hand and the flush; the boot gives back.
- [Charges](docs/charges.md) — the wallet and each charge's invariants: spread, enclose, bomb, shields, fortify, virus,
  mine, trap, rally.
- [Tile locks and transfers](docs/tile-locks.md) — a lock freezes a holder's tiles; a transfer gives them away; no switch.
- [Capitals](docs/capitals.md) — seats for sold flags, fixed shields, knock-out and cut-off: locks, events, gaps.
- [The reach](docs/reach.md) — why bridges and not the waters; refused before the throttle.
- [Allegiance](docs/allegiance.md) — one change an hour, the battle lock, a free change when a flag falls.
- [Arena battles](docs/arenas.md) — an arena is a shell; steps wait on kept answers; the finish; Capital Siege.
- [A revert erases the takes it forgot](docs/revert-erasure.md) — erasure rules, season-wide revert, run in the background
  and kept, cache trap, procedure.
- [The seasonal move](docs/move-offer.md) — one optional territory move per account and season.
- [Loss recap](docs/loss-recap.md) — read from the ledger; silent across a map change; 72 hours.
- [Live streams](docs/live-streams.md) — one stream per API, heartbeats under Cloudflare's 125 s, slow subscribers closed.
- [Rate limiting](docs/rate-limiting.md) — account, scope and guest-network buckets; refusals before the throttle.
- [VPN blocklist](docs/vpn-blocklist.md) — click-only block of VPN and WARP ranges; the Private Relay carve-out.

## Rewards

- [Bonuses](docs/bonuses.md) — grants, never holds; welcome kinds, the level-up fill, the gates.
- [The boxes module](docs/boxes-module.md) — addressed offers, a schedule per entrant, the cap, the claim's outbox.
- [The quizzes module](docs/quizzes-module.md) — a server-stamped deadline, the answer never leaked, why it left bonuses.
- [Quiz difficulty](docs/quiz-difficulty.md) — the rating model, what counts, priors, the draw.
- [Welcome bonus](docs/welcome-bonus.md) — an early box and quiz for newcomers, once, never a refill or a bomb.
- [Sign-in refill](docs/sign-in-refill.md) — one refill per new player, a stable grant id, bounded farming.
- [Refill](docs/refill.md) — fills the bank, tops the shared scope only by what it gave.

## Who a caller is

- [Sessions](docs/sessions.md) — a stateless token bound to the address; click vs identity token; Turnstile fails closed.
- [Auth](docs/auth.md) — cookie and guest accounts, OAuth and email codes, operators, 30-day deletion.
- [One mailbox, one player](docs/mailboxes.md) — address forms fold to one mailbox, for listed providers only.
- [Arrivals](docs/arrivals.md) — the source from the tag only; the recruiter as an account; counting queries.
- [Anti-bot](docs/antibot.md) — planet never says "ban"; a ban is a fact, then a call; warn before ban; the jury.
- [The antibot's rules](docs/antibot-rules.md) — bounds as rule sets over `default`; what the YAML keeps.

## The other contexts

- [Player](docs/player.md) — username rules, guest codes, the roster, past names, language, departures.
- [Progression](docs/progression.md) — why it split from player; streaks and freezes; titles; takes by country.
- [Levels](docs/levels.md) — XP never stored, a level never lowers, unlocks as a call, reconciliation.
- [Season titles](docs/season-titles.md) — who is a fighter, ties, a re-runnable record, tops by hand.
- [Scoring](docs/scoring.md) — an accountant by ids; why each ranking is shaped as it is; takes counted once.
- [The gamemaster](docs/gamemaster.md) — the schedule, a missing set plays `default`, the season chain, the finale.
- [The gamemaster as a reconciler](docs/gamemaster-reconciler.md) — each change an RPC until answered; why not Redis.
- [Guides](docs/guides.md) — what the page showed once, per account; facts first; union and later time; newest 50.
- [Missions](docs/missions.md) — the rolling slate, the cap, running totals, rewards owned by listeners.
- [Flag missions](docs/flagmissions.md) — points favour underdogs, goals from yesterday's attacks, one rules document.
- [Minigames](docs/minigames.md) — a Go interface with a strict ranking; matches in memory, a restart ends them; each
  command on its own step, late input held per pilot; testers' room.
- [Clashes](docs/clashes.md) — fights players organise with bets of tiles; state in postgres; one reconciler makes every call.
- [Coins](docs/coins.md) — from missions only, never bought; paid by delta; the purchase saga; the flag-time gate.
- [The flags module](docs/flags.md) — sold flags: ids, names, holders, paid time, credits, the judge, appeals, pictures.
- [The shop](docs/shop.md) — Stripe Managed Payments, pay before review, refunds, the sale, webhook traps.
- [Shekels](docs/wallet.md) — funding modes, buyer locks, spend delivery, reversals and recovery limits.
- [Permanent cosmetics](docs/cosmetics.md) — one-time sales, bundle reservations, public appearance and reversals.
- [Arbitration](docs/arbitration.md) — one module calls Claude for the judges and records each call; upstream of them.
- [Judge evaluations](docs/evaluations.md) — sources, blind reviews, second opinions, spend limits and the release check.
- [Chat](docs/chat.md) — account-only identity, banned phrases, mutes, removals as evidence, the judge, retention.
- [Announcements](docs/announcements.md) — the chat knows no game; each line keyed by its fact.
- [Discord pings](docs/alerts.md) — one connection, the token never kept, roles follow the pledge, attack caps.
- [Support](docs/support.md) — notes, a capped file bucket, mailroom replies, a letter per submission, reports.
- [The vandal squad](docs/vandalsquad.md) — flags only, the first painter not the holder, rules from real paint.
- [Promo](docs/promo.md) — teaser cards as data, public backgrounds, mail consent and one-click unsubscribe.
- [The marketing mails](docs/promo-mails.md) — audiences in code, scenarios as data, what no scenario can change.
- [Publishing](docs/publishing.md) — one calendar for every poster, why each budget and hour; outcomes, not errors.
- [The posts' numbers](docs/post-stats.md) — a daily snapshot from Zernio, never public.
- [The players a clip names](docs/clip-appearances.md) — no account id leaves the server; a judge hides forbidden names.
- [Clip videos](docs/clip-videos.md) — hand-posted videos go straight to the bucket.

## Operator tools and jobs

- [Operator tools](docs/admin.md) — the console and admin listeners, the gate, `GetLedger`, ban and revert rules.
- [Claude as a connector](docs/connector.md) — admin protos as Claude's tools, what is hidden, the token gate.
- [The ledger's archive](docs/ledger-archive.md) — `ArchiveLedger`: when to call it, what survives a stop.
- [The clips job](docs/clips-job.md) — ssh-only fetch, a model editor checked for truth, the lab's coin, war reports.
- [Battle teasers](docs/teasers-job.md) — the server decides, the job renders; posts are idempotent.
- [The page's translations](../frontend/docs/i18n.md#translating) — `cmd/translations`, run by the `translate` skill.

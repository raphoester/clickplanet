# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Docs rule

**A `CLAUDE.md` holds only a summary and links.** The details live in a `docs/` folder beside it: [`docs/`](docs)
here for what the apps share, `apps/<app>/docs/` for each app. Read the doc of the area you touch before you
change it. When you change how something works, update its doc. When you add a topic, write a new doc and add
one line for it to the `CLAUDE.md` that indexes it. Never write the details into a `CLAUDE.md`.

## Structure

A monorepo with six independent apps: ClickPlanet's four, and Country Clicker's two. Each app's `CLAUDE.md` is the index of its docs:

- [`apps/frontend/CLAUDE.md`](apps/frontend/CLAUDE.md) — React/Three.js client (npm)
- [`apps/backend/CLAUDE.md`](apps/backend/CLAUDE.md) — Go API (Go modules)
- [`apps/backoffice/CLAUDE.md`](apps/backoffice/CLAUDE.md) — the operator's page at `backoffice.clickplanet.lol`, React (npm)
- [`apps/countryclicker-frontend/CLAUDE.md`](apps/countryclicker-frontend/CLAUDE.md) — Country Clicker's page: the small
  globe, Play, the room, the match and the result, React/Three.js on the Worker `countryclicker` (npm)
- [`apps/countryclicker-backend/CLAUDE.md`](apps/countryclicker-backend/CLAUDE.md) — Country Clicker's Go API: guests and
  short matches in memory, a second process on ClickPlanet's box (Go modules)
- [`apps/mailroom/CLAUDE.md`](apps/mailroom/CLAUDE.md) — the Cloudflare Worker that posts the players' email replies to the backend, and forwards to the operator what no note keeps (Go, built to WebAssembly)

Three packages hold the frontend code the apps share, each linked into an app as a `file:` dependency:

- [`packages/globe/CLAUDE.md`](packages/globe/CLAUDE.md) — the globe renderer's generic parts (Three.js)
- [`packages/ui/CLAUDE.md`](packages/ui/CLAUDE.md) — the design tokens, the base CSS, a few React parts, the clicks' meter and the connection card
- [`packages/net/CLAUDE.md`](packages/net/CLAUDE.md) — the network layer over Connect: the stream that reopens, the retries, the connection's health, the reload on a restart

Read the relevant app's `CLAUDE.md` before working inside `apps/` — this file only covers what's shared.

## Shared docs

- [Protobuf contract](docs/proto.md) — `proto/` is the one source of the API, one package per bounded context.
  How to regenerate each app's bindings after a `.proto` edit.
- [Quiz bank](docs/quiz-bank.md) — `quiz/bank.json`, embedded in the backend only. The frontend has no copy,
  because the answers are in it.
- [Map geometry](docs/map-geometry.md) — `map/boards/`: `earth-1`, `earth-2` and `siege-1`, each board's runs, borders,
  capitals, bridges and terrain, no coordinates file, the committed copy in each app, the lakes, each board's one-tile
  seats of the countries too small for its lattice, and why a regeneration renumbers every tile.
- [Boards](docs/boards.md) — PRs 1 to 6 built (`earth-1` is a board, no coordinates file; every tile and event names
  its board and map, and the boot refuses another board; every app holds every board, the page reloads on another,
  thresholds read the board, `arena.board`, each era drawn on its board with the cut; the `fixture-1` test board;
  `earth-2` at 1,004,682 tiles and `siege-1` at 27,259, the warped and rotated lattice with its pentagons at sea, fitted
  per board, in canonical order, measured; Capital Siege on `siege-1` with `charges.spread.off` and `charges.rally.off`,
  its sets saved by the owner; the world's switch to `earth-2`: its carry-over, `SwitchBoard`, the moment, its
  rehearsal on production's map and the operator's runbook; the world plays `earth-2` since 2026-11-18), the rest
  designed: the rules at the new density, and the PRs in order.
- [Provinces](docs/provinces.md) — fortify on Natural Earth's admin-1 units, joined under N tiles (200 on `earth-2`, 20
  on `siege-1`) inside one landmass; PR 2 built: `npm run provinces`, the board's `provinces-<hash>.bin`, the names, the
  overrides Claude wrote for the owner's review and their translations, the preview and the audit; PR 3 built: fortify
  by province, the locks' switch, the wire, the ledger, the chat line; PR 4 built: the hover and the big flags by
  province, the grey province lines; PR 5 built: the zoom brings the provinces in, the Map setting gone; the PRs in
  order.
- [The backend's context map](apps/backend/docs/context-map.md) — each PR's comment draws the arrows between the
  backend's modules that it changes, read from the code; a PR that changes one explains it in a `## Context map`
  section of its body. Never blocks a merge.
- [Country Clicker's sources](docs/countryclicker.md) — `countryclicker/proto` and `countryclicker/map/boards/` (five map sizes), a
  second game's contract and board, each app's copy, how to regenerate them.
- [Git hooks](docs/git-hooks.md) — `./.githooks/install`, once per clone; what pre-commit, commit-msg and pre-push
  check.
- [Local full stack](docs/local-stack.md) — `deploy/docker-compose.yaml`: backend, frontend and postgres together.
- [A server restart reloads the page](docs/reload-on-restart.md) — the boot id on every answer, the page that reloads
  when it changes, why a wire change can be a hard switch, and the order of the deploys.
- [Independence of the apps](docs/app-independence.md) — each app builds from its own directory. No root build
  tooling.
- [Shared packages](docs/packages.md) — `packages/globe`, `packages/ui` and `packages/net`: what is in them and what stays in the app,
  the `file:` link, one three and one React (peer dependencies, `resolve.dedupe`), the app's flag atlas as
  `@flag-atlas/*`, the Vite, TypeScript, ESLint and Vitest settings, CI and Workers Builds' watch paths, Docker.
- [The video lab](docs/video-lab.md) — PRs 1 to 3 built 2026-11-20, PR 6 (the readout: the backoffice's Lab page,
  auth's `CountArrivals`) 2026-11-23, PR 4 (the war report, on) 2026-11-25: new video formats beside the clips, on the two
  accounts there are (no new TikTok account: 94% of its views are For You's), one pick a run by a coin (2 of TikTok's 3
  a day, half of YouTube's, a quarter since 2026-12-01), `post.experiment` on every post, 2 or 3 experiments at once for 10 days each and the
  owner's verdict; the owner's order (the narrated war report, POV, far invasion, rankings, call to arms, satisfying);
  the verdicts of 2026-12-01 (far invasion dropped, the carousel on TikTok alone) and the war report's interim reading; the war report in phases (designed 2026-12-01: the generator's phases, a line each, the camera and gold arrows, no effects; round 5 won by the phases 2026-12-02, its arrows redesigned and kept that day, on as the experiment `war-report-phased` beside the war report);
  the carousel (a list of countries in photos, on: its three lists and the measures chosen); the war report's bench
  (tones, models, Kokoro's Adam at 1.15, the owner's blind comparison before production, rounds run in a Claude Code
  session; round 1 won by the storyteller, round 2 by Sonnet, signed off 2026-11-25) and its subtitles in place of the
  headline; the war report posted: its brief, Sonnet's script in `choose`, the season's day, the episodes from the
  posts' records, Adam's voice in the render job; the costs.
- [A sold flag's anthem](docs/flag-anthems.md) — designed 2026-11-28, PR 1 (the game's library) built that day: optional, chosen by the player at
  the submission or by the holder later, from the game's library (the Navy Band's, picked by code) or a Wikimedia Commons
  link (public domain, CC0, CC BY, CC BY-SA, credited where it plays), never a file on the player's word; the checks in
  code (on Commons, audio, the licence, 30 days old, no problem tag, an MP3), the game's own copy, a Claude judge of the
  file's text (Claude hears no audio), Commons read again weekly; the wire, the page, what it does not do, the PRs in
  order.
- [Marketing emails](docs/emails.md) — designed 2026-11-30, slices 0 to 2 built that day (no time sold for a flag
  whose name another flag took, and its paywall's "Send it under another name"; the letterhead every mail wears,
  `cpletterhead`, the sign-in code and support's mails on it; consent), slice 3 on 2026-12-01 (the engine and its
  first scenario, a flag waiting, live at once) and slice 4 that day (each mail's funnel: sent, clicked, Stripe's
  page opened, paid), the backoffice's page not: promo sends every marketing mail,
  from scenarios kept as data (an audience in code, its steps, waits and words in four versions per language edited
  through Claude's tools) and one sequence per player; the opt-out (no row means in, the box at sign-in, Unsubscribe
  and one-click), the caps no scenario changes, the first scenario (a flag approved and never paid), the letterhead
  every mail wears, `news@`, the funnel to Stripe through an opaque `source`, the map, the slices in order.
- [The push ask](docs/push-ask.md) — built 2026-12-04, a fake door before web push: "Alert me when someone attacks my
  land?" after the flag's under-attack moment, to returning accounts, once answered never again; the steps kept in
  `auth.push_asks` beside the arrivals, `CountPushAsks` and the Lab's table; drop push under ~5% yes, build it on
  Android at 20%; ended 2026-12-09 at 71% yes; since then the browser's `granted` and `denied`, and one re-ask of a yes
  no browser answered, counted apart.
- [Web push attack alerts](docs/web-push.md) — PR 1 (backend, proto) built 2026-12-09, off behind `alerts.push.enabled`:
  the Discord ping's attack and caps on a second channel, a flag alerted with a link or a browser, the facts-only JSON
  payload the page words, `alerts.push_subscriptions` and `push_sends`, the VAPID key, the push services allowed; PR 2
  (the page) and PR 3 (the Lab) to come.
- [Chat moderation](docs/moderation.md) — the three layers (banned phrases at send, raid mode for guests, a Claude Haiku
  judge of reports alone) and the daily Claude audit; the policy the judge sends Claude and the audit reads: what stays,
  what goes, the mute steps capped at 24 hours and counted from the moderation history, usernames, reports, what goes
  to the operator, and what is not built yet.

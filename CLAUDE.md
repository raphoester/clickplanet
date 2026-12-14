# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Docs rule

**Document architectural decisions that are consequential or difficult to infer from the code.** Explain why they
were made, what constraints they impose and, when relevant, their trade-offs. Remove obsolete decisions. Do not
restate what the code already says, and do not keep a history of PRs or dates: git holds it.

**A `CLAUDE.md` holds only a summary and links.** The details live in a `docs/` folder beside it: [`docs/`](docs)
here for what the apps share, `apps/<app>/docs/` for each app. Read the doc of the area you touch before you
change it. When you change how something works, update its doc. When you add a topic, write a new doc and add
one line for it to the `CLAUDE.md` that indexes it. Never write the details into a `CLAUDE.md`.

## Structure

A monorepo with six independent apps: ClickPlanet's four, and Country Clicker's two. Each app's `CLAUDE.md` is the index of its docs:

- [`apps/frontend/CLAUDE.md`](apps/frontend/CLAUDE.md) — React/Three.js client (npm)
- [`apps/backend/CLAUDE.md`](apps/backend/CLAUDE.md) — Go API (Go modules)
- [`apps/backoffice/CLAUDE.md`](apps/backoffice/CLAUDE.md) — the operator's page at `backoffice.clickplanet.lol`, React (npm)
- [`apps/countryclicker-frontend/CLAUDE.md`](apps/countryclicker-frontend/CLAUDE.md) — Country Clicker's page,
  React/Three.js (npm)
- [`apps/countryclicker-backend/CLAUDE.md`](apps/countryclicker-backend/CLAUDE.md) — Country Clicker's Go API: guests and
  short matches in memory (Go modules)
- [`apps/mailroom/CLAUDE.md`](apps/mailroom/CLAUDE.md) — the Worker that posts players' email replies to the backend
  (Go, built to WebAssembly)

Three packages hold the frontend code the apps share, each linked into an app as a `file:` dependency:

- [`packages/globe/CLAUDE.md`](packages/globe/CLAUDE.md) — the globe renderer's generic parts (Three.js)
- [`packages/ui/CLAUDE.md`](packages/ui/CLAUDE.md) — the design tokens, the base CSS, the React parts both games show
- [`packages/net/CLAUDE.md`](packages/net/CLAUDE.md) — the network layer over Connect: streams, retries, health, reloads

Read the relevant app's `CLAUDE.md` before working inside `apps/` — this file only covers what's shared.

## Shared docs

- [Storefront and monetization](docs/storefront.md) — product decisions, delivery ownership and release gates.
- [Protobuf contract](docs/proto.md) — `proto/` is the one source of the API: one package per context, the contract
  rules, how to regenerate each app's bindings.
- [Boards](docs/boards.md) — why boards exist, the warped lattice to the bit, the size rule, the switch and its runbook.
- [Map geometry](map/README.md) — one Natural Earth source, seats, lakes, bridges; the regeneration checklist and why
  it renumbers every tile.
- [Provinces](docs/provinces.md) — fortify on admin-1 provinces joined under N tiles per board; names and overrides.
- [Quiz bank](docs/quiz-bank.md) — `quiz/bank.json`, in the backend only (the answers are in it); regeneration; priors.
- [Country Clicker](docs/countryclicker.md) — a second game that reuses ClickPlanet's code, never rewritten; its sources.
- [Shared packages](docs/packages.md) — only frontend code is shared; packages know no store, backend or language.
- [Independence of the apps](docs/app-independence.md) — each app builds alone from its own directory; no root tooling.
- [A server restart reloads the page](docs/reload-on-restart.md) — the boot id; a wire change is a hard switch; deploy order.
- [Git hooks](docs/git-hooks.md) — `./.githooks/install` once per clone; hooks check and never write.
- [Local full stack](docs/local-stack.md) — `deploy/docker-compose.yaml`: build, compose up, Country Clicker's database.
- [Silent local pages](docs/local-sound.md) — no sound from a local host; every Chrome an agent starts passes
  `--mute-audio`.
- [Production](deploy/vps/README.md) — why one droplet, traps, secrets, a new box, outside services, rollback.
- [The backend's context map](apps/backend/docs/context-map.md) — each PR's comment draws the arrows it changes.
- [The video lab](docs/video-lab.md) — the owner's rules for video experiments, how one runs and is judged, what was dropped.
- [A sold flag's anthem](docs/flag-anthems.md) — never on the player's word; the game's library; Commons not built yet.
- [Marketing emails](docs/emails.md) — opt-out, `news@`, no sign-in links, promo alone sends, caps in code.
- [Web push](docs/web-push.md) — caps shared with Discord, a facts-only payload, allowed push hosts, the ask's rules.
- [Chat moderation](docs/moderation.md) — the policy the chat judge sends Claude and the daily audit reads. It is
  embedded in the backend's prompt (`make moderation`): a change here changes the judge.

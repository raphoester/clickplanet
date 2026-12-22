# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

**Multiplayer globe conquest game**: players click tiles on a 3D globe to claim them for a country. Plain Three.js
driven imperatively, not React Three Fiber, under a React UI. This file is only an index (see the root
[Docs rule](../../CLAUDE.md#docs-rule)). Read the doc of an area before you change it, and read
[`DESIGN.md`](DESIGN.md) before you touch a style.

## Working on it

- [Commands](docs/commands.md) — dev cannot reach the production API; the fake backend, gated on DEV; a build that keeps it.
- [Testing](docs/testing.md) — Vitest on node, jsdom only when asked, no WebGL; the `earth-1` and `fixture-1` boards.
- [`DESIGN.md`](DESIGN.md) — the design contract: tokens only, one job per color, type, shape, zones, moods, motion.
- [Styling](docs/styling.md) — endless animations move only opacity and transform; no `:has(+ …)` in a list that
  grows; `ScrollArea`; iOS traps.
- [Protocol Buffers](docs/protobuf.md) — bindings in `src/gen/grpc`; convert int64 `bigint`s at the backend edge.
- [Static assets](docs/static-assets.md) — content-addressed files and their caching; board copies; plain-page traps.
- [Translation](docs/i18n.md) — no i18n library; whole sentences; facts from `domain/`; Claude-only translation; RTL.
- [Pages and routes](docs/routes.md) — why `/` is plain, the first-visit redirect, old flag addresses, unsubscribe.
- [Search](docs/search.md) — one description everywhere, true facts only, the Telegram title trap.

## Architecture

- [Architecture](docs/architecture.md) — no R3F; the layers; `domain/` returns facts; one `Backends` object.
- [Backends](docs/backends.md) — the stream envelope, reconnect traps, load-bearing options, retries, connection health.
- [Data flow](docs/data-flow.md) — refused-click modals and why; the click meter is the server's policy.
- [Stores](docs/stores.md) — state in feature Zustand stores, never tiles; feed hooks; self-reading stores.
- [The counts are the server's](docs/counts.md) — the browser counts nothing; one version rule; load order.
- [Screen](docs/screen.md) — phone thresholds, the sideways rail, one screen store, the desktop menu.
- [Board reload](docs/board-reload.md) — the page draws the board `GetMap` names and reloads on another, with a loop guard.
- [Stale build](docs/stale-build.md) — old builds get HTML for removed files: two reloads at most, no 404.
- [Sessions](docs/sessions.md) — credentials on the auth client only; one mint shared; Turnstile traps.
- [Sign-in](docs/sign-in.md) — buttons from options; the code must not leak; guest nudge moments.
- [Arrivals](docs/arrivals.md) — one-letter tracked addresses; the landing kept from the first page.
- [Click rollback](docs/click-rollback.md) — a rollback takes back only that click's paint, on any failure.
- [Stray fingers](docs/stray-fingers.md) — an iOS edge swipe leaves a stray pointer; end it by touch count.
- [`?diag`](docs/diag.md) — the phone report; token keys shown as a length only.

## Features

- [Chat](docs/chat.md) — no send retry, safe links, names by account, the locked guest room, seen marks, a line drawn
  only when it changes.
- [Charges](docs/charges.md) — switches one at a time, the inventory, each charge's aim, prediction and drawing.
- [Capitals](docs/capitals.md) — the crown drawn last, a badge counting every shield, the out-window pick.
- [The reach](docs/reach.md) — bridges drawn, takeable tiles ringed, a click out of reach stopped before it is sent.
- [Guides](docs/guides.md) — what the page showed once is the account's; nothing shows until known; a cache.
- [Front guide](docs/front-guide.md) — the account's takes decide; a first visit flies to an open front tile; the tap hand.
- [Ghosts](docs/ghosts.md) — fake raids for quiet first visits: paint only, never in battles.
- [Who is playing](docs/who-is-playing.md) — announce with a held token only; the roster keyed for life.
- [Nameplates](docs/nameplates.md) — names read by account id from one store; 5-minute freshness.
- [Player tags](docs/player-tags.md) — one tag per player, a fade instead of a cap, never on one's own click; a click
  opens the card, a drag still turns the globe.
- [Tile holder](docs/tile-holder.md) — hold, not tap; names a player only while the tile wears its last take's flag.
- [Territory card](docs/territory-card.md) — from orbit, a click asks about a territory and takes nothing.
- [Flag](docs/flag.md) — the lock is planet's; a pledge before the first click; no confirm step.
- [Flag catalog](docs/flag-catalog.md) — server flags merged with built-in ones; no read loop on unknown codes.
- [Flag submissions](docs/flag-submissions.md) — one flow from every door, the paywall, a taken name, Your flags.
- [Seasonal move](docs/move-offer.md) — free flag picker option and dismissible acquisition prompt.
- [Storefront](docs/storefront.md) — the flag preview, Shekel wallet, coin shelves and guest sign-in intent.
- [Store disclosures](docs/store-disclosures.md) — facts to check before enabling cosmetic sales.
- [Collectible art](docs/cosmetic-art.md) — nameplates, profile frames, season pins, emotes and map sizing.
- [Shop](docs/shop.md) — plans on one page, the withdrawal waiver, no checkout retry, a mail's source.
- [Cosmetics](docs/cosmetics.md) — permanent items, buyer-only order checks, public appearance and the fake checkout.
- [Coins](docs/coins.md) — earned balances, bonuses and freeze capacity.
- [Missions](docs/missions.md) — the page never decides done; one red per target.
- [Quizzes](docs/quizzes.md) — a state machine, the countdown on the compositor, leaving forfeits.
- [Minigames](docs/minigames.md) — live player matches; lazy; the globe sleeps under the match; only the own steering is predicted;
  rivals are drawn smooth, so nothing jumps under lag (`lagsim`).
- [Loop battle](docs/loop-battle.md) — `?loopTest=1`, browser only; the lab's battle tiles, camera, cut rule, rivals and defaults.
- [Clashes](docs/clashes.md) — "Clash" for players and code, "Battle" is the world battles'; the server opens the door, one quiet `GetClashRules`;
  facts by version; the picker is the globe's camera on a 2D canvas; the globe is the stage; one gold "at stake" look;
  edge arrows to far stakes; the splash on `startsAt`; the mode card once per account; one end card, then the payoff;
  every clash a pin on the map, placed by the globe, drawn in DOM; a chat room per clash, written only while seated.
- [Level](docs/level.md) — the page computes no XP; XP moves, never the level.
- [Titles](docs/titles.md) — the server's order; unknown titles still show; an unlock never closed unseen.
- [Badges](docs/badges.md) — by account id from one batched store; own changes written at once.
- [Moments](docs/moments.md) — one frame for every full-screen moment: opaque, three zones, one title and button size.
- [Streak moment](docs/streak-moment.md) — compared with what the account saw, never twice, a light loss screen.
- [Loss recap](docs/loss-recap.md) — why it exists, what a return is, told once.
- [Nudges](docs/nudges.md) — nudges vs moments; one queue; their order and timing.
- [Season](docs/season.md) — the season is the gamemaster's; rules only when asked; the day's reveal once.
- [Season standings](docs/season-standings.md) — columns show what earns points; the knock-out has no ranks.
- [Battle](docs/battle.md) — the kind, not the set's name; keyed by round; the start waits for the day.
- [Hall of fame](docs/hall-of-fame.md) — winners by table; `/archive` replays each era on its own board.
- [Support](docs/support.md) — sends never retried, files first, reports by account.
- [Sharing](docs/sharing.md) — one address decides the name; capture without `preserveDrawingBuffer`.
- [Player videos](docs/player-videos.md) — the browser-made 8 s video: who may, the `/v` address.
- [Clips](docs/clips.md) — the generator measures, the editor judges; a deterministic record; licences.
- [Clip appearances](docs/clip-appearances.md) — the clip notice and the opt-out.
- [Teasers](docs/teasers.md) — teaser stills made in the browser; the Bot Fight Mode trap.
- [Discord alerts](docs/discord-alerts.md) — no plain invite, a pledge before the trip, ping links.
- [Web push](docs/web-push.md) — browser-owned state, the prompt inside the tap, service worker rules, no iPhone.
- [Click juice](docs/click-juice.md) — the take puff, rising pitch, touch-only buzz; DOM so the globe sleeps.
- [Sound](docs/sound.md) — synthesized sounds; the audio context only while audible; iOS volume; silent on a local page.

## The globe (`src/app/viewer/`)

Its generic parts are the shared package [`packages/globe`](../../packages/globe/CLAUDE.md).

- [Viewer](docs/viewer.md) — the `useGlobe` rebuild rule, iOS viewport and capture traps, effect choices.
- [Render on demand](docs/render-on-demand.md) — frames drawn only on change; the loop sleeps after an idle minute; none
  under the phone's chat sheet.
- [Pixel ratio](docs/pixel-ratio.md) — the HD setting, `?gfx=` bisection, the ratio capped at 2, adaptive off and why.
- [Far side](docs/far-side.md) — the CPU culls chunks out of sight; outline culling.
- [Tile layout](docs/tile-layout.md) — compact vs plain layout, 4-byte strides, texture row limits, partial uploads.
- [Tile positions](docs/tile-positions.md) — rebuilt in a worker, bit-exact arithmetic, the hash check, CPU picking.
- [Zoomed-out view](docs/zoomed-out-view.md) — flags painted per landmass or province; the zoom brings provinces in.
- [Terrain](docs/terrain.md) — board-game terrain, a pinned palette, one light pass that never brightens.
- [The Void](docs/void-art.md) — play on a local world, run the standalone experiment and read the organism at each zoom.
- [Country outlines](docs/country-outlines.md) — outlines on cell edges, straight, a screen-pixel width.
- [Board scale](docs/board-scale.md) — page thresholds are functions of the board's scale.

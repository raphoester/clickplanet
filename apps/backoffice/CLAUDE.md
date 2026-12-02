# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

**The operator's page, at `backoffice.clickplanet.lol`.** It calls the backend's `AdminService`s. It is a third
app: it imports nothing from `apps/frontend`. This file is only an index (see the root [Docs rule](../../CLAUDE.md#docs-rule)):
each line names a doc in [`docs/`](docs) and says what is in it.

## Working on it

- [What this is](docs/overview.md) — the pages, by menu group, and what is left of the plan.
- [Commands](docs/commands.md) — `npm run dev` (port 5174), `demo`, `build`, `test`, `lint`, `proto`, `map`.
- [How it reaches the API](docs/api.md) — `src/api.ts`, the backend's admin listener, sign-in with Google, the
  `cp_admin` cookie.
- [Running it locally](docs/running-locally.md) — `npm run demo` on a made-up backend in the page; or the backend
  config it needs: auth on and an admin listener.
- [Deploy](docs/deploy.md) — the `clickplanet-backoffice` Cloudflare Worker.
- [Layout](docs/layout.md) — the `src/` tree, one line per file.
- [Boards on the page](docs/boards.md) — every board in `/map/boards` bundled by name with its capitals (`npm run map`,
  `boardOf` refuses another), each one's places rebuilt once when an answer names it, the pages that place tiles and the board each reads,
  the sizes tuned on `earth-1` read at a board's spacing (`scale.ts`), and `fixture-1`, the tests' second board.

## The pages

- [The menu](docs/menu.md) — a burger drawer below 1024px, a sidebar from 1024px; the page and the report or player
  open on it in the address bar.
- [Every action, on every page](docs/actions.md) — every change asks first, then says what the server answered.
- [The home page](docs/home.md) — how the game is doing, counted and charted on the page from raw reads.
- [Answering a note](docs/notes.md) — the Ideas and bugs inbox: the open notes first, one note with its conversation
  by email, an answer that asks first and names the address, or a close, then the next.
- [Who sent a note](docs/note-sender.md) — every note comes from an account.
- [A note's photos and videos](docs/note-media.md) — how a note's files are shown.
- [Acting on a report](docs/reports.md) — the Reports inbox: the list with what was said, one report, one verdict that
  acts and closes it, then the next.
- [The player page](docs/player-page.md) — one search box, a sortable table, and one player: where it stands, every
  tool on it (a reason with each mute, unmute and rename), its moderation history: what Claude and the operator did,
  and why, and every name it held before.
- [Graffiti](docs/graffiti.md) — the swastikas and banned words the vandal squad flagged, a text with its word and how
  sure, each drawn from the tiles' places on the board it names, north up over the land around it, for a person to
  judge; its painter's ban and revert beside it.
- [The map tools](docs/map-tools.md) — download a replay, its eras kept: each board the world played, and when.
- [A country on the page](docs/countries.md) — typed by its id and named below it, a flag opened since by the server's
  list, read at load and by the Flags page; a flag is an emoji, a sold flag's picture, or a plain grey flag for one the
  page does not know.
- [Flags](docs/flags.md) — the sold flags: one opened by hand (a name, a picture uploaded, an end, a capital, asked
  first with what it costs), each with its capital, its days left, ended (free to claim) or removed, Add days, Rename
  and Remove with a note its holder reads; `flags.v1.AdminService`.
- [Flag submissions](docs/flag-submissions.md) — the flags players submit, under Moderation: an inbox, the picture as
  drawn and on a tile, a photo warning, the capital on a planisphere that zooms out to the world with the other capitals,
  moved before Approve, the capitals near it and the flags of the same name, Approve or Reject with the reason the
  player reads, then the next; Claude's rejection reopened for a verdict; an approved new flag opened once paid for;
  one letter to the founder per submission, and its reply marked in the list.
- [Clip stats](docs/clip-stats.md) — the daily numbers of every post the game made, from `publishing.v1`, and a CSV of
  them.
- [The Lab](docs/lab.md) — the video lab's readout: each experiment on each platform against the control of the same
  days, counted on the page from the snapshot rows and charted (views per arm, by day, the signs, one color per
  experiment), and each day's arrivals by platform (`auth.v1`'s `CountArrivals`).
- [Videos](docs/videos.md) — the season-end videos: uploaded from the Mac, downloaded with their caption on a phone.
- [Promo](docs/promo.md) — the battle teasers: the background library (upload, remove) and each rule set's cards, written with
  `{path}` placeholders of the rules (planet's, the bonuses' under `bonuses.`, the boxes' under `boxes.` and the quizzes' under `quizzes.`) or the battle's points from a picker and shown as players will read them, in a ×3
  example battle; `promo.v1.AdminService`.
- [Ops](docs/ops.md) — the Timeline: what the gamemaster does next, drawn from its reads; `ReconcileTitles`, after a
  deploy; Link Discord members, the players in the Discord server no sign-in linked; Game rules: planet's sets, made
  and edited; Box & quiz rules: the boxes' sets, what a box or a right answer holds (the bonuses'), and the quizzes', the same way; the antibot's rule sets, in a form read off the proto; the flag missions' numbers; what each mission pays in coins (one document, no sets); each shows what a save changes; the rule schedule:
  which set plays when, a battle's points' times, entries to come added and changed, and each season's Final Battle
  among them; the seasons: picked by their start and end times, with their Final Battles, added, moved and deleted;
  every time in the operator's own zone, and what the server will refuse in red as it is typed.
- [Connecting Claude](docs/connect.md) — `/connect`, off the menu: the operator lets Claude in as a connector, Allow or
  Deny; the request kept for the tab through the Google sign-in.

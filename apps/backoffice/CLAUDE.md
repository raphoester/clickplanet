# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

**The operator's page, at `backoffice.clickplanet.lol`.** It calls the backend's `AdminService`s. It is a third app:
it imports nothing from `apps/frontend`. This file is only an index (see the root
[Docs rule](../../CLAUDE.md#docs-rule)).

## Working on it

- [What this is](docs/overview.md) — flags as emoji, the Intl `x`-code trap, ids with Copy, phone layout, routes.
- [How it reaches the API](docs/api.md) — binary protobuf, the Google-only `cp_admin` session, `/connect` kept per tab.
- [Running it locally](docs/running-locally.md) — `npm run demo` with no backend; the backend config for dev.
- [Deploy](docs/deploy.md) — the Worker; the domain set in the dashboard; the CSP.
- [Boards on the page](docs/boards.md) — boards by name, rebuilt once per answer, replays keep eras, sizes scale.

## The pages

- [Every action, on every page](docs/actions.md) — every change asks first; a revert only after its dry run.
- [The home page](docs/home.md) — raw reads counted on the page; a refresh reads only new changes.
- [Answering a note](docs/notes.md) — the open notes are the server's rule; a send names the address.
- [Acting on a report](docs/reports.md) — one verdict form; steps stop at a refusal; reasons kept.
- [The player page](docs/player-page.md) — an account or an address; "Unnamed" means a script; who acted; why a ban.
- [Graffiti](docs/graffiti.md) — judge by eye, act on the first painter, ban before revert.
- [Flags](docs/flags.md) — open asks first; a removal needs a note; the server judges names.
- [Flag submissions](docs/flag-submissions.md) — the photo warning, the capital moved before approval, one letter each.
- [AI evaluations](docs/evaluations.md) — scorecards, blind reviews, disagreements and advisory decisions.
- [Clip stats and the Lab](docs/lab.md) — rows counted on the page, each experiment against its control.
- [Videos](docs/videos.md) — upload with progress; a refused name not resent; CSP and CORS.
- [Promo](docs/promo.md) — the teaser cards editor: the page's fill mirrors the server's; save blocked on problems.
- [Commerce](docs/commerce.md) — monthly shop charges, recurring costs, actual settlement and break-even by currency.
- [Ops](docs/ops.md) — the rule pages edit sets as the backend plays them; rules for the schedule and the seasons.

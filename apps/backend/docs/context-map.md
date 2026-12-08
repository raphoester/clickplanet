# The context map

The owner reviews a pull request by its context map, not by its code: the modules, the arrows between them, and the
pattern of each arrow. So the map is read from the code by a tool, `cmd/contextmap`, and never drawn by hand or by
Claude: a map drawn by an author can be wrong, and nobody would see it. The author writes only why each new arrow is
there.

## An arrow

**An arrow means "depends on": it goes from the downstream module to the upstream one**, the module whose language the
downstream speaks. It is the direction `cmd/api/modules_test.go` checks for cycles (see
[Bounded contexts](bounded-contexts.md)), so a cycle shows as a loop. An event goes the other way on the wire: the
listener depends on the emitter.

`cmd/contextmap` reads every package under `internal/` with `go/types` (tests and the `testing` tag left out) and finds
four kinds of arrow, each with its items:

| kind | pattern | found where a module | items |
|---|---|---|---|
| `calls` | a sync Connect call (see [Calling another module](composite-layer.md#calling-another-module)) | uses another module's request or response type, matched to its method through the generated `*ServiceClient` | `InternalService/GetSale` |
| `hears` | an event on Redis Streams | subscribes with `cpredis.Subscribe`, `SubscribeBatch` or `SubscribeMoved` to another module's type | `TilesTaken` |
| `commands` | a command on Redis, in the upstream's words | uses a type of another module's `commands.proto` | `RefuseCaller` |
| `speaks` | none known | uses another module's proto types in any other way, with no arrow of the three above to it | the types |

A package under `internal/shared/` is the platform's, not a module's, and draws no arrow: `cpflags`, the flags the
game ships with and the shape of a code, is read by modules that speak no flags. Until 2026-12-02 it was a `shared`
arrow to `flags`.

A `speaks` arrow is a question for the review: the tool does not know its pattern. A call made over ssh by a module's
code is a `calls` arrow: it decodes the method's response. A job under `cmd/` is not read: its ssh calls are an
operator's, not a module's (the clips job, `cmd/clips/internal/`, see [Bounded contexts](bounded-contexts.md)).

## On each pull request

The `context map` workflow (`.github/workflows/context-map.yml`) runs on each pull request that changes the backend or
the protos, and again when its body is edited. It reads the map at main as it is now (the merge commit's first parent)
and at the merge commit, and posts one comment, which it updates after each push:

- **The local map**: each module whose arrows changed, with every arrow it holds after the PR and the modules they go
  to. A new arrow is green, a removed one red, a kept one grey; a changed arrow's label lists `+` and `−` items.
- **A table of each arrow that changed**: its pattern, its items, and whether the PR body explains it.
- **The full map**, folded.
- With no change: "No change to the context map", and the full map.

The pictures are kept on the branch `pr-assets/context-map-<PR number>` and linked at their commit: a PNG of each, drawn dark by headless Chrome, because the GitHub app cannot open an SVG, and a link to the SVG, whose arrows name their items on hover. The
comment never fails the workflow, and nothing blocks a merge: it is a review aid.

## What the author writes

**A pull request that changes an arrow has a `## Context map` section in its body.** For each new, removed or changed
arrow, one line that names it as `from → to` (or `from -> to`) and says:

- why the downstream needs the upstream, and why in this direction;
- why this pattern (a call, an event or a command), and what the other choice was.

The comment marks each arrow the section names with ✅, and lists the ones it does not name.

## The committed map

`make context-map` writes the full map's picture ([`context-map.svg`](context-map.svg)) and the table of every arrow
([`context-map-arrows.md`](context-map-arrows.md)) into `docs/`. A PR that changes an arrow runs it and commits the
result; the comment says when they are stale.

## What it does not show yet

- The arrows inside a module (planet's concepts).
- The frontend, the backoffice and the connector as callers of the public and admin services.
- The systems outside: Stripe, Zernio, Discord, Claude, R2.

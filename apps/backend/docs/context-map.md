# The context map

**The owner reviews a pull request by its context map, not by its code**: the modules, the arrows between them, and the
pattern of each arrow. So **a tool reads the map from the code** (`cmd/contextmap`), and nobody draws it, by hand or by
Claude: a drawn map can be wrong, and nobody would see it. The author writes only why each new arrow is there.

## An arrow

- **An arrow means "depends on": it goes from the downstream module to the upstream one**, whose language the downstream
  speaks. It is the direction `cmd/api/modules_test.go` checks for cycles, so a cycle shows as a loop. An event goes the
  other way on the wire: the listener depends on the emitter.
- **Three kinds of arrow**: `calls` (a sync Connect call), `hears` (an event on Redis Streams) and `speaks` (any other
  use of the other module's proto types). **A `speaks` arrow is a question for the review**: the tool does not know its
  pattern.
- **`internal/shared/` draws no arrow**: it is the platform's, not a module's (see [Shared](shared.md)).
- **A job under `cmd/` is not read**: its ssh calls are an operator's, not a module's (see
  [Bounded contexts](bounded-contexts.md)). A call over ssh from a module's own code is a `calls` arrow.

The arbitration arrows illustrate both patterns. A judge needs an immediate answer, so it asks over Connect.
A mistake is a fact recorded later. Flags and chat hear it over Redis, and each decides what still applies.
Both arrows point to arbitration. Advice in the antibot has no action to reverse.

## On each pull request

The `context map` workflow (`.github/workflows/context-map.yml`) comments on each pull request that changes the backend
or the protos, and updates the comment after each push: the local map of each module whose arrows changed, a table of
the changed arrows with whether the body explains each, and the full map. **It never fails and never blocks a merge**:
it is a review aid. The pictures are PNGs kept on the branch `pr-assets/context-map-<PR number>`, because the GitHub app
cannot open an SVG.

## What the author writes

1. **Give a pull request that changes an arrow a `## Context map` section in its body.** One line for each new, removed
   or changed arrow, named `from → to`, that says:
   - why the downstream needs the upstream, and why in this direction;
   - why this pattern (a call or an event), and what the other choice was.
2. **Run `make context-map` and commit what it writes**: [`context-map.svg`](context-map.svg) and
   [`context-map-arrows.md`](context-map-arrows.md). Never edit them by hand: the workflow compares them byte for byte
   with the tool's output, and says when they are stale.

## Not shown yet

- The arrows inside a module.
- The frontend, the backoffice and the connector as callers of the public and admin services.
- The systems outside: Stripe, Zernio, Discord, Claude, R2.

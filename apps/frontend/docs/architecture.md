# Architecture

**Multiplayer globe conquest game** — users click tiles on a 3D globe to claim
them for a country.

The app is **plain Three.js driven imperatively**, not React Three Fiber. R3F is
not a dependency and should not be reintroduced without a reason: scene setup
here is a state machine with an order to it, and the resources it allocates have
to be released by hand.

The layering exists to keep that imperative part as small as possible:

```
domain/    no GPU, no DOM, no React — plain functions and data
backends/  the wire protocol
app/viewer/ WebGL, and the React hooks that own its lifecycle
app/play/   the game screen, where the features meet
app/       components
```

The generic globe and the shared UI pieces are not in `src/`: they are the packages `@clickplanet/globe` and
`@clickplanet/ui` at the repo's top level, which Country Clicker uses too. See [Shared packages](../../../docs/packages.md).

## The backends reach the page as one object

**`main.tsx` builds one `Backends` and hands it to `PlayScreen` whole.** `Backends` is declared in
`app/play/PlayScreen.tsx`, the one place that reads it. Each branch of `main.tsx`, the fake and the real one, fills it,
and one `start` renders the page with it. A new backend is a field of `Backends` and a line in each branch.

- **A field is always there**, so `PlayScreen` does not check for it. Only `gifs` can be `undefined`, with no KLIPY key.
- **`PlayScreen` still gives each feature its backend as a prop.** The components and hooks take what they use as a
  required input, and do not check for it. Their tests give them a fake, never `undefined`. A backend is optional
  below `PlayScreen` only where it can really be absent: the flag's chat room before a flag is held, the card's reporter
  on the player's own card, and `createGlobe`'s clicks, bonuses, bombs and shields on the archive and clip pages.

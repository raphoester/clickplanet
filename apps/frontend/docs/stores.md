# Stores

**A feature's state lives in its own Zustand store, not in `PlayScreen`.** `PlayScreen.tsx` is where the features
meet, and it grew from 6 hooks to 61 in seven weeks. Each piece of state it held made the whole screen render again on
a change, and was passed down by hand to the components that showed it.

A store sits in its feature's folder as `<feature>Store.ts` and exports one hook, `use<Feature>`, made with `create`. It
holds the state and the verbs that change it, and saves itself where it must (a `subscribe` that writes `localStorage`).
`app/settings/displaySettingsStore.ts` is an example.

- **The component that shows the state reads the store itself.** `PlayScreen` reads a store only for what it draws or
  hands a hook or the globe itself, never to pass a value down. It reads plain fields where it can (the click budget's
  sign-in multiplier, not the reading), so a store that changes often does not render the whole screen.
- **A selector returns a field or a plain value.** A selector that builds a new object or array on each call makes
  React render without end: build it in the component with `useMemo`, or wrap the selector in `useShallow`.
- **The tiles never go in a store.** The map, its 100 ms batches and the counts stay in `MapTiles` and reach the globe
  without React (see [Data flow](data-flow.md)); React gets samples. A store is for what a person reads on the screen.
- **A backend that already holds and tells a state is read as it is.** `AccountStore` and `ConnectionHealth` subscribe
  and notify by hand, which is what a store does.
- **What a backend sends goes into its store from a feed hook** (`useRosterFeed`, `useClickBudgetFeed`, …) that
  `PlayScreen` calls with the backend. The hook subscribes, writes the store, and puts the store back to its start when
  it stops, so nothing stale shows after it and StrictMode's second run follows one stream.
- **What the globe tells goes into its feature's store.** `useGlobe` hands `createGlobe` the verbs of those stores, and
  puts the stores back to their start when it unmounts.
- **The country played is a store** (`useCountry`), but `useKeepCountry` writes it only from the page's first render,
  never on import: the home page and the front guide tell a first visit by the stored country's absence.
- **A test sets a store with `setState` and puts it back in `afterEach`**: the store lives as long as the module.

## The news line

**The line at the top shows one news at a time, the newest** (`useNews`, `newestNews`). It keeps the last news of each
kind in the order they were told; when the newest is done, the one before it shows again.

## A store that reads by itself

**When many components each show one entry of the same backend data, by id, the store reads it, not the
components.** The [badges](badges.md) and the [nameplates](nameplates.md) work so: a name anywhere asks for its
account's nameplate and badge.

- **A component asks, and reads a plain value**: `useBadge(accountId)` selects `badges[accountId]` and asks the store in
  an effect after each render. Asking for an entry that is fresh or being read costs a map lookup.
- **What is asked within a frame goes out in one call**, cut at what the server takes: never a call per component.
- **No entry is read twice at once**, and **an entry is fresh for a while**, then read again the next time it is
  asked. An entry the server left out is kept as "none", so it is not asked again either.
- **A failed read changes nothing on screen** and puts those entries off: what was shown stays.
- **What the page learns itself is written at once** (`wear`, `own`), and **a read sent before it is not kept** for
  that entry: it would bring back what the page just changed. `expire` is for a change the page knows of without
  knowing what it is: the entry is read again.
- **What another feed already says is written at once** (`learn`): the roster's lines name every player online with no
  read.
- **A reader that must not show an entry unread waits for it** (`whenRead`): the chat holds a message until its names
  are read, or a wait has passed, rather than draw a blank name.
- **The bookkeeping is not state**: what is being read, asked, or due again lives in the store's closure, so it never
  renders anything.

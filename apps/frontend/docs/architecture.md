# Architecture

**Plain Three.js driven imperatively, not React Three Fiber.** Scene setup here is a state machine with an order, and
the GPU resources it makes must be released by hand. R3F is not a dependency: do not add it back without a reason.

## The layers

**The layers keep the imperative part as small as possible.**

- `domain/`: no GPU, no DOM, no React. Plain functions and data: the logic worth testing.
- `backends/`: the wire. Each of the backend's bounded contexts keeps its own contract here, and two contracts share no
  types (`backend.ts`, the tiles, and `chat.ts`, the chat), as on the server.
- `app/viewer/`: WebGL, and the React hooks that own its lifecycle.
- `app/play/`: the game screen, where the features meet.
- `app/`: the components.

The generic globe, the shared UI and the network layer are not in `src/`: they are `packages/globe`, `packages/ui` and
`packages/net`, which Country Clicker uses too. See [Shared packages](../../../docs/packages.md).

## `domain/` returns facts

- **No words and no locale.** A domain function returns a kind, a number or a `Countdown`, and `app/` words it in the
  page's language. See [Translation](i18n.md).
- **A function that changes nothing hands back the value it was given** (the leaderboard's badges, the chat log): a
  quiet board or an echo of a line already shown then costs no render.
- Both games keep chat lines in time order, breaking ties by id. The shared log inserts a live message or
  announcement in place in a new array. Only a history batch needs a set of ids and a sort.
- **Ties break on the country code** (the leaderboard, a landmass's leader), so rows of equal rank stop swapping.
- **The chat log merges two sources that overlap** (`addMessages`, in `packages/ui`). Your own message comes twice (the
  `SendMessage` answer and the broadcast), and the history is read after the stream is already open. So the log drops a
  message id it holds, orders on the server's time and keeps 200.
- **A name's colour is a hue, nothing more** (`authorColor.ts`). The saturation and the lightness are fixed in the CSS,
  so no pick is unreadable on the dark panel. A guest, and a player who picked no colour, are grey: the grey is a reason
  to pick one.
- **A streak flame shows from 3 days** (`streakShown`): every player of today has 1, so a short run means nothing.
- **A click lands where its press lifted** (`ClickOrDrag`, in `packages/globe`), not where the `click` event says. iOS
  puts a quick second tap's click where the first tap was (WebKit bug 216681), so two taps on two tiles side by side
  took the first one twice. A press that moves (6 px, 12 px for a finger) or that a second finger joins is a drag, and
  its click is dropped: the browser sends `click` after a drag too, so turning the globe took the tile under the cursor.

## The backends reach the page as one object

**`main.tsx` builds one `Backends` and hands it to `PlayScreen` whole.** `Backends` is declared in `PlayScreen.tsx`, the
one place that reads it. The fake branch and the real branch of `main.tsx` each fill it, and one `start` renders the
page with it. A new backend is a field of `Backends` and a line in each branch.

- **A field is always there**, so `PlayScreen` does not check for it. Only `gifs` can be `undefined`, with no KLIPY key.
- **`PlayScreen` gives each feature its backend as a required prop.** A component or a hook does not check for it, and
  its tests give it a fake, never `undefined`. A backend is optional below `PlayScreen` only where it can really be
  absent: the flag's chat room before a flag is held, the card's reporter on the player's own card, and `createGlobe`'s
  clicks, bonuses, bombs and shields on the archive and clip pages.

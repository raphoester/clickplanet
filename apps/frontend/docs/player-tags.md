# Player tags

A small pill on the globe shows who clicked: the player's worn title and name, at the tile of their last click.
Country Clicker shows a seat's name the same way; both games draw it with one part, `createClickPlates` in
[`packages/globe`](../../../packages/globe/CLAUDE.md) (`clickPlates.ts`, `clickPlates.css`).

## What a player sees

- **One tag per player**, at their last click. A new click moves it and starts its clock again.
- **8 s whole, then 2 s of fade** (`SHOWN_SECONDS`, `FADE_SECONDS` in `app/viewer/playerTags.ts`). The fade is the
  answer to a crowd; there is no cap on the count.
- **No name covers another** (`shownPlates`): the tags keep the order they came in, and a tag that would cover an
  older one waits hidden until there is room. A tag behind the globe is hidden.
- **Only clicks since the page loaded.** Nothing is read back at load.
- **Never the page's own click**: Country Clicker shows none for the own seat either. The own click is skipped
  where it is painted, and a tile update that names the page's own account (another tab) is skipped too.
- **A bonus that changes many tiles is one click at its origin**: a spread or an enclosure tags the tile clicked, a
  bomb its point of impact, a virus the tile it was used on. A virus's later ticks show none.
- **No tag** for a click that only strikes a shield (no tile changed owner), a mine that explodes, a trap, and
  every change no player clicked: a revert, an operator's write, a board switch, a season's wipe.
- **The tag takes no pointer** (`pointer-events: none`), so a tap on it reaches the tile under it. The layer sits
  in the globe's container, under the page's zones.

## Who clicked

The planet stream names the account: `by_account_id` on a `TileUpdate` that is `clicked`, on `BombDropped`, and on
the `VirusSpread` of a virus's use (see [Protobuf contract](../../../docs/proto.md)). `planetBackend.ts` gives it to
the globe as `by` on `Update`, `BombDrop` and `VirusSpread`. The stream carries no name and no title.

`PlayerTag` (`app/tags/PlayerTag.tsx`) reads both from the stores the chat reads: the name, color and guest name
from [nameplates](nameplates.md), the worn title from [badges](badges.md) (`WornTitle`). Both stores batch and keep
what they read, so a player who clicks 100 times is read once. The name is in a `<bdi>`, cut with an ellipsis at
the pill's width, so a long name and an Arabic name both sit right. The pill stays empty, and hidden, until the
name is read.

The tag is a component of its own on purpose: a later frame or cosmetic is a change to `PlayerTag` alone.

## The parts

- `packages/globe/src/clickPlates.ts` — the layer: a plate per key, placed each tick from the camera, hidden behind
  the globe or under an older plate, its fade, its removal. It knows no game: the caller fills the plate's element.
- `app/viewer/playerTags.ts` — ClickPlanet's use of it: the times, the skips (nobody, the own account, the setting
  off), and what the frame loop is told.
- `app/tags/playerTagWriter.tsx` — a React root per plate, so the globe's code stays plain DOM. The root is
  unmounted when its plate goes.
- `app/viewer/globe.ts` — shows a tag from the updates, the bombs and the virus's use, and places the tags in
  `driveBlasts` with the other DOM marks.

## The frame loop

A whole tag needs no frame: it is placed when the globe draws or on the idle tick. Only a tag that fades asks
for ticks (`clocked` in `startAnimation`), for its 2 s. See [render on demand](render-on-demand.md).

## The setting

"Player names on the map" in Settings, on by default (`playerTags` in `domain/displaySettings.ts`, kept with the
other display settings). Off, no tag is made and those shown are removed at the next tick.

## Measures (2026-12-09)

- **The wire**: 38 bytes more on a clicked tile update (the 36 characters of an account id, a tag and a length),
  asserted in `listen_for_events_handler/sink_test.go`. A tile a spread, an enclosure or a virus's tick took
  carries none.
- **Frames**: headless Chrome on an M2 Max, 390 px wide, 50 named players clicking 25 times a second in one
  region, 56 plates of which about 26 shown: 60 frames a second, 95th percentile 16.7 ms, no frame over 33.4 ms,
  the same with the CPU slowed 4 times. The setting off gives the same numbers.

## The fake

`VITE_FAKE_BACKEND=1`: six named players walk and click, with titles, a long name, an Arabic name and guests
(`backends/fakeCrowd.ts`). The fake's scattered bots name nobody. In the console, `crowd(50)` makes 50 named
players click around the last tile clicked.

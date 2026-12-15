# Styling

**[`DESIGN.md`](../DESIGN.md) is the design system**: read it before touching a style. Plain CSS files beside their
components; no preprocessor, no CSS-in-JS.

- **Code that draws outside CSS reads the tokens too**: the share card with `getComputedStyle` at draw time, the medals
  through `style`. The home page and the plain pages link `src/tokens.css` themselves. `designTokens.test.ts` reads the
  shared packages' files as well.
- **A component's CSS must not restate a shared box's height, padding, radius or font-size**, phone sizes included
  (`.button`, `.icon-button`, … in `@clickplanet/ui/base.css` and `index.css`). The old Discord button set its own
  height, and the phone rule it carried overrode the shared one: a 56px slab beside a 40px button. An anchor styled as a
  button needs only `display: flex`, centring and `text-decoration: none`.
- **An author's colour is computed once**: the TS sets `--author-hue` from `hueOf`, and the CSS builds the stripe, the
  name colour and the glow from it. Computed in two places, it came out with two saturations.
- **The leaderboard's delta badge never dips below where it rests**: the rows are 25px, and a badge that starts low
  lands on the count below. Its `animation-duration` is set from `DELTA_HOLD_MS`, so the fade ends as the badge is
  dropped.

## Endless animations

**An endless animation moves only `opacity` or `transform`.** The compositor (the part of the browser that moves
finished layers on the GPU) plays those alone. An animated `box-shadow`, colour, `filter` or dash offset repaints the
element on the main thread every frame, for as long as it is on screen, and a bonus held and never used wears its glow
for days. Measured: a held bomb cost 21–23% of a core and 122 repaints a second; after, 9–12% and 2–4.

- **A glow is drawn once, on a pseudo-element, and only fades.** A colour cycle is layers that fade over each other. A
  hard shadow that moves is its own silhouette, moved with the same transform.
- **It plays as `var(--endless, running)`**, the last word of its `animation` shorthand. `globe.ts` puts
  `data-unwatched` on `<html>` a minute after the last input (the rule that stops the spin, see [Drawing only when
  something changed](render-on-demand.md)), which sets `--endless: paused`. The next input resumes every animation.
- **Not a spinner the player waits on, and not a finite animation**: one that starts on a page nobody watches would
  stay on its first frame, often invisible.
- **`endlessAnimations.test.ts` enforces it**, with the waits above and the marching dashes of an armed bonus (shown
  only while the player aims) as the only exceptions.

## Lists that grow

- **No rule reads the next sibling (`:has(+ …)`, `:has(~ …)`) in a list that grows**: each item added makes the
  browser restyle every item. The chat's balloon tails did, 35–60 ms for each new message on a 2021 Android phone; the
  log now sets a class (see [Chat](chat.md#drawing-the-log)).
- **The animation each new item plays moves only `opacity` or `transform`**, as an endless one does: a busy chat plays
  one every few seconds. The chat's light on a new line animated a `box-shadow`, and that was most of what an open chat
  cost a phone.

## A panel that scrolls

- **`@clickplanet/ui/ScrollArea.tsx` is the one scrolling body of every panel, and it fades its bottom edge only while
  more is below.** When each panel drew its own fade at all times, each content padded its bottom to escape it, and a
  panel that missed the padding hid its last line (the sign-in modals' "Privacy policy"). So no content pads for the
  fade, and no panel turns it off.
- **The scrolling body is `position: relative`.** Without it, absolutely placed spans inside (the board's `.sr-only`
  text) took an outer element as their containing block, stretched the outer scroller, and the wheel slid the leader's
  frame away over a blank panel. Something meant to stay put over a scrolling body goes outside the `ScrollArea`.
- **A modal has `--space-5` on every side**, and its scrollbar sits in that padding. A `Modal` with no `onClose` has no
  ×, and Escape and the backdrop leave it open (the warning before an alt ban).

## Words in every language

**A box that holds a word is as wide as the word, never a fixed width**: German, Polish and Brazilian Portuguese run up
to 30% longer than English. **A side is `start` or `end`, never `left` or `right`**, since Arabic mirrors the page
([Right to left](i18n.md#right-to-left)).

- **A row of tabs** sizes each to its word and shares the room left. The phone's tab bar shows icons alone, of one
  width: sized to "Classement" and "Chat" they were uneven.
- **The dock's bonus slots keep their width**; only a longer name widens its own slot. Making every slot as wide as the
  widest pushed them over the clicks left.
- **A chip that must stay one line** is never narrower than its words (`min-width: min-content`).
- **A line that may get long wraps only when it does not fit** (`text-wrap: balance`); a label goes above its value when
  both do not fit beside a button.
- **A hero word that cannot wrap** is sized to its box: its box is a container and the font size has a `cqi` bound.
  One word wider than its box spilled to one side and looked off centre.
- **A fixed column** (the board's numbers) keeps its width, and its head's note in `notes.json` tells the translator to
  keep the word short.
- **Measure every panel in every language** at 360px, 390px and 1280px wide, with the bank not full too: a full bank
  hides the countdown, and that measure once missed an overflow.

## Debugging a phone layout

**Do not resize the browser window.** macOS keeps a window far wider than the 768px breakpoint, so the phone form
never engages. Forcing the media queries in the CSSOM tests the rules, not the device.

1. `npm run dev`
2. `npm run mobile -- http://localhost:5173/play --open-menu --out /tmp/shot.png --eval '<js>'`. It drives Chrome's
   real device emulation (viewport, pixel ratio, touch, iOS user agent) in a throwaway headless profile. `--eval`
   prints a value from the page: measure boxes with `getBoundingClientRect()` rather than eyeball a screenshot. A phone
   on its side is `--w 750 --h 340` (iPhone 14) or `--w 568 --h 320` (iPhone SE). `npm run mobile -- --help` lists the
   rest.
3. Judge a mouse desktop in the browser pane: `npm run mobile` is a touch phone at every width.

The emulator misses two iOS traps:

- **Safari zooms the whole page in when a text field under 16px takes focus**, and never zooms back. At 14px the chat
  input's zoom pushed the send button off screen. Keep every `input` at 16px or more.
- **`100vh` is the height with the browser's toolbars hidden**, and this page never scrolls them away. A `Modal` sized
  `100vh` put the player card's bottom under the toolbar. Size a full-screen layer with `position: fixed; inset: 0`.
  `overscroll-behavior: none` on the root stops pull-to-refresh.

The asks never show in `npm run mobile`: they skip a first visit, and its throwaway profile is always one.

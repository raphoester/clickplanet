# Styling

**[`DESIGN.md`](../DESIGN.md) is the design system**: read it before touching a style. Plain CSS files beside their
components; no preprocessor, no CSS-in-JS.

- **Load the app tokens.** `src/tokens.css` imports the shared defaults, then sets ClickPlanet's colors and depth.
  The home page and the plain pages link it directly. The share card reads the computed values at draw time.
  `designTokens.test.ts` checks the app and shared stylesheets.
- **Keep static rows flat.** Use `.panel-box` for repeated rows and the picked state for selection. The app's
  `index.css` supplies the fine border, light relief on interactive cards and dark text on bright controls.
- **A component's CSS must not restate a shared box's height, padding, radius or font-size**, phone sizes included
  (`.button`, `.icon-button`, … in `@clickplanet/ui/base.css` and `index.css`). The old Discord button set its own
  height, and the phone rule it carried overrode the shared one: a 56px slab beside a 40px button. An anchor styled as a
  button needs only `display: flex`, centring and `text-decoration: none`.
- **An author's colour is computed once**: the TS sets `--author-hue` from `hueOf`, and the CSS builds the stripe, the
  name colour and the glow from it. Computed in two places, it came out with two saturations.
- **The leaderboard's delta badge never dips below where it rests**: the rows are 25px, and a badge that starts low
  lands on the count below. Its `animation-duration` is set from `DELTA_HOLD_MS`, so the fade ends as the badge is
  dropped.

## The pages are light only

**`color-scheme: only light` is on `:root` (`tokens.css`) and in a `<meta>` of each game page, so no browser darkens the
page.** The game draws its own dark look. Opera's "dark mode for web pages" (Chromium's forced dark) lightens a
near-black colour: the display text's `--ink` stroke turned beige and ate the white fill, and the click count, the
name and the day's time were blobs (a player's bug report, Dec 15 2026). A page that declares `only light` is left
alone by it. Reproduce with Chrome's `--enable-features=WebContentsForceDark --force-dark-mode`.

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

- **A row of tabs** sizes each to its word and shares the room left. The phone's tab bar is the exception: it has no
  words (`DESIGN.md`, Layout), so its tabs are all of one width.
- **The dock's bonus slots keep their width**; only a longer name widens its own slot. Making every slot as wide as the
  widest pushed them over the clicks left.
- **A chip that must stay one line** is never narrower than its words (`min-width: min-content`).
- **A line that may get long wraps only when it does not fit** (`text-wrap: balance`); a label goes above its value when
  both do not fit beside a button.
- **The names of a group never break inside a word** (`shop/nameFit.ts` with the `name-fit` class): the Collection's
  pieces, the plans, the bonus cards, the wallet's title. The group's names take one size, the one at which its longest
  word fits a box; only below `--text-xs` does a word break, at a hyphenation point. CSS knows the box but not the word,
  so the word's length goes in as `--name-chars`, and `--name-glyph` is a letter's width in each face (measured: Luckiest
  Guy 0.57em on average, Nunito 0.65, Baloo 0.55, the ideographs 1). "SONNENFLUE / GEL" and "semain / e" came from cards
  that wrapped anywhere.
- **A row of choices too wide for one line becomes two even rows** (`cosmetics/collection/rowFit.ts`): never three
  and one, never a word cut at the edge, never a sideways scroll. A row that scrolled sideways cut "Мои пр" at the
  sheet's edge.
- **A hero word that cannot wrap** is sized to its box: its box is a container and the font size has a `cqi` bound.
  One word wider than its box spilled to one side and looked off centre.
- **A number column** (the board's) is as wide as its numbers, never as its head, and its head's note in `notes.json`
  tells the translator to keep the word short. Its head and values share one centre line, never the column's end
  ([Season standings](season-standings.md)).
- **Measure every panel in every language** at 360px, 390px and 1280px wide, with the bank not full too: a full bank
  hides the countdown, and that measure once missed an overflow.

## Display text in every face

**The boxes are tuned on Luckiest Guy, and each other display face carries its own metrics as tokens**, set per
language in the `:lang()` blocks of `tokens.css`. Luckiest Guy's capitals ride 0.156em above the centre of their line
box, so the pieces give it more room on top. The faces of the other scripts sit 0.13em to 0.22em lower: in those boxes
their words sat low, numbers below their chips and prices out of their buttons.

- **`--display-sink`** is how far a face's optical centre sits below Luckiest Guy's in the same line box (`0em` for
  Luckiest Guy). A box that holds the words itself takes it off its top padding and adds it to its bottom padding
  (`padding: calc(P - var(--display-sink)) … calc(Q + var(--display-sink))`): that lifts the text by the sink whether
  the box has a fixed height or follows its text, and keeps its size. An element of its own (a span, a heading) is
  lifted with `translate: var(--display-lift)`, which moves nothing around it: `none` in Luckiest Guy, so a Latin page
  gets no new stacking context.
- **`--display-sink-digits`** (and `--display-lift-digits`) is the sink of a face's digits alone. Digits and words
  sit apart in every face, and in Arabic by 0.08em: a price or a count lifted by the words' sink rode high in its
  button. A box whose text is digits and signs only (a price, an amount, a percent, a count, a timer) sets
  `--display-sink: var(--display-sink-digits)` on itself, so its padding rule stays the same, or lifts an element of
  its own with `translate: var(--display-lift-digits)`. Luckiest Guy's own digits ride about 0.1em higher than the
  capitals a button is set for: a digits box takes that back in its Luckiest Guy padding (the wallet's price, its
  burst, its balance pill). The target is the ink centre within 1px of the face of its box in every language.
- **An icon stands on its label's centre line**, never on the middle of the row: a centred row puts it 0.156em under
  Luckiest Guy's capitals. `--icon-rise` is that height (`0em` in the other faces, whose padding lifts the icon with
  the words). Every icon and flag in a `.button` or a `.segment` takes it in `base.css`; another row of display text
  takes it with `translate: 0 calc(-1 * var(--icon-rise))`. An icon with its own `margin-top` was right in one button
  and wrong in the next. Text in Rubik needs none: centred, its flag, its badges and its name are level.
- **`--display-level`** puts a span of display text on its row's centre line instead, beside things that cannot move
  (the status bar's country beside its flag).
- **`--display-leading`** is the line height at which a face's marks stay inside the pieces (`1` for Luckiest Guy). A
  piece whose height follows its text sets `line-height: var(--display-leading)`, so its plate grows for Vietnamese,
  Hindi and Arabic.
- Both are neutral for Luckiest Guy, so a box that uses them does not move in English, French or German.
- **A box that clips display text clips sideways only** (`overflow-x: clip` with `text-overflow: ellipsis`). Marks
  above capitals (Ä, Ő, Ấ) and Arabic marks rise above the line box in every face; `overflow: hidden` cut them off
  ("Länder" read "LANDER").
- **The numbers are measured, not tuned by eye**, in a headless Chrome with `measureText` at 100px: the face's ascent
  and descent, and the ink of its digits, its common capitals or words, and the test strings with marks (Ä Ő İ Ž, Й,
  Ấ Ệ Ỗ, Arabic hamza and tanween, Devanagari vowel signs, 国 語). The optical centre is the mean ink centre of the
  digits and the words: the capitals in Latin and Cyrillic, the words between headline and baseline in Devanagari, the
  words in Arabic, the ideographs in Chinese and Japanese. Measure again when a face changes.

| Face (languages) | Ascent, descent (em) | Optical centre above baseline | Sink | Digits' sink | Leading |
|---|---|---|---|---|---|
| Luckiest Guy (Latin) | 0.70, 0.30 | 0.356 | 0 | 0 | 1 |
| Nunito 900 (ru, bg) | 1.01, 0.35 | 0.352 | 0.13em | 0.14em | 1 |
| Baloo 2 800 (vi) | 1.08, 0.52 | 0.30 | 0.14em | 0.14em | 1.25 |
| Baloo 2 800 (hi) | 1.08, 0.52 | 0.31 | 0.13em | 0.14em | 1.25 |
| Baloo Bhaijaan 2 800 (ar) | 1.08, 0.63 | 0.239 | 0.14em | 0.09em | 1.21 |
| M PLUS Rounded 1c 800 (ja) | 1.07, 0.32 | 0.375 | 0.16em | 0.155em | 1 |
| Noto Sans SC 900 (zh) | 1.16, 0.29 | 0.374 | 0.22em | 0.21em | 1 |

The sink is `(ascent − descent) / 2 − centre`, less Luckiest Guy's −0.156em. The digits' sink is the same sum over
the digits (`measureText` in the page, where the face's Latin file draws them), checked in the page's own digit boxes:
the ink centre against the face of the box (inside its border, above its lip), at 390 and 320px. An ink measure
subtracts a screenshot of the box with its text hidden from one with it, so a stroke and a web font cannot lie.

**A plate lifts its text with padding, never with `translate`**: a translate moves the plate with its text, so the
text stays where it was in it (the shop card's "×2" tag). An element of its own inside a plate (a timer under a
label, a number in a pill) may take the translate. And one lift only: a span that translates by the sink inside a
button whose padding already takes it lifts twice. **`--display-stack`** is how far a
hamza that carries a damma (أُ) rises over the other marks: 0.36em in Arabic, `0em` in every other face. A plate that
shows such a word ("أُنجزت" in the missions chip) grows by it on both sides, so its centre stays; at 16px the mark
otherwise rose 4.5px over the plate's top outline. The other words with it in the catalogue sit in no plate: the plane's
banner, the collection's and the wallet's lines.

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

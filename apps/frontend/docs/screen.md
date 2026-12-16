# The screen: four zones

**Nothing is drawn over the globe but four zones** (Status, Moments, Play, Places); a new feature goes in one of them.
The rule and what goes in each zone are in [`DESIGN.md`](../DESIGN.md#layout); this doc holds the decisions behind
where each zone sits.

## The phone form

**The phone form is for a screen 768 px wide or less, or 600 px high or less** (`COMPACT` in `compact.ts`). Below 600 px
high, the desktop menu and chat cover most of the globe. At 606 px high (a 1077 × 606 frame) the desktop form still
shows the board's leader, the chat and the globe between them, so it keeps that form. Every stylesheet's phone rules
use the same `@media` query as `COMPACT`; `compact.test.ts` fails on one that does not.

**Measure a phone at the height its browser leaves, not at its glass**: about 390 × 664 in Safari on an iPhone and
360 × 612 in Samsung Internet. A dock of four lines, right at 390 × 844, covered half the screen there with the bars
around it. So the dock is two lines, as tall as the All button: the clicks and their bar, then the level, its bar and
the coins. The XP in figures is in You. The bonus tray is two rows, not three.

**Held sideways, the phone form turns its bars into a rail** (`LANDSCAPE`). A phone on its side is 320 to 430 px high:
the status bar, the dock and the tab bar stacked as upright left the globe a strip 60 to 100 px high. Sideways, by CSS
alone (so a turn keeps the open sheet):

- the tabs are a rail down the left edge;
- the status bar is two pills over the globe, with no bar between them;
- the dock is one row shorter, centred right of the rail;
- a sheet is a drawer out of the rail, at most 400 px wide, so the globe stays in view beside it.

**The rail needs the screen wider than 480 px.** An upright phone with its keyboard open can be wider than high (402 ×
375 in Brave on an iPhone): without the floor, the chat turned into a drawer while the player typed.

## What is open

- **What is open is one store**, `useScreen` (`hud/screenStore.ts`): the phone's sheet, the desktop menu's place, the
  popovers, and the player's last fold of the menu and the chat. Each piece reads and changes it itself. A change
  between the phone and the desktop form closes the sheet and the popovers.
- **What stacks on the dock follows its drawn height**, `--dock-drawn-height` (`useEdge`), which the level's line grows,
  so no piece covers another.
- **The dock previews the player's own worn nameplate** on the level and coin line, outside the globe's tag
  system. On a narrow line the level takes priority and the [preview stays in You](player-tags.md#trying-on-a-piece).
  The dock gets the active account from `useOwnNameplate`. Signing out clears that reference even while the old
  name remains fresh in the public cache.
- **One sheet at a time on a phone.** A sheet covers the dock: a sheet is for reading, the dock for playing. A tab
  pressed again closes it.
- **The lines under the status bar are one stack, built from published edges.** Each placed thing writes its bottom on
  `:root`: the bar with its hanging rank chip (`--status-bottom`), the quiz's banner (`--quiz-bottom`), the battle's
  line (`--battle-over-bottom`). Each line below starts under the lowest edge above it, and News shows one line at a
  time, last. Two lines fixed at one `top` covered each other, and the rank chip, which hangs under the bar's edge,
  was cut by any line. A line added under the bar takes its `top` from these edges or publishes its own.
  `PlayScreen.css` sums them in `--under-lines`: the pin aim and the shared connection-lost line
  (`--connection-lost-top`, a variable `packages/ui` reads with its own fallback) sit there, under every news line.
- **An open sheet starts under the moment lines** (the quiz's banner, a news line, the push ask). Drawn over them, it
  hid a quiz that came while a place was open, and the player lost it; drawn under them, the moment hid the sheet's
  head and tabs. So the moments sit in one box in `PlayScreen`, `useMomentsEdge` publishes where the lowest line ends
  (`--moments-bottom`, from the layout, so a line sliding in does not shake the sheet), and the sheet's top follows it
  with a short transition. Its bottom stays at the tab bar, so the play bar stays covered. The tab bar stands over the
  sheet, since the open tab's plate rises into the sheet's edge. Pointer cards, awards and modals (the Shop is one)
  stay over everything.
- **The phone's tabs share the space between the bars**, including the bottom safe area in the tab bar. Each place
  mounts its own sheet, so the screen store distinguishes opening the first tab from switching places. Only the first
  slides in. Season, Battle and Clicks still fit their contents when held upright.
- **A tab opens a place; no tab is an action.** The camera is a tile in Share, not a tab.
- **Share is a row at the top of Settings, not a tab.** With Clash the phone's bar had seven tabs and was cramped. A
  place opened from another (`under` in the menu's list) keeps its parent's tab lit, and the video's red dot moves with
  it: on the Settings tab and on the row. A tab's badge sits inside its own tab (`inset-inline-end: 0`), never over the
  next one.
- **Settings' foot (Feedback and About) is sticky**: the switches are longer than a phone's sheet, and a foot that
  scrolled with them was under the fold.
- **Escape closes the innermost** (`useEscape` keeps a stack). A modal dialog takes Escape first.
- **Every `Modal` is drawn in a portal on the body**, so a dialog opened from inside a panel covers the page, not the
  panel.

## The desktop menu

- **The menu is a rail and a panel that folds.** Folded or open is kept in `localStorage` from one visit to the next,
  and the chat's fold the same way.
- **In a frame under 1600 px wide, the board and the chat start folded**, until the player opens or folds one; then
  that choice wins at every later visit (`SMALL_FRAME`, followed live). Open side by side they take 900 to 960 px; under
  1600 px they leave the globe less than 40% of the width. On a 1077 × 606 frame a reviewer saw a 230 px strip of globe
  and the board's tooltip as the first text.
- **The rail's line splits what a press opens**: above it, places opened beside the rail; under it (Shop, You), modals.
  A new button goes on the side of what it opens.
- **What is centred at the top centres on the globe, clear of the menu.** The menu publishes its right edge
  (`--menu-right`), and `index.css` turns it into `--top-centre` and `--top-room` for the chips, the quiz and the news
  lines. "Under attack" once spanned the screen and covered the open board. Centred in the whole room right of the
  menu, the chips sat right of the globe on a wide screen.
- **The menu is `clamp(340px, 40vw, 540px)` wide**, so the board shows country names beside `earth-2`'s six-digit
  counts, and from 834 px wide the chip keeps its room right of the menu.
- **Every place keeps the same frame**, up to 752 px tall with room left for the dock. A new place starts at the top
  of its own scrolling body. The cap keeps short places from covering the globe all the way down a tall screen.
- **The menu's shell lets the pointer through; only the rail and what stands beside it take it.** The shell is the box
  around both: with the menu folded, the empty corner between the rail and the flag's pill took every press, so the
  globe could not be dragged there and a clash pin's card counted the corner as a bar and opened under its pin.
- **You opens a modal on the desktop.** The signed-in player's card keeps its height across title tracks with different
  numbers of ranks. A guest's sign-in fits its contents. The phone keeps its You sheet with tabs and folds.

# Design system

**Navy surfaces, white text, gold for status and white for primary actions.** Unread chat counts use white on red.
Use hierarchy, spacing and type to separate the other controls. Keep the globe, flags, illustrated rewards and
gameplay feedback recognizable. A player should be able to read a list of titles and see the progression at a glance.

## Where it lives

- [Shared tokens](../../packages/ui/src/tokens.css) and [shared pieces](../../packages/ui/src/base.css) supply defaults
  for both games. [ClickPlanet's tokens](src/tokens.css) import those defaults and set the palette and depth here.
  [The game's stylesheet](src/index.css) adapts the shared controls. Keep ClickPlanet-specific changes in the app so
  Country Clicker keeps its own appearance.
- **A component's own CSS says only what makes that component itself, in tokens.** It never restates a shared piece's
  size, radius, depth or font (see [`docs/styling.md`](docs/styling.md)).
- **A shade the tokens lack is a mix, not a new literal**: `color-mix(in srgb, var(--gold) 30%, transparent)`.
- **`src/designTokens.test.ts` fails on a color or a font family written anywhere but `tokens.css`.**

## Color

Choose tokens by purpose even when their values match. For example, a quiz selection uses `--gold`, the correct answer
uses `--gain` and an incorrect answer uses `--loss`. This keeps the result distinct from a choice awaiting a response.
Use the fill's `-light` and `-shade` tokens for its edges where available.

| Tokens | Job |
|---|---|
| `--ground`, `--ground-glow` | The sky behind the globe and the plain pages |
| `--panel` (`-light`, `-shade`) | Every panel |
| `--panel-raised` | A box inside a panel |
| `--panel-sunk` | A well: a track, a meter, a field, a segment row |
| `--panel-off` (`-light`, `-shade`) | A disabled button. The battle mood redefines it, or a disabled button stays navy on charcoal |
| `--ink`, `--line`, `--shadow` | Dark text and control outlines, quiet separators, translucent drops |
| `--text`, `--text-soft`, `--text-muted`, `--text-faint` | Text, from the main line down to what is locked or off |
| `--gold` | Selected tabs and controls, progress, first place, rewards and the shop entry |
| `--action` | White for primary actions such as Go |
| `--alert` | Gold for featured rewards and offers |
| `--chat-unread` | Vivid red for unread chat counts only. The mission count is pearl and the country rank is gold on navy |
| `--clicks` | Bright yellow for the click balance, continuous bar and refills. Coins retain their warmer gold |
| `--clicks-warning` | Red for low and empty balances, the empty track outline and refused clicks. Negative balances retain the trap color |
| `--xp` | Lime for levels, XP progress, rates, gains and mission payouts |
| `--gold` for coins | Coin balance, rewards and purchase buttons. The shared red `--coins` stays in illustrations |
| `--shekels` | Turquoise for Shekel amounts and purchase buttons, matching the token |
| `--euros` (blue) | A button that pays real money |
| `--secondary` (navy) | Every other button |
| `--gain`, `--loss` | Green for gains and orange-red for losses. Quiz verdicts and answers use vivid green and red. The leaderboard uses more saturated shades for signed numbers |
| `--danger` | Errors, other refused actions and a quiz's last seconds |
| `--threat` (red; `-light`, `-shade`) | A clash being fought: its pin on the map. Nowhere else |
| `--gain-ink`, `--loss-ink`, `--gold-ink`, `--alert-ink`, `--xp-ink` | Dark text on the corresponding fill |
| `--online` | A player playing now |
| `--mission` | A mission's place: its ring in a card, its ring and outline on the globe |
| `--streak`, `--freeze` (`-light`, `-shade`) | The streak flame, a streak freeze |
| `--war`, `--tape` | A battle, the Final Battle to come, a battle's teaser. Nowhere else |
| `--refill`, `--spread`, `--bomb`, `--enclose`, `--shield`, `--virus`, `--mine`, `--rally`, `--trap` (and `-light`) | A bonus kind: its box, its slot, its reward line. `--rally` is also its halo and marks on the globe |
| `--bronze`, `--silver`, `--title-gold`, `--platinum`, `--title-max` | Title lettering by rank, with warm ivory for the maximum |
| `--title-aura` | Static white glow behind the platinum shield |

- **Give the primary action priority.** Use a white primary button and navy secondary choices. Use one focal element per
  screen, such as a framed reward, a burst or a large title. Use `segments` for the first row of tabs and
  `segments segments-quiet` for nested rows.
- **Dark ink on bright fills.** Gold, turquoise and white controls keep dark lettering on hover. Leave strokes and shadows off
  those labels. Disabled controls retain the subdued `--panel-off` treatment.
- **A name's color is only a hue.** The saturation and the lightness are tokens (`--author-*`), so no pick can be
  unreadable on a panel. A guest, or a player with no pick, is grey.
- **Keep brand and artwork colors local.** Google and Discord keep their brand palettes. The `.cosmetic-enamel` and
  `.capture-effect` rules preserve the colors of the player's items when a control changes color.
- **The globe is not part of the system.** The earth, the flags, the tile effects and the bonus box in the sky keep
  their own colors. The system starts at the first DOM element over the canvas. **The plane match's field is outside it
  too** (`app/minigames/plane/*.ts`); its buttons and bars over the canvas are DOM, and take the tokens.
- **The Shekel coin keeps its own face** (`ShekelArt`): it is never redrawn in the tokens.

## Type

| Token | Face | For |
|---|---|---|
| `--font-display` | Luckiest Guy | The game's own words: titles, buttons, country names, counts, title names, the big moments |
| `--font-text` | Rubik: 800 for labels and names (`--weight-text`), 700 for sentences (`--weight-body`) | Everything a player writes (usernames, messages), and every small or long text: labels, captions, help, fields |

- **Keep display text legible.** On dark surfaces, headings and `.display`, `.display-m` and `.display-l` use
  `--stroke-s/m/l` with `paint-order: stroke fill` and a subtle `--display-drop-s/m/l`. Japanese, Chinese and Hindi
  use thinner strokes to keep small shapes open.
- **Two weights, no thinner.** A label, a name or a count is `--weight-text`; a sentence of help or body text is
  `--weight-body`. Rubik at 400 to 600 looked washed out on the navy beside the stroked display face.
- **Sizes are tokens**: `--text-*` for Rubik, `--display-*` for Luckiest Guy (`s` 16 … `xxl` 48, `hero` 104). Nothing
  under 12px. **A text field is 16px or more**: Safari zooms the page in on a smaller one and never zooms back out.
- **A player's words are never set in the display face.** Luckiest Guy has Latin capitals only: a Bulgarian username
  would come out in two fonts. Rubik covers Latin, Cyrillic, Hebrew and Arabic.
- **A language Luckiest Guy cannot draw sets `--font-display` to a heavy face of its own** (see
  [`docs/i18n.md`](docs/i18n.md#the-display-face)).
- **Luckiest Guy rides high in its box.** A button or a pill in the display face gets more padding on top than below;
  anything centred beside it is aligned on its capitals (`titleFont.ts`, `CountryFlag`).
  The other scripts' faces sit lower: a box tuned on Luckiest Guy lifts their words by `--display-sink` and gives their
  marks `--display-leading` (see [Display text in every face](docs/styling.md#display-text-in-every-face)).
- **Sentence case, no letter-spaced capitals.**
- **Upright.** No italic and no skew, but for two things: a Shekel amount, and a discount badge in the Shekel store.
- **One group, one font.** Items of one row (tabs, segments, choices) share a face and a size. The selected one changes
  its plate, never its font.

## Shape and depth

Use a 1px outline and reserve visible relief for controls and floating panels. Repeated heavy shadows make list rows
look like a stack of buttons.

- **Floating panels** use `--depth-panel` for a lit upper edge, shaded base and 2px drop.
- **Lists and nested cards** use `.panel-box` for a quiet 1px border with no outer shadow. An interactive card can
  take a light top edge and a 2px drop. Mark a picked card with a gold border and its name in gold. `--depth-box`
  supplies a fine inset line where a component needs it. Fields and meters use `--depth-well`.
- **Controls** use a 2px highlight and a 3–4px inset lower edge in the shade of their fill. Buttons travel
  by their drop (`--rise-s/m`, 2–3px) on press. The small gloss sits beneath the label.
  A disabled button loses its stroke and gloss.
- **Glows** mark active states or separate artwork from a surface. The platinum aura is a static radial gradient
  behind the medal, including at chat size. Keep filters off the scrolling log. Animate only opacity and transform
  for persistent effects (see [Styling](docs/styling.md#endless-animations)).
- **A small tilt makes a tag** (the rank tag, a toast's author): 3 to 6 degrees, never on body text and never on a
  place's title (see Layout, "A place's title is upright").
- **A finger takes 44px** (`--tap`): `icon-button` and `button-mini` are drawn smaller on a phone, and an empty
  pseudo-element gives each a 44px box centred on it. A row of them keeps gaps wide enough that two boxes never overlap.
- **Keep keyboard focus visible.** Use the gold `--focus-ring` and `--focus-offset` on controls. The 1px surface
  border and the keyboard focus ring serve separate purposes.
- **Radii**: `--radius-xs` 6, `-s` 10, `-m` 16, `-l` 22, `-pill`. **Spacing** is in 4px steps (`--space-*`).
- **Bonus artwork** lives in `packages/ui/src/bonus/`, with streak ice in `src/app/streak/freeze.svg`. Render each SVG
  as an image so its gradient IDs stay local when the same reward appears in several places at once.
- **Logical sides** (`inset-inline-start`, `margin-inline-end`…): Arabic reads right to left, and a mirrored screen
  must still make sense.

## The shared pieces

One piece, one name. Use these before writing a new one; a component adds only what is its own.

| Class | When |
|---|---|
| `panel` | A floating surface over the globe: a sheet, the status bar, the play bar, a modal, a card |
| `panel-box` | A row, card or slot inside a panel |
| `panel-box-picked` + `panel-box-name` | A gold border and name on the selected card, with `aria-pressed` or `aria-checked` on the control |
| `well` | A sunk track inside a panel: a meter, a list's frame |
| `bar` + `bar-fill` (`--bar-value` 0–1), `bar-xp`, `bar-action` | A progress bar in a well. Gold by default, white during an action and lime for XP |
| `button` | The base class paired with a button role |
| `button-action` | The primary action, in white |
| `button-gold` | Take a reward or wear a title |
| `button-secondary` | Every other button (navy) |
| `button-coins` | Buy with coins. Dark lettering on gold shows the price |
| `button-euros` | Buy with real money; the price is on the button |
| `button-shekels` | Buy with Shekels. Dark lettering on turquoise shows the price |
| `button-discord` | A door to Discord: Discord's blurple, so the brand reads before the words |
| `button-mini` | With a colour above: a small button inside a row or card |
| `icon-button`, `icon-button-gold` | A button that is only an icon: close, back, a chevron; gold for the shop's door. Where Close and a title sit: Layout |
| `ink-drop` | An icon's hard drop without a filter: the icon twice, an ink copy under it (`--ink-rise`) |
| `check` | A gold tick on a dark field with a gold focus ring. Apply to the input itself. The tick keeps its direction in Arabic |
| `chip` | A small tag of text or a count. `chip-display` sets it in Luckiest Guy |
| `chip-gain`, `chip-loss`, `chip-xp`, `chip-gold`, `chip-coins`, `chip-unread` | Tiles won, lost, XP, reward, coins and missed chat messages, respectively |
| `pill` + `pill-number`, `pill-coins`, `pill-shekels` | A balance: an icon and a big number on a dark pill; the number is `pill-number` |
| `segments` + `segment` | A row of exclusive choices (tabs inside a sheet, filters). The selected one (`aria-selected`, `aria-pressed`, `aria-checked` or `segment--on`) is a gold plate |
| `segments segments-quiet` | A row nested inside a place that already has its tabs. The selected tab has gold text on a raised navy plate |
| `field` | A text field (a well, white text, a gold ring when focused) |
| `display`, `display-m`, `display-l` | Display text with its stroke and drop, outside a heading |
| `halftone` | A card that holds artwork: a halftone of dots fading across it. `--halftone-ink` picks the dots' colour |
| `prism` + `prism-in` | A thin gold gradient frame around a featured card |
| `burst` | A spiky star behind a bonus number or a discount. `--burst-fill`, `--burst-size`, `--burst-turn` |
| `coin`, `coin-1`…`coin-3`, `coin-you` | A rank coin: the podium, and the reader's own place. `--coin` is its size and `--coin-text` its digit's, never a padding of its own: the piece centres the digit |
| `menu-label`, `leaderboard-rank` | The small label over a group in a menu; a rank number in a list |
| `Moment` (`src/app/moment/`) | Every full-screen moment: an opaque ground (moods default, `battle`, `quiet`), the title at the top in one size (a step down when it does not fit), the hero and its lines in the middle, one row of 68px buttons at the bottom ([Moments](docs/moments.md)) |
| `MomentMedal` | A moment's hero that lands: its rays, a ring going out, sparks, then a float |

- **A moment's second choice is `button-secondary`, as wide as the main button, at the same height and in the same
  size of type.** Long labels or more than two choices stack, the main one on top.

Components in `packages/ui/src` (Modal, Tabs, Choices, Switch, ClickMeter, Bubble, SelectWithSearch, StatTiles,
HoldButton, ConnectionLost, the chat parts) are built from these pieces.

## Drawn symbols and medals

Use illustrated objects for the dock, bonuses, coins and medals. Their silhouettes should be recognizable at small
sizes. Keep the highlights, gradients and dark edges within each illustration independent of the UI's 1px outlines.

- **Keep the artwork grouped by purpose.** Load [game art](src/app/art) with `<Art name="…"/>`. Bonuses live in
  `packages/ui` and medals in [the title art folder](src/app/titles/art). Centre each drawing in its square so the
  row can align the boxes without adjusting each picture.
- **Line icons stay for what acts on the page**: close, back, search, copy, reply, play. They are never a logo.
- **A medal's metal and shape show progression.** Bronze uses a round coin, silver a hexagon, gold an octagon and
  platinum a white winged shield. Keep the picture and rim in the same metal. Only the highest title in each track
  gets its own full-color emblem. Short tracks can skip metals.
- **Test at 20px.** Worn medals show the title's symbol at every size. Two titles of the same rank must remain
  distinguishable in chat. Locked medals retain their metal and show a padlock. Season awards keep their wreath and numbered
  banner. See [Titles](docs/titles.md) for asset selection and fallbacks.

## Layout

**The globe is the game, and four zones are all that is drawn over it.** A new feature goes in one of them; there is no
fifth panel and no new fold. **No piece covers another**, but a popover while it is open. Where each zone sits on a
phone and a desktop, and why: [The screen](docs/screen.md).

| Zone | What goes there | Where |
|---|---|---|
| **Status** | Who you play for, its rank, the shop's door, the season's clock: read at a glance | Phone: a floating bar at the top. Desktop: the menu's head, the season at the top centre |
| **Moments** | Something that just happened: the quiz, a bomb, a caught box. One at a time, then gone | Under the status zone |
| **Play** | What every click needs: the clicks left, the slowdown, the bonuses held; under them the level, its XP and the coins | One bar, at the bottom |
| **Places** | Everything read or set: the board, the chat, the account, sharing, the settings. One open at a time | Phone: a tab bar at the bottom (a symbol alone on a navy plate, every plate one size; the open tab's plate gold and raised), each a sheet. Desktop: the menu's tabs on the left, the chat on the right |

- **The phone's tabs have no words.** The owner's decision: symbols are enough. Each place needs a symbol that reads
  alone, and its name stays for a screen reader and a mouse; in 19 languages a word made tabs of uneven widths and was cut.
  The dock is 76px tall (`--tab-bar-height`), its plates square: the owner found a 58px dock "too small" to hit and to
  read. A sheet and the play bar stand on that height, so a change of it is a change of the token, never of one screen.
- **A title sits inside its frame, on the Close button's row.** Nothing rides over a frame's edge, whatever the room
  below: the owner rejected a sheet title over the top edge. A long title steps down a size, then wraps, and is never
  cut; it never takes a negative margin to stand out.
- **A place's title is upright.** A place is anything with a Close on its title row: a sheet, the shop, the wallet,
  the paywall, a modal, the loss recap. Tilted, a long title climbed out of its frame and read as a sticker, not a
  heading. A tag, a sticker, a burst and a full-screen moment's poster title may tilt, 3 to 6 degrees.
- **Close sits in its frame's top end corner at one inset**: the same gap to the inner top edge as to the inner end side
  (1px at most apart), the owner's "equal distance from both sides". The inset is the frame's padding, so Close aligns
  to the top of its row (`align-self: flex-start`), never centred on a title taller than itself. A Back button takes
  the top start corner at the same inset.
- **Ask in this order.** A moment? Moments. Needed on every click? Play, and that is rare. Anything else is a place, or
  a line inside one.
- **A place holds one kind of thing, and there is no place for the rest.** A "More" drawer was tried: it filled with
  whatever had no home.
- **Keep the frame still when switching tabs.** Size a tabbed menu to the available space so its tabs and close
  button stay under the player's finger. Scroll long content inside the frame. A standalone prompt can fit its
  contents. Show the bottom fade only when there is more to read.
- **Reserve space for the whole set.** Switching the piece on display must leave the choice buttons, item description
  and purchase action in place. Check the smallest and largest pieces at the same screen size.
- **The cards beside the pointer are the one thing outside the zones**: the card on who holds a tile, and in orbit the
  card on a territory. Each is about what is under the pointer, and goes when the pointer leaves.
- **A line holds two things at most.** A third goes where it fits, a place.
- **The leader's frame holds the anthem**: the music is the leader's, so the player is on the board, not on the globe.
- **No labels that explain rules, no slang, no stickers, no emojis in the game's own words.** The look is loud; the
  words stay plain.
- **An icon is drawn or is the game's art, never an emoji.** Drawn icons live in `packages/ui/src/icons.tsx` (one
  stroke style, `currentColor`, so an icon takes its line's colour); art is the bonus art, the logo, the Shekel. An
  emoji renders differently on every phone and breaks the toy look. Emojis players type, react or wear stay theirs.

## Moods

**A mood is the same look with a few tokens redefined**, under one attribute: `[data-mood="battle"]` in `tokens.css`.
A component never asks which mood is on; it reads its tokens. `useMood` writes the attribute on the root from what the
schedule plays (see [Battles](docs/battle.md)). One element may wear it alone: a battle's teaser, the home page's Final
Battle panel.

- **Battle**: the panels go charcoal, the navy buttons steel, and `--war` comes out. The depth tokens are declared again
  inside the mood, since a `var()` is resolved where it is declared. Gold and the accents keep their jobs. The sky
  stays. The globe's halo turns to ember, outside the system as the rest of the globe is.

## Motion

Short and springy: a press lands in about 120ms, a panel opens in about 200ms. Under `prefers-reduced-motion: reduce`,
movement goes and color stays: every component follows that rule, and a new one does too. An endless animation moves
only `opacity` or `transform` (see [`docs/styling.md`](docs/styling.md#endless-animations)).

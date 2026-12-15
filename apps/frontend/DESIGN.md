# Design system

ClickPlanet looks like **a box of candy-coloured toys on a navy night**: fat navy panels with a light top edge and a
dark lip under them, buttons like boiled sweets (a gloss spot, a coloured lip, a hard ink drop), Luckiest Guy with a
thick ink stroke for the game's own words, and a few loud accents that each have one job. Everything stands on a hard
ink shadow, so the screen reads as solid things stacked over the globe. The look was picked from mockups by the owner
over flatter ones because the players are teens who play io conquest games, and those games look like this; it keeps
ClickPlanet's own navy, Luckiest Guy and medals so it stays ours.

## Where it lives

- **`packages/ui/src/tokens.css` holds every color, font, size, radius, outline, depth and stroke, and nothing else.**
  A value that is not there is not part of the game's look.
- **`packages/ui/src/base.css` builds the shared pieces from them** (listed below).
- **A component's own CSS says only what makes that component itself, in tokens.** It never restates a shared piece's
  size, radius, depth or font (see [`docs/styling.md`](docs/styling.md)).
- **A shade the tokens lack is a mix, not a new literal**: `color-mix(in srgb, var(--gold) 30%, transparent)`.
- **`src/designTokens.test.ts` fails on a color or a font family written anywhere but `tokens.css`.**

## Color

Each color has one job. Using one for another job is the noise this system exists to stop. Each fill has a `-light`
(its top edge and gloss) and a `-shade` (its lip): never darken or lighten a fill by hand.

| Tokens | Job |
|---|---|
| `--ground`, `--ground-glow` | The sky behind the globe and the plain pages |
| `--panel` (`-light`, `-shade`) | Every panel |
| `--panel-raised` | A box inside a panel |
| `--panel-sunk` | A well: a track, a meter, a field, a segment row |
| `--panel-off` (`-light`, `-shade`) | A disabled button. The battle mood redefines it, or a disabled button stays navy on charcoal |
| `--ink` | Every outline, every drop shadow, every text stroke. Never black, never a colour's own shade |
| `--text`, `--text-soft`, `--text-muted`, `--text-faint` | Text, from the main line down to what is locked or off |
| `--action` (lime) | The one thing to press on a screen, and tiles won (`--gain` is the same lime) |
| `--gold` (yellow) | Reward and progress: a sheet's title, title names, a progress fill, first place, the selected tab or segment, the shop's door |
| `--alert` (pink) | An attention mark: unread, New, the rank tag, a discount burst, the player's own row. Also "running low": clicks almost gone, a quiz's last seconds |
| `--xp` (cyan) | The level: its chip, its bar, an XP gain; and the Shekels, with a price in Shekels |
| `--coins` (red) | A price in coins: the button that pays coins. Nowhere else |
| `--euros` (blue) | A price in euros: the button that pays real money. Nowhere else |
| `--secondary` (navy) | Every other button |
| `--loss` (orange) | A loss, and only a loss: tiles lost, a wrong answer, a defeat. A player reads orange as "I lost something", so a warning, an error or a clock does not borrow it |
| `--danger` | An error line, a refused action |
| `--threat` (red; `-light`, `-shade`) | A clash being fought: its pin on the map. Nowhere else |
| `--gain-ink`, `--loss-ink`, `--gold-ink`, `--xp-ink` | Text on that fill |
| `--online` | A player playing now |
| `--mission` | A mission's place: its ring in a card, its ring and outline on the globe |
| `--streak`, `--freeze` (`-light`, `-shade`) | The streak flame, a streak freeze |
| `--war`, `--tape` | A battle, the Final Battle to come, a battle's teaser. Nowhere else |
| `--refill`, `--spread`, `--bomb`, `--enclose`, `--shield`, `--virus`, `--mine`, `--rally`, `--trap` (and `-light`) | A bonus kind: its box, its slot, its reward line. `--rally` is also its halo and marks on the globe |
| `--bronze` … `--pumpkin`, `--conquest` … `--halloween` | A title's metal and its track's colour, beside its medal: a frame, sparks. The medals are pictures with colours of their own |

- **`--war` and `--trap` are orange hues, not orange's job**: a battle's mood and a bonus kind. They do not break the
  rule that orange on its own means a loss.
- **A moment's main button is lime**: it is the one thing to press, and it sends the player back to the game (OK,
  Close, Play, an offer), whatever the moment paid. **Gold only when the press itself takes or wears something**
  ("Wear it", a "Claim"). Its second choice is navy.
- **One loudest thing per screen.** Lime is the one button to press; a second lime button on the same screen is a bug.
  A screen has one hero (one `prism` card, one burst, one big title), not three. **The first row of tabs of a place is
  `segments`; every row nested under it is `segments segments-quiet`**, so one yellow plate leads the place.
- **A name's color is only a hue.** The saturation and the lightness are tokens (`--author-*`), so no pick can be
  unreadable on a panel. A guest, or a player with no pick, is grey.
- **Other companies' colors follow their own rules**: the Google and Discord buttons keep their brand colors. Discord's
  blurple has its own edge and lip (`--discord-light`, `--discord-shade`), so a door to Discord is a candy button too.
- **The globe is not part of the system.** The earth, the flags, the tile effects and the bonus box in the sky keep
  their own colors. The system starts at the first DOM element over the canvas. **The plane match's field is outside it
  too** (`app/minigames/plane/*.ts`); its buttons and bars over the canvas are DOM, and take the tokens.
- **The Shekel coin keeps its own face** (`ShekelArt`): it is never redrawn in the tokens.

## Type

| Token | Face | For |
|---|---|---|
| `--font-display` | Luckiest Guy | The game's own words: titles, buttons, country names, counts, title names, the big moments |
| `--font-text` | Rubik: 800 for labels and names (`--weight-text`), 700 for sentences (`--weight-body`) | Everything a player writes (usernames, messages), and every small or long text: labels, captions, help, fields |

- **Display text wears an ink stroke and an ink drop**: `--stroke-s/m/l` with `paint-order: stroke fill`, and
  `--display-drop-s/m/l` under it. `h1`–`h6` and `.display`, `.display-m`, `.display-l` already do; a heading of a
  component picks the size, not the stroke. Japanese, Chinese and Hindi get thinner strokes from the tokens, since
  their faces are drawn thinner.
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

Every solid thing is built the same way, from the tokens:

1. **A fill** with an ink outline (`--outline` 3px, `--outline-thin` on small things). No white outlines.
2. **A light top edge**: `inset 0 var(--edge) 0 <fill>-light`.
3. **A lip**: `inset 0 calc(-1 * var(--lip)) 0 <fill>-shade`, the colour's dark underside.
4. **A hard ink drop** straight down (`--drop-xs/s/m/l`). No blur. How far a thing stands over its drop is `--rise-xs/s/m`;
   a pressed button moves down by its rise.

`--depth-panel`, `--depth-box` and `--depth-well` are that recipe ready for the three surfaces. A button adds a gloss
spot (`--gloss`, placed by the `--gloss-*` tokens; smaller on `button-mini`) at its top start corner, **painted under
   the label**: kept clear of the words by its place alone, it still touched the first letter's stroke on a phone. **A pressed button moves down by its drop and loses half its lip.** A
disabled one is `--panel-off`, faint text, no stroke, no gloss.

- **A glow only says that something is happening** (a bonus switched on, a message arriving), and the shop uses a
  static halo to separate glossy artwork from its card. No `filter`, `backdrop-filter` or SVG filter on live UI.
- **A small tilt makes a tag** (the rank tag, a toast's author): 3 to 6 degrees, never on body text and never on a
  place's title (see Layout, "A place's title is upright").
- **A finger takes 44px** (`--tap`): `icon-button` and `button-mini` are drawn smaller on a phone, and an empty
  pseudo-element gives each a 44px box centred on it. A row of them keeps gaps wide enough that two boxes never overlap.
- **One keyboard ring** (`--focus-ring`, `--focus-offset`): yellow, off the piece's edge, on every button, link, tab,
  switch and field; never the browser's blue. A piece that draws its own ring draws the same yellow.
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
| `panel-box` | A box inside a panel: a row, a card in a list, a slot |
| `panel-box-picked` + `panel-box-name` | The picked card of a set of cards (a plan, a piece): a yellow plate inside the outline; the card's `panel-box-name` turns yellow. With `aria-pressed` or `aria-checked` on the card |
| `well` | A sunk track inside a panel: a meter, a list's frame |
| `bar` + `bar-fill` (`--bar-value` 0–1), `bar-xp`, `bar-action` | A progress bar in a well; gold by default, cyan for XP, lime for clicks |
| `button` | The base of every text button; never alone |
| `button-action` | The one thing to press on the screen (lime) |
| `button-gold` | Take a reward, wear a title, close a moment that paid out |
| `button-secondary` | Every other button (navy) |
| `button-coins` | Buy with coins; the price is on the button |
| `button-euros` | Buy with real money; the price is on the button |
| `button-shekels` | Buy with Shekels; the price is on the button. Cyan, with white stroked words like every candy button: one text style for every fill |
| `button-discord` | A door to Discord: Discord's blurple, so the brand reads before the words |
| `button-mini` | With a colour above: a small button inside a row or card |
| `icon-button`, `icon-button-gold` | A button that is only an icon: close, back, a chevron; gold for the shop's door. Where Close and a title sit: Layout |
| `ink-drop` | An icon's hard drop without a filter: the icon twice, an ink copy under it (`--ink-rise`) |
| `check` | A checkbox: a fat well with a lime tick, a yellow ring when focused by keyboard. On the `input` itself. The tick is not mirrored in Arabic |
| `chip` | A small tag of text or a count. `chip-display` sets it in Luckiest Guy |
| `chip-gain`, `chip-loss`, `chip-xp`, `chip-gold`, `chip-coins`, `chip-alert` | The chip's colour, by job: tiles won, lost, XP, reward, coins, attention |
| `pill` + `pill-number`, `pill-coins`, `pill-shekels` | A balance: an icon and a big number on a dark pill; the number is `pill-number` |
| `segments` + `segment` | A row of exclusive choices (tabs inside a sheet, filters). The selected one (`aria-selected`, `aria-pressed`, `aria-checked` or `segment--on`) is a yellow plate |
| `segments segments-quiet` | A row nested inside a place that already has its tabs. Smaller; the selected one is a raised navy plate with yellow words |
| `field` | A text field (a well, white text, a yellow ring when focused) |
| `display`, `display-m`, `display-l` | Display text with its stroke and drop, outside a heading |
| `halftone` | A card that holds artwork: a halftone of dots fading across it. `--halftone-ink` picks the dots' colour |
| `prism` + `prism-in` | The one hero card of a screen: a striped frame round it |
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

**One hand draws every symbol: the bonus icons, the coin, the dock, the battle's swords, the streak's flame, the title
medals, the logo.** The owner rejected the flat medals with a thin line glyph and the line icons in the dock as "AI
generated". A new symbol is drawn like these, never taken from an icon set.

- **A whole object, not a glyph**: an axe, a helmet, a bomb with a face. Chunky, a little tilted, and it may break out of
  its plate. No object is used for two titles.
- **The same paint everywhere**: a thick ink outline (`#150932`, 4 to 6 units of 100), a 4 to 5 stop gradient lit from the
  top left, one white highlight, one darker side. Copy the gradients of an existing file.
- **It must read at 20px**: look at it there before you ship it. A detail that is lost at 20px is not worth drawing.
- **The places to put one**: [`src/app/art`](src/app/art) through `<Art name="…"/>`, the bonuses in `packages/ui`, the
  medals in [`src/app/titles/art`](src/app/titles/art). Each `src/app/art` drawing is centred in a square box, so a row
  centres the box and never nudges the picture.
- **Line icons stay for what acts on the page**: close, back, search, copy, reply, play. They are never a logo.
- **A medal's frame tells its rank**: bronze is a coin, silver a hexagon, gold an octagon, platinum a shield, and the last
  rank a rainbow star. **Its centre tells its track**, in one colour a track.
- **A season's title is the one medal with a wreath and a banner.** Nothing else gets them, so it stands out at chat size.
- **A locked medal** is the same medal in grey-blue with a gold padlock: a player sees what they chase.

## Layout

**The globe is the game, and four zones are all that is drawn over it.** A new feature goes in one of them; there is no
fifth panel and no new fold. **No piece covers another**, but a popover while it is open. Where each zone sits on a
phone and a desktop, and why: [The screen](docs/screen.md).

| Zone | What goes there | Where |
|---|---|---|
| **Status** | Who you play for, its rank, the shop's door, the season's clock: read at a glance | Phone: a floating bar at the top. Desktop: the menu's head, the season at the top centre |
| **Moments** | Something that just happened: the quiz, a bomb, a caught box. One at a time, then gone | Under the status zone |
| **Play** | What every click needs: the clicks left, the slowdown, the bonuses held; under them the level, its XP and the coins | One bar, at the bottom |
| **Places** | Everything read or set: the board, the chat, the account, sharing, the settings. One open at a time | Phone: a tab bar at the bottom (a symbol alone on a navy plate, every plate one size; the open tab's plate yellow and raised), each a sheet. Desktop: the menu's tabs on the left, the chat on the right |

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

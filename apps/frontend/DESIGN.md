# Design system

ClickPlanet looks like **a box of toy soldiers laid out on a night sky**: flat colors, a thick ink outline around
everything, hard drop shadows, and Luckiest Guy for the game's own words. The globe uses light and shade.
Bonus icons and streak ice use glossy highlights so their shapes stand out at phone size. This look was chosen over other directions (pixel art, mission control, a war
poster…) because the game's best part, the title medals, already had it, and conquest, flags and army titles fit a toy
box.

## Where it lives

- **`packages/ui/src/tokens.css` holds every color, font, size, radius, outline and shadow, and nothing else.** A value
  that is not there is not part of the game's look.
- **`packages/ui/src/base.css` builds the shared pieces from them**: the panel, the box inside a panel, the buttons,
  the chips, the field, the coins.
- **A component's own CSS says only what makes that component itself, in tokens.** It never restates a shared piece's
  size, radius or font (see [`docs/styling.md`](docs/styling.md)).
- **A shade the tokens lack is a mix, not a new literal**: `color-mix(in srgb, var(--gold) 30%, transparent)`.
- **`src/designTokens.test.ts` fails on a color or a font family written anywhere but `tokens.css`.**

## Type

| Token | Face | For |
|---|---|---|
| `--font-display` | Luckiest Guy | The game's own words: the logo, panel headers, buttons, country names, counts on the board, title names, the big moments |
| `--font-text` | Rubik | Everything a player writes (usernames, messages), and every small or long text: labels, captions, rank lines, help, fields |

- **A player's words are never set in the display face.** Luckiest Guy has Latin capitals only: a Bulgarian username
  would come out in two fonts. Rubik covers Latin, Cyrillic, Hebrew and Arabic.
- **A language Luckiest Guy cannot draw sets `--font-display` to a heavy face of its own** (see
  [`docs/i18n.md`](docs/i18n.md#the-display-face)).
- **Sentence case, and no letter-spaced capitals.** Tracked uppercase labels are what made the old menus read as a
  generic dashboard.
- **Sizes are tokens** (`--text-*` for Rubik, `--display-*` for Luckiest Guy). Nothing under 12px.
- **A text field is 16px or more**: Safari zooms the page in on a smaller one and never zooms back out.
- **Luckiest Guy rides high in its box.** Anything centred beside it is aligned on its capitals (`titleFont.ts`,
  `CountryFlag`), and a button in the display face gets more padding on top than below. A flag beside it goes on the
  text's baseline, not centred on the box.

## Color

Each color has one job. Using one for another job is the eclecticism this system exists to stop.

| Tokens | Job |
|---|---|
| `--ground`, `--ground-glow` | The sky behind the globe and the plain pages |
| `--panel` | Every panel |
| `--panel-raised` | A box inside a panel |
| `--panel-sunk` | A well: a progress track, a meter |
| `--ink` | Every outline and every drop shadow. Never black, never a color's own dark shade |
| `--text`, `--text-soft`, `--text-muted`, `--text-faint` | Text, from the main line down to what is locked or off |
| `--action` | The one thing to press on a screen (sign in, send, wear), and the player's own row |
| `--secondary` | Every other button |
| `--gold` | Reward and progress: panel headers, title names, progress fills, first place |
| `--xp` (and `-shade`, `-ink`) | The level: its chip, its bar, an XP gain and what each way to gain XP pays. Not the level-up moment, which is a reward |
| `--gain`, `--loss` | Tiles won and lost, nowhere else |
| `--online` | A player playing now |
| `--mission` | A mission's place: its ring in a card, and the ring and outline the globe draws for it |
| `--streak` | The streak flame |
| `--freeze` (and `-light`, `-shade`) | A streak freeze |
| `--war`, `--tape` | A battle, the Final Battle to come, a battle's teaser. Nowhere else |
| `--refill`, `--spread`, `--bomb`, `--enclose`, `--shield`, `--virus`, `--mine`, `--rally`, `--trap` (and `-light`) | A bonus kind: its box, its slot, its reward line. `--rally` is also its halo and marks on the globe |
| `--bronze` … `--pumpkin-glow`, `--conquest` … `--halloween-enamel` | Medals only |

- **A name's color is only a hue.** The saturation and the lightness are tokens (`--author-*`), so no pick can be
  unreadable on a panel. A guest, or a player with no pick, is grey.
- **Other companies' colors follow their own rules**: the Google and Discord sign-in buttons keep their brand colors.
- **The globe is not part of the system.** The earth, the flags, the tile effects and the bonus box in the sky keep their
  own colors. The system starts at the first DOM element over the canvas.
- **The plane battle's field is not part of the system either**, as the globe is: its ground, planes, flak and the
  marks it paints on its canvas keep their own colors (`app/minigames/plane/*.ts`). Its buttons and bars over the canvas
  are DOM, and take the tokens.

## Shape

- **Every piece has an ink outline**: `--outline` on panels, buttons, fields and medals, `--outline-thin` on small
  things.
- **Shadows are hard, straight down, and ink** (`--drop-*`). No blur. A pressed button moves down by its drop and loses
  it.
- **A glow only says that something is happening** (a bonus switched on, a message arriving, a clock running out), and
  the shop uses a static halo to separate glossy artwork from its card.
- **Bonus artwork** lives in `packages/ui/src/bonus/`, with streak ice in `src/app/streak/freeze.svg`. Render each
  SVG as an image so its gradient IDs stay local when the same reward appears in the quiz, inventory and shop together.
- **Display text on a panel stands on `--text-drop`**; the big lines wear `--text-outline`.
- **Spacing is in 4px steps** (`--space-*`).
- **Use the shared pieces of `base.css`**: the panel, the action button (the one thing to press), the secondary button,
  the gold button (wearing a title, taking a reward), the icon button, the chip, the coin (the board's first three
  places; the player's own place a white coin), the field, the chat balloon in the author's pastel.

## Medals

- **Flat metal, no gradient**: one hard light edge at the top left, one hard shadow edge at the bottom right.
- **Ink**: an outline on the ring, the center and the icon, and a hard drop under the whole medal.
- **The track names the center and the ribbon colors**; a standalone title (Halloween) may have a look of its own.
- **A season's title is the one medal with a frame**: a laurel wreath and a scroll with the season. Nothing else gets
  one, so a season medal stands out even at chat size.
- **A locked medal** is a grey ring, a sunk center and a padlock.

## Layout

**The globe is the game, and four zones are all that is drawn over it.** A new feature goes in one of them; there is no
fifth panel and no new fold. **No piece covers another**, but a popover while it is open. Where each zone sits on a
phone and a desktop, and why: [The screen](docs/screen.md).

| Zone | What goes there | Where |
|---|---|---|
| **Status** | Who you play for, its rank, the season's clock: chips read at a glance | Phone: the top bar. Desktop: the menu's head, the season at the top centre |
| **Moments** | Something that just happened: the quiz, a bomb, a caught box. One at a time, then gone | Under the status zone |
| **Play** | What every click needs: the clicks left, the slowdown, the bonuses held; under them the player's level and its XP | One bar, at the bottom |
| **Places** | Everything read or set: the board, the chat, the account, sharing, the settings. One open at a time | Phone: tabs at the bottom, each a sheet. Desktop: the menu's tabs on the left, the chat on the right |

- **Ask in this order.** A moment? Moments. Needed on every click? Play, and that is rare. Anything else is a place, or
  a line inside one.
- **A place holds one kind of thing, and there is no place for the rest.** A "More" drawer was tried: it filled with
  whatever had no home.
- **Keep the frame still when switching tabs.** Size a tabbed menu to the available space so its tabs and close
  button stay under the player's finger. Scroll long content inside the frame. A standalone prompt can fit its
  contents. Show the bottom fade only when there is more to read.
- **Reserve space for the whole set.** Switching the piece on display must leave the choice buttons, item
  description and purchase action in place. Check the smallest and largest pieces at the same screen size.
- **The cards beside the pointer are the one thing outside the zones**: the card on who holds a tile, and in orbit the
  card on a territory. Each is about what is under the pointer, and goes when the pointer leaves.
- **A line holds two things at most.** A third goes where it fits, a place.
- **The leader's frame holds the anthem**: the music is the leader's, so the player is on the board, not on the globe.
  It follows the board's order, so the frame never holds another country's anthem.

## Moods

**A mood is the same look with a few tokens redefined**, under one attribute: `[data-mood="battle"]` in `tokens.css`.
A component never asks which mood is on; it reads its tokens. `useMood` writes the attribute on the root from what the
schedule plays (see [Battles](docs/battle.md)). One element may wear it alone: a battle's teaser, the home page's Final
Battle panel.

- **Battle**: the panels go charcoal, the secondary button steel, and `--war` comes out. Gold keeps its job, so a coin, a
  header or a progress fill looks the same in a battle. The sky stays. The globe's halo turns to ember, outside the
  system as the rest of the globe is.

## Motion

Short and springy: a press lands in about 120ms, a panel opens in about 200ms. Under `prefers-reduced-motion: reduce`,
movement goes and color stays: every component follows that rule, and a new one does too. An endless animation moves
only `opacity` or `transform` (see [`docs/styling.md`](docs/styling.md#endless-animations)).

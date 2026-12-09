# Design system

ClickPlanet looks like **a box of toy soldiers laid out on a night sky**: flat
colors, a thick ink outline around everything, hard drop shadows, and Luckiest
Guy for the game's own words. The globe is the one thing drawn in light and
shade; everything laid over it is a toy.

It was picked against nine other directions (pixel art, mission control, sports
broadcast, a passport, a war poster…) for one reason: it is the look the game
already had in its best part, the title medals, and nothing in it asks the
game to talk in another universe's words. Conquest, flags and army titles fit a
toy box; they do not fit a space station or a TV studio.

## Where it lives

- **`packages/ui/src/tokens.css`** (imported by `src/tokens.css`) holds every color, font, size, radius, outline and
  shadow, and nothing else. A value that is not there is not part of the game's
  look.
- **`packages/ui/src/base.css`** builds the shared pieces out of them: the panel, the box
  inside a panel, the buttons, the chips, the field. `src/index.css` imports it first, and adds the coins.
- **A component's own CSS says only what makes that component itself**, and
  says it in tokens. It never restates a shared piece's size, radius or font
  (see [`docs/styling.md`](docs/styling.md) for how that went wrong once).
- A shade the tokens lack is a mix, not a new literal:
  `color-mix(in srgb, var(--gold) 30%, transparent)`.
- **`src/designTokens.test.ts` holds all of this**: it fails on a color or a
  font family written anywhere but `tokens.css`.

## Type

Two families, and each has one job.

| Token | Face | For |
|---|---|---|
| `--font-display` | Luckiest Guy | The game's own words: the logo, panel headers, buttons, country names, counts on the board, title names, the big moments |
| `--font-text` | Rubik | Everything a player writes (usernames, messages), and every small or long text: labels, captions, rank lines, help, fields |

- **A player's words are never set in the display face.** Luckiest Guy has
  capitals only and Latin only: a Bulgarian username would come out in two
  fonts, half of it lowercase. Rubik covers Latin, Cyrillic, Hebrew and Arabic.
- **A language Luckiest Guy cannot draw** (Cyrillic, Arabic, Devanagari, Chinese,
  Japanese, Vietnamese) sets `--font-display` to a heavy face of its own in
  `tokens.css`; `src/i18n/displayFace.ts` loads it for that language alone (see
  [`docs/i18n.md`](docs/i18n.md#the-display-face)).
- **Sentence case, and no letter-spaced capitals.** Tracked uppercase labels in
  a condensed face are what made the old menus read as a generic dashboard.
- **Sizes are tokens**: `--text-xs` to `--text-l` for Rubik, `--display-s` to
  `--display-xxl` for Luckiest Guy, and `--display-hero` for the one line that
  takes the whole screen (a title unlocked). Nothing under 12px.
- **A text field is 16px or more**: Safari zooms the page in on a smaller one and
  never zooms back out.
- **Luckiest Guy rides high in its box.** Anything centred beside it is aligned
  on its capitals (`titleFont.ts` and `CountryFlag`, in `packages/ui`), and a button in the display
  face gets about 3px more padding on top than below. A flag is as tall as the
  capitals, so it goes on the text's baseline: inline in the same line, or in a
  flex row with `align-items: baseline`. Centred on the box, it sits 0.16em low.

## Color

Each color has one job. Using one for another job is the eclecticism this
system exists to stop.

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
| `--xp` (and `-shade`, `-ink`) | The level: its chip, its bar, "XP to level 13", the pill of an XP gain ("+100 XP") and what each way to gain XP pays. Not the level-up moment, which is a reward |
| `--gain`, `--loss` | Tiles won and lost, nowhere else |
| `--online` | A player playing now: the dot beside its flag on its card |
| `--mission` | A mission's place: the ring that names it in a card, the red of the ring and the outline the globe draws for it |
| `--streak` | The streak flame |
| `--freeze` (and `-light`, `-shade`) | A streak freeze: its ice cube, the ice on the flame and the rays when one keeps a missed day |
| `--war`, `--tape` | A battle: its chip, the warning tape along the dock and the chip, the start moment; the Final Battle to come: its face and tape on the season chip, the home page's panel; a battle to come: its teaser, its cards' dots. Nowhere else |
| `--refill`, `--spread`, `--bomb`, `--enclose`, `--shield`, `--virus`, `--mine`, `--rally`, `--trap` (and `-light`) | A bonus kind: its box, its slot, its reward line; All's four small boxes. `--rally` is also its halo on the globe, its pin's edge, a rallied click's "−0.5" and the bank's "0.5 per click" |
| `--bronze` … `--pumpkin-glow`, `--conquest` … `--halloween-enamel` | Medals only (below) |

- **A name's color is only a hue.** `hueOf` reads it off the pick; the saturation
  and the lightness are tokens (`--author-*`), so no pick can be unreadable on a
  panel. A guest, or a player with no pick, has `--author-chroma: 0` and is grey.
- **Other companies' colors follow their own rules**: the Google and Discord
  sign-in buttons keep their brand colors, in their components.
- **The globe is not part of the system.** The earth, the flags, the tile
  effects and the bonus box in the sky keep their own colors in `app/viewer/`.
  The system starts at the first DOM element over the canvas.

## Shape

- **Every piece has an ink outline**: `--outline` (3px) on panels, buttons,
  fields and medals, `--outline-thin` (2px) on small things: chips, coins, a box
  inside a panel.
- **Shadows are hard, straight down, and ink**: `--drop-l` under a panel,
  `--drop-m` under a button, `--drop-s` under a small button, `--drop-xs` under a
  chip. No blur. A pressed button moves down by its drop and loses it.
- **A glow only says that something is happening** — a bonus switched on, a
  message arriving, a clock running out — and never decorates.
- **Radii**: `--radius-l` panels, `--radius-m` buttons, fields and boxes,
  `--radius-s` chips, `--radius-pill` pills and round buttons, `--radius-xs` the
  corner a chat balloon points from.
- **Display text on a panel stands on `--text-drop`**; the big lines (the logo,
  a title name, an unlock) wear `--text-outline`, and a hero line wears
  `--text-outline-l`.
- **Spacing is in 4px steps**, `--space-1` to `--space-6`.

## Pieces

- **Panel**: `--panel`, the outline, `--radius-l`, `--drop-l`, a `--sheen` line
  along its top inside edge. Its header is display gold on `--text-drop`.
- **Buttons**: the action button (red, display face), the secondary button
  (blue), the gold button (wearing a title, taking a reward), and the icon
  button (a raised square). All outlined, all on a drop.
- **Chip**: a small pill on `--outline-thin`, for a count that changed, a tag,
  a stamp.
- **Coin**: the first three places on the board, in gold, silver and bronze with
  one hard shadow edge inside. The player's own place is a white coin with the
  number in `--action`.
- **Field**: white, ink text, the outline, `--radius-m`, 16px.
- **Balloon**: the author's pastel (`--author-balloon-lightness`), ink text, a
  thin ink outline, `--radius-m` with the `--radius-xs` corner.

## Medals

Every title is a medal, and the medals obey the same rules as everything else:

- **Flat metal**: bronze, silver, gold, platinum, and prism and holo as four flat
  bands; pumpkin, for Halloween, is eight bands of orange and its shade, like a
  pumpkin's ribs. One hard light edge at the top left, one hard shadow edge at the bottom
  right, no gradient.
- **Ink**: an outline on the ring, the center and the icon, and a hard drop
  under the whole medal.
- **The track names the center and the ribbon**: Conquest navy and red, Chatter
  teal, Devotion brown and orange, Defense slate and steel, Bombs char and yellow,
  Loot plum and pink, Quiz green and blue, Missions olive and lime, Fish deep sea and salmon, OG violet. A
  standalone title may have a look of its own: Halloween is a night-green center and
  a stem-green ribbon.
- **A season's title is the one medal with a frame**: a laurel wreath in its metal
  around a smaller disc, a crimson center and ribbon, and a crimson scroll with the
  season ("S0"). Nothing else gets a wreath or a scroll, so a season medal stands out
  even at chat size.
- **The icon** is in the metal and `--cream`, outlined in ink. The Halloween
  pumpkin is the one exception: a green stem and a face lit in `--pumpkin-glow`.
- **A locked medal** is a grey ring, a sunk center and a padlock.

## Layout

**The globe is the game, and four zones are all that is drawn over it.** A new
feature goes in one of them; there is no fifth panel and no new fold. **No piece covers another**, but a popover while
it is open: the tray of every bonus floats over the dock as "Your clicks" does, and the dock keeps its height.

| Zone | What goes there | Where |
|---|---|---|
| **Status** | Who you play for, its rank, the season's clock: chips that are read at a glance | Phone: the top bar, and on its side two pills. Desktop: the menu's head, the season at the top centre |
| **Moments** | Something that just happened: the quiz, a bomb, a caught box. One at a time, then gone | Under the status zone |
| **Play** | What every click needs: the clicks left, the slowdown, the bonuses held, and All, which opens every bonus in the bar; and under them, across the bar, the player's level and its XP, which every take fills, and each gain in the XP's place for a moment, with why | One bar, at the bottom |
| **Places** | Everything read or set: the board, the chat, the account, sharing, the settings. One open at a time | Phone: tabs at the bottom, each a sheet; on its side a rail on the left, each sheet a drawer beside it. Desktop: the menu's tabs on the left, the chat on the right |

- **Ask in this order.** A moment? Moments. Needed on every click? Play, and that
  is rare. Anything else is a place, or a line inside one.
- **A place holds one kind of thing, and there is no place for the rest.** A
  "More" drawer was tried: it filled with whatever had no home.
- **A panel is as tall as what it holds**, up to the screen, and scrolls inside.
  Its bottom fades only while more is below.
- **The cards beside the pointer are the one thing outside the zones**: the card
  on who holds a tile, and in orbit the card on a territory. Each is about what is
  under the pointer, and goes when the pointer leaves.
- **A line holds two things at most.** A third goes where it fits, a place.
- **The leader's frame holds the anthem**: the music is the leader's, so the
  player is on the board, not on the globe. The music follows the order picked,
  so the frame never holds another country's anthem.

## Moods

**A mood is the same look with a few tokens redefined**, under one attribute:
`[data-mood="battle"]` in `tokens.css`. A component never asks which mood is
on; it reads its tokens. `useMood` (`app/battle/`) writes the attribute on the
root from what the schedule plays (see [Battles](docs/battle.md)). One element
may wear it alone, for itself and what it holds: a battle's teaser and
the home page's Final Battle panel.

- **Battle**: the toys are repainted for war. The panels go charcoal
  (`--panel`, `--panel-raised`, `--panel-sunk`) and the secondary button steel,
  and `--war` comes out: the battle chip, the warning tape (`--tape`) along the
  dock and the chip, the start moment. Gold keeps its job, so a coin, a header
  or a progress fill looks the same in a battle. The sky stays. The globe's halo
  turns to ember in `@clickplanet/globe/atmosphere.ts`, outside the system as the rest
  of the globe is.

## Motion

Short and springy: a press lands in about 120ms, a panel opens in about 200ms.
Under `prefers-reduced-motion: reduce` movement goes and color stays — every
component already follows that rule and a new one does too.

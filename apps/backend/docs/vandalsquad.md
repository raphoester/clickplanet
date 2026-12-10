# The vandal squad (`internal/vandalsquad/`)

**It flags the swastikas and the banned words players paint on the map, and acts on none.** Reverting and banning stay
the operator's (`planet_revert_player`, `antibot_ban_player`): acting alone would change the policy of
[Chat moderation](../../../docs/moderation.md), where every ban and revert is the operator's. The backoffice draws each
graffiti for a person to judge (see its [Graffiti](../../backoffice/docs/graffiti.md)).

## A patrol

- **Every minute it reads the last hour of planet's ledger** (`GetLedger`), and keeps nothing between patrols, so a
  restart loses nothing.
- **A flag's paint is read whole, whoever painted it**: three players can paint one "YES".
- **Only the tiles still held by the account whose take painted them are read** (`GetTiles`): a tile taken since,
  bombed or reverted is no longer part of the drawing. `GetLedger` leaves out what a revert forgot.
- **While an arena plays a board of its own, the patrol reads nothing**: the world's tile ids are not the arena's. A
  read whose pages name two boards (a switch while it read) is refused, and the next minute reads again.
- **A drawing is kept only when it shows**: at most half the tiles touching it wear its flag. Players painting over a
  swastika on their own ground leave fresh tiles of its very shape; around those is their own flag, around the original
  another's.
- **A graffiti is its place**, its board and its tiles: a sighting on some of its tiles is it seen again, in any flag,
  and it keeps its painter, its flag and its first flagging. So one place is flagged once.
- **A new graffiti is told once, after it is saved** (the Warn line `graffiti flagged`). A save that fails ends the
  patrol, and the next one tells it.

## Who painted it

**The account whose takes first painted most of its tiles, with the flag it painted with, not the one that holds it
now.** Players paint a word over in their own flag, tile for tile, and keep its shape: two Irish players once painted
over a Polish player's slur on American ground, and the holder rule flagged the Irish.

- **The walk back stops at the first take of the ground's flag** (the flag most of the land around the drawing wears).
- **It reads 6 hours back** (`lookBack`), once a patrol and only for a sighting on no graffiti's tiles. 6 hours is about
  4 pages of `GetLedger`, 24 would be 13; the longest paint-over seen came 4 hours 11 minutes after the word. The cost: a
  word whose own paint never read, painted over more than 6 hours later, is named after who painted it over.

## What it keeps

- **The graffiti, in postgres, for good, under its board's name**: a tile id is a place on its board alone, and the name
  is how a board crosses modules.
- **A forgotten player's graffiti stays, as nobody's**, as support's notes keep their text. A graffiti with no painter
  is never seen again: the same drawing still on the map is flagged anew under its first painter.

## What reads as a swastika

**Every rule was read off real swastikas painted on the map, never off a drawn template**: a rule tuned on synthetic
right-angled swastikas caught none of the real ones. Players draw them small, in strokes one tile wide, along the
grid's lines or zigzagging across them, with uneven arms and hooks turned 60 to 120 degrees on screen. So the reading
follows the tiles and measures no right angle and no symmetry. It uses angles and steps alone, never a length on
screen, since a tile's spacing varies by a quarter over the globe.

- **A stroke counts each tile beside its path on another walk as short**: a swastika whose strokes zigzag in pairs of
  tiles held only 73% of its tiles on the paths and was missed (2026-11-17). Lowering the share to 70% read it but let a
  scribble through.
- **A drawing judged later goes into `swastikas/testdata/drawings.json` with its reason**, and the tests say which rule
  it breaks.

## What reads as a banned word

**Every rule and number was read off writings painted on production's map** (the season on `earth-2`, replayed minute
by minute). An O and a D, an I and a 1, painted five tiles tall on hexagons, are told apart only so far, **so nothing
decides a letter**: each glyph has odds for every letter, and a word is read with its letters' odds.

- **A writing joins the drawings of one flag's paint 4 tiles apart or less** (letters on the map sit 1.6 to 3.1 apart).
  A tile is as wide as the writing's median step: tiles are a sixth wider in the United States than the globe's mean.
- **A blob is no letter**: a glyph with over a fifth of its tiles having five or six neighbours in it is conquest.
- **A glyph wide for its line is also read cut in two and in three**: players paint letters touching.
- **A word's confidence is the geometric mean of its letters' odds, flagged from 0.3, and only when it shows.** A glyph
  counts as a letter players write for it (1 for I, 0 for O…); a letter may be doubled, twice at most; none may be
  missing ("niger" is not "nigger"); spaces are not painted. On the season's 97,359 writings it read the five slurs and
  gave about one false flagging every three days. `writings/testdata/writings.json` holds those and 86 that say none.
- **The words are player's banned names plus "nigga"**: a writing, like a name, has no conversation around it, and
  "nigga", which the chat keeps, is one a clip may not show (the owner, 2026-11-30). `vandalSquad.bannedWords` adds to
  them.

### The letter network

- **A small network reads a glyph as odds** (`letters/model.bin`, embedded). A model that does not load stops the boot.
- **`make letters` teaches it** (about ten minutes, seeded: the same fonts teach the same network), on fonts' letters
  painted on a hex grid as a player paints, and on letters players painted. The Google fonts are what teach it players'
  letters: Go's fonts alone read 43 of 65.
- **A letter read by a person goes into `letters/testdata/letters.json`, held out or not, and `make letters` teaches
  it.**

## Not built yet, and known gaps

- **No revert, no ban, no push**: the list and the log are all.
- **A word in several flags at once, or painted partly over shields, was never whole on the map** and is not read (the
  Madagascar word of 2026-11-27).
- **A word painted over in another flag stays after its writer's revert**: the revert gives back the writer's takes,
  not the ones over them. It is seen again, under its writer.
- **Letters four tiles tall or less, turned past about 15 degrees, written top to bottom, mirrored, or of another
  alphabet; swastikas in strokes two tiles wide** (none painted yet); **anything painted during an arena.**

## Configuration

`vandalSquad.enabled`; off, it is never built and its `AdminService` 404s. `window` is at most the 72 hours the ledger
reads at once, `lookBack` from the window to 72 hours, `interval` at most the window.

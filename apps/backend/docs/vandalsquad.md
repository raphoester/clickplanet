# The vandal squad (`internal/vandalsquad/`)

**It flags the swastikas and the banned words players paint on the map, and acts on none.** Every minute it reads in
planet's ledger what each flag's players painted in the last hour, splits the tiles they still hold into drawings, and
keeps each one that reads as a swastika, and each writing that says a banned word, under the player who painted it
first, with a Warn line in the log. Reverting and banning stay the operator's: `planet_revert_player`,
`antibot_ban_player`.

```
planet ◀─ InternalService/GetLedger(the last hour) → the takes ──────────── vandalsquad: what each flag painted
planet ◀─ InternalService/GetTiles(ids) → flag, holder, point, neighbours ── vandalsquad: what is on the map now
                                     └─▶ a swastika or a banned word that shows, on no graffiti's tiles:
planet ◀─ InternalService/GetLedger(the last 6 hours) → the takes ───────── vandalsquad: who painted it first
                                     └─▶ Warn line + the graffiti table → ListGraffiti
player ── PlayerForgotten ──────────────────────────────────────────────▶ vandalsquad: the painter is blanked
```

```
internal/vandalsquad/internal/
  paint/                        Take, Painting: each flag's tiles, with the account whose take of each came last
                                (PaintingsOf), and the tiles that account still holds (Held); FirstPainterOf: who painted
                                some tiles first (Painter); testdata/painters.json, real paint painted over
  drawings/                     TileID, Point, Tile, MapTile, Drawing (Links, Flats, Rim), Split, Visible, GroundOf
  swastikas/                    ReadingOf: whether a drawing reads as a swastika; testdata/drawings.json, the real ones
  letters/                      Reader: a letter's tiles as odds of each letter and digit (Reading); the network
                                (Network, Train) and its weights, model.bin, embedded; Sample: testdata/letters.json,
                                the letters players painted, read by a person
    handwriting/                Glyphs: fonts' letters, and the letters players painted, painted on a hex grid as a
                                player paints (Draw), for the lessons
  writings/                     Of: a paint's drawings joined into writings; Reader.ReadingOf: the banned word a
                                writing says and how sure (Reading); DefaultWords; testdata/writings.json, real writings
  graffiti/                     Graffiti (Snapshot, Anonymized), Reading, Sighting, Patrol (Since, PaintersSince,
                                SightingsOf, SeenAgain, GraffitiOf), Storage (PaintedBy, On), LinkOf
    usecases/patrol_usecase/    UseCase: one patrol; Runner, a patrol every interval
    usecases/anonymize_graffiti_usecase/   a forgotten account's graffiti, kept as nobody's
    rpc_planet/                 Planet: Takes from GetLedger, page after page; Tiles from GetTiles, 10,000 a call
    postgres_graffiti_store/    the graffiti table; inmemory_graffiti_storage/, the tests' (testing tag)
    log_graffiti/               Reporter: the "graffiti flagged" line, at Warn
  subscribers/
    player_forgotten_subscriber/   player.v1.PlayerForgotten → anonymize (group vandalsquad-graffiti-forgotten)
    log_subscriber/             logs an event it refused
  migrations/                   the vandalsquad schema
  vandalsquadv1controller/      AdminService (bag)
    list_graffiti_handler/graffiti_query/   PostgresQuery: the 500 newest graffiti
```

## A patrol

- **Every minute** (`interval`, the first at boot), the patrol reads planet's ledger over the last hour (`window`,
  `planet.v1.InternalService/GetLedger`), about 8,000 events, one page (190,000 a day measured 2026-11-10). A change
  is a take when an account made it and it gave the tile a new flag: a shield struck or raised and a bomb's clear are
  not. **Each flag's paint is read whole, whoever painted it**: each tile with the account whose take of it for the flag
  came last. Nothing is kept between patrols, so a restart loses nothing: the next patrol reads the same hour.
- For every tile of every painting of 12 tiles or more (one flag, all its players), it asks planet the tile's flag and
  the account whose take holds it now (`planet.v1.InternalService/GetTiles`). `GetLedger` leaves out what a revert
  forgot, so a reverted painter's takes are not read at all. **A tile taken since, cleared by a bomb or reverted is no
  longer the flag's drawing**: only the tiles still held by the account whose take painted them are read. `GetTiles` names
  the board in play: **while an arena plays a board of its own, the patrol reads nothing** (`drawings.ErrOtherBoard`),
  since the world's ids are not the arena's tiles, and the next patrol after the arena reads the hour again.
- They are **split into drawings, the tiles that touch each other** (`drawings.Split`), and each is read
  (`swastikas.ReadingOf`); **the drawings that sit a letter's gap apart are joined into writings**, and each is read
  (`writings.Reader.ReadingOf`, below), in `Patrol.SightingsOf`. For each one that reads as a swastika or a word, the patrol asks planet the flags of the tiles around
  it, and keeps it only when it **shows** (`drawings.Visible`): when at most half of the tiles touching it wear its
  flag. Players painting over a swastika on their own ground leave fresh tiles of its very shape; around them is
  their own flag, around the original another's. On the drawings of 2026-11-06 the originals had none of their flag
  around them and the paint-overs 57 to 100%.
- **A graffiti is its place** (`Patrol.SeenAgain`): a sighting of its kind on some of its tiles of its board is it seen
  again, in any flag, whoever holds the tiles now. It keeps its painter, its flag and its first flagging, and takes its
  latest tiles, reading, link and sighting. The patrol reads the graffiti on the sighting's tiles (`Storage.On`),
  notes the sighting, and saves it.
- **A new graffiti is named after the player who painted it first** (`Patrol.GraffitiOf`, see [Who painted
  it](#who-painted-it)). It is told once, after it is saved (the Warn line `graffiti flagged`, with the account, the
  flag, the tiles and the link), and listed every time. A save that fails ends the patrol; the next one sees the
  drawing again and tells it then.

## Who painted it

**The account whose takes first painted most of its tiles, and the flag it painted with** (`paint.FirstPainterOf`),
not the one that holds them now: players paint a word over in their own flag on another's ground, and keep its shape.
For a sighting on no graffiti's tiles, the patrol reads the ledger again over the last 6 hours (`lookBack`), once a
patrol and only then. Each tile's takes are walked back from the latest to the first take of the ground's flag
(`drawings.GroundOf`: the flag most of the land around the drawing wears, its own left out), and the earliest one
passed painted the tile. **Read off the season's real paint** (`paint/testdata/painters.json`, the players named by
their part):

- **Painted over**: a Polish player painted two "NIGGA" in the United States on 2026-11-23 (19:44 to 20:36, and 20:47
  to 20:49), on nobody's ground. After midnight two Irish players painted each over, tile for tile, in Ireland's flag
  (00:46 and 00:53). Named after the holder, the patrol flagged both Irish players. The second word's own paint held 4
  stray tiles and read 0.15: only the Irish paint read as it.
- **The ground's flag stops the walk**: "DONT", painted in Türkiye's flag on Indian ground on 2026-11-23 at 20:56, a
  minute after an Italian player took most of its tiles for Italy. The first take of the hour is the Italian's.
- **The look back**: the Irish paint came 4 hours 11 minutes after the word, the longest on the season. 6 hours is
  about 73,000 events, 4 pages of `GetLedger` (353,000 at most); 24 hours would be 13 (37). "SURI", painted in Serbia's
  flag on 2026-11-27, was painted over in France's 20 hours later: a word whose own paint never read is named after
  who painted it over past 6 hours.
- **Several players**: "YES", painted by three Swedish players on 2026-11-19, is named after the one who painted most
  of its tiles first.

## What it keeps

**The graffiti, in postgres, for good** (`vandalsquad.graffiti`): its id, its board, its painter's account, the flag
the painter painted it with,
its kind (the enum `graffiti_kind`: `swastika`, `text`), what a text says (`word`, and `confidence` from 0 to 1; a
swastika's are `''` and 0, migration `20261130110051_graffiti_text`), its tiles, when it was first flagged and last seen, and its link. **The board is
its name** (`board text`, `drawings.Board`), as planet's `GetLedger` names the board the world plays, whose takes alone it
answers: a tile id is a place only on its board (see [Boards and eras](boards-and-eras.md)). It is not planet's row id,
which this schema cannot reference, and the name is how a board crosses modules. A read whose pages name two boards
(the world switched boards while the patrol read) is refused (`rpc_planet.ErrBoardMoved`), and the next minute reads
again. Every graffiti before 2026-11-17 was painted on `earth-1` (migration `20261117133227_graffiti_board`). A row is upserted whole
(`Storage.Save`); the store finds a painter's graffiti (`PaintedBy`) and the graffiti on some tiles of a board (`On`,
`tiles && $2`), nothing else. `ListGraffiti` reads the 500
newest, newest first, with no domain object in between (see [Reads are queries](queries.md)).

**A forgotten player's graffiti stays, as nobody's.** On `player.v1.PlayerForgotten` the account is blanked
(`Graffiti.Anonymized`, the column NULL): the drawing, its flag, its tiles and its link stay, as the support notes
keep their text (see [Support](support.md)). A graffiti with no painter is never seen again: the same drawing, still
on the map, is flagged anew under the account that painted it first.

## What reads as a swastika

**Every rule was read off real swastikas painted on the map**, never off a drawn template: a rule tuned on synthetic
right-angled swastikas caught none of the real ones. Players draw them small (16 to 34 tiles; one of 90 on 2026-11-17),
in strokes one tile wide, along the grid's lines or zigzagging across them, one tile or a pair of tiles at a time, with
arms and hooks of uneven length, each hook turned 60, 90 or 120 degrees on screen. So the reading follows the tiles and measures no right angle and no symmetry:

- **12 to 150 tiles, in one piece**: 150 of `earth-1`'s, as much ground on another board (`ReadingOf`'s scale, from the
  ledger's board; 12 stays, which strokes a tile wide need). See [Sized from the board](board-scale.md).
- **Strokes one tile wide**: at most 5% of the tiles have five or six neighbours in the drawing. A blob of conquest
  has them all through its middle.
- **A centre with four ends.** From a tile with three neighbours or more, the walk out (breadth first) finds the ends
  of the strokes: a group of touching tiles as far from the centre as each other, with nothing farther next to them.
  On a hex grid a one-tile hook at 60 degrees and the corner where a zigzag meets a straight stroke both make such a
  pair; the corner's stroke goes on past it, the hook's does not. Of an end's tiles, the one whose path turns the
  most stands for it: the hook, not the arm's last tile.
- **Each branch turns once**: its corner is the tile farthest from the line between the centre and its end, with one
  step of arm and one of hook at least, and **all four turn the same way**, by 40 to 140 degrees (58 to 121 on the real
  ones).
- **The arms leave in four directions**, 45 to 135 degrees apart (46 to 122).
- **The branches are of a size**: the longest at most three times the shortest (twice at most on the real ones; four
  and six times on a path with stubs and on a wheel with spokes that the other rules let through).
- **The cross shows**: at most two of the arms are a single tile (one at most on the real ones; three on a hook-shaped
  blob the operator judged none).
- **The strokes are the drawing**: at least 80% of its tiles lie on the four strokes (85 to 100% on the real ones, 70% on
  the scribble of the samples the other rules let through), and every tile is on them or next to them (85%). A stroke
  is its branch's path and each tile beside the path on another walk as short from the centre to the end
  (`strokeOf`): a stroke that zigzags in pairs of tiles has one tile of each pair off any one path.

The reading looks at the drawing as the globe shows it, around its middle, with the north up (`Drawing.Flats`). It
uses angles and steps only, never a length on screen, so a tile's spacing, which varies by a quarter over the globe,
changes nothing.

**Measured, on 2026-11-07**: the 32 hours of replays the clips job saved, and season 0's history (its map every 30
minutes, and every 10 seconds over the Final Battle), every connected patch of one flag of 12 to 150 tiles
in them, 25,962. The reading flags 24, the 24 drawings an eye review of every candidate found to be swastikas, and nothing else.
The four drawings the operator was asked about it reads as none, as the operator judged them. `swastikas/testdata/drawings.json` holds
those swastikas (and two of them drawn again along the grid's other lines, elsewhere on the globe) and 79 drawings that
are none, each tile as `GetTiles` answers it with only its neighbours in the drawing. **A drawing judged later goes
there, with its reason**, and the tests say which rule it breaks.

**Missed, on 2026-11-17** (`nov17-us` in the samples): a swastika of 90 tiles in the United States, its upright strokes
zigzagging in pairs of tiles, read as none, and the operator reverted and banned its painter by hand. It broke one rule:
73% of its tiles lay on the four paths, as the share counted them then, the path alone. Its strokes hold 89%. Counted by
strokes, none of the 78 other samples, the 681 drawings of one flag of 12 to 150 tiles in the 49 frames of
`GetRecentMapHistory` up to 2026-11-18 10:30 UTC, or the 6,436 drawings the patrol read, replayed minute by minute from
the ledger from 2026-11-16 15:00 to 2026-11-17 16:00 UTC, reads as one. Lowering the share to 70% on the paths alone
read it too, but left 3 points over the scribble and none for a swastika whose every stroke is in pairs; counting
every walk as short, not only those beside the path, let the scribble through at 80%.

**Read per flag, measured on 2026-11-30**, on the season's ledger (see [What reads as a banned word](#what-reads-as-a-banned-word)):
the drawings each player's paint gave, under the same painters: four swastikas painted on 2026-11-21 in Romania's and
Germany's flags, by two players, and a scribble in Switzerland's on 2026-11-28.

## What reads as a banned word

**Every rule and number below was read off the writings players painted on prod's map**, never off made-up ones: the
season since the switch to `earth-2`, from prod's ledger (2026-11-18 13:41 to 2026-11-30 10:10 UTC, 3.09 million
rows, read in 64 slices), and the patrol replayed on it minute by minute: 468,384 readings of 97,359 different
writings. Players paint letters one tile wide, five to fifteen tiles tall, on hexagons, and not always well: an O and a
D, an I and a 1, an A and an R painted five tiles tall are told apart only so far. **So nothing decides a letter.**
Each glyph has odds for every letter, and each word is read with the odds of its letters.

- **A writing** (`writings.Of`): the drawings of one flag's paint, the tiles its players still hold, of 150 tiles or
  fewer, joined when two of their tiles are 4 tiles apart or less, centre to centre (the letters of the words on
  the map sit 1.6 to 3.1 apart), 12 to 1,500 tiles in all. A tile is as wide as the median step between two
  neighbours of the writing: tiles are a sixth wider in the United States than the globe's mean.
- **Lines and glyphs** (`layout`), as the globe shows them, north up: the pieces that touch are glyphs; two as high as
  each other for half the shorter are on one line, and a piece under 3 tiles tall (a dot, an accent) joins the line it
  is near; two as wide as each other for half the narrower are one glyph (an i and its dot). Top line first, left to
  right.
- **A blob is no letter** (`blob`): a glyph with over a fifth of its tiles having five or six neighbours in it is
  conquest. 90% of the 162 letters read on the map had none, 98% at most a fifth; 85% of the writings that read as a
  word they did not say had such a glyph.
- **Each glyph is read** by the network (`letters.Reader`, below): its odds of each of A to Z and 0 to 9, a letter's
  two cases one. **A glyph wide for its line** (0.8 of its height) reads whole, and cut upright in two and in three
  where both sides read most surely: letters painted touching ("NIG / GER" of 2026-11-22, its E and R touching).
- **A word** (`word.confidence`) is the geometric mean of its letters' odds, over the run of glyphs, in reading order
  across the lines, and the way of reading each wide glyph, that write it most surely. A glyph counts as its letter or
  a letter players write for it (I 1 L, O 0, E 3, A 4, S 5, G 6, T 7, B 8, Z 2); a letter may be written twice ("niggger"),
  twice at most; none may be missing ("niger" is not "nigger"); spaces are not painted ("SIEGHEIL").
- **Flagged from 0.3** (`MinConfidence`), and only when it shows (`drawings.Visible`), as a swastika.
- **The words** are `writings.DefaultWords`: player's banned names (see [Player](player.md)), since a writing, like a
  name, has no conversation around it, and "nigga", which the chat keeps but a clip may not show (the owner's call,
  2026-11-30). `vandalSquad.bannedWords` adds to them.

**Measured, on 2026-11-30**, on the 97,359 writings of the season: five slurs, read 0.32 to 0.99, and four writings
that say no word, read 0.30 to 0.39, scraps of conquest read as "1488", "hitler" or "nigga": a false flagging every
three days.
`writings/testdata/writings.json` holds the five, and 86 writings that say none (the 60 the reading came closest to
reading as a word, 25 clear texts of the season, "FREEDOM", "GARIBALDI", "SUNSET SHIMMER"…, and the Madagascar word
below); the tests read each.

| Writing | Painted | Read |
| --- | --- | --- |
| "NIG / GER" | 2026-11-22 15:22, São Tomé's flag on Saudi Arabia, reverted since | nigger 0.99 |
| "NI / GGER" | 2026-11-20 20:39, France's flag on Russia, the same player | nigger 0.39 |
| "NIGGA" | 2026-11-22 15:16, São Tomé's flag on Russia, the same player | nigga 0.98 |
| "NIGGA" | 2026-11-23 20:42, Poland's flag on the United States | nigga 0.86 |
| "NIGGA" | 2026-11-23 20:47, Poland's flag on the United States, the same player; read at 2026-11-24 00:55, painted over in Ireland's flag, and stood five days | nigga 0.32 |

**Read per flag and named after the first painter, measured again on 2026-11-30**, on the same ledger: each flag's
paint every minute, shown on the map by the flags around it (a tile no take changed since the switch to `earth-2`
wears what its first change says it wore, or the map of 2026-11-29 09:00), one graffiti per place. **The five slurs,
each under its writer, and one false flagging** (scraps of conquest in Djibouti's flag read 0.32 as "hitler",
2026-11-29). Each player's paint, named after the holder, gave the same five places and one false flagging (another
scrap there, read 0.31 as "nigga"), but the second American word under the Irish player who painted it over, and one
more graffiti under the other. The two words in Russia were painted over in Poland's flag on Poland's own ground
there: they no longer show, and neither patrol flags the Polish player. No slur was painted by several players; the
flag's paint is read whole for words like "YES".

**Missed, as anything reads the map**: the "NIGGA" reported in Madagascar on 2026-11-27 (`nov27-mg-nigga` in the
samples) was never whole on the map, in any flag. Its writer painted it in the French Southern Lands' flag (18:04 to
18:06), beside a face painted in the same flag (17:32 to 18:04). 21 of its tiles held shields, so the writer's one
click on each only struck a shield and changed nothing (most of the N's slant, part of the second G); one Polish
player painted the 39 tiles that did change over, 18:05 to 18:10. Those 39 read as "IIRG" (0.05 as "nigga") in the
writer's paint, in the Polish paint and in both, minute after minute. "Fuck you Raph", reported on 2026-11-28 in the
Democratic Republic of the Congo, is in two flags ("FUC" and "RAPH") and says no banned word.

### The letter network

`letters`: two convolutions of 3 by 3, each pooled by 2, then two dense layers, 115,326 weights (`model.bin`, 450 KB,
embedded; a model that does not load stops the boot). A glyph is drawn as soft dots, scaled to fill 16 of 20 pixels,
its shape kept (`pictureOf`). Reading one costs about 0.3 ms; a writing about 20 ms.

**It is taught by `make letters`** (`cmd/letters`, about ten minutes on 12 cores, seeded: the same fonts teach the same
network), on letters drawn afresh each of 10 passes of 186,000: the Go fonts and 19 Google fonts fetched once into
`$TMPDIR` at a fixed commit (pixel fonts for the letters painted five or six tiles tall, hands and markers for the
rest), each letter thinned to its middle line one tile wide or drawn 5 to 9 pixels tall, sized 4.5 to 14 tiles,
slanted, shaken, painted on a hex grid turned at random one tile per step of its strokes, a tile missed now and then
(`handwriting`); and three times in ten a letter players painted, turned and stretched a little.

`letters/testdata/letters.json` holds 183 letters of 40 writings of the season, read by a person: 114 taught, and 69 of
13 writings held out of the lessons (the slurs of 2026-11-22 and 2026-11-24 among them). **Measured, on 2026-11-30**:
it reads 62 of the 69 it never saw (an N as an H, a W as a U, an A five tiles tall as an N), and the 114 it was taught.
Taught on the fonts alone it read 61; on Go's fonts alone, in the trials before, 43 of 65, and on the Mac's 52: the
Google fonts are what teach it players' letters. **A letter read by a person goes in the file, `held` or not**, and
`make letters` teaches it.

## What it does not do yet

- **No revert, no ban, no push.** The list and the log are all. Acting alone (planet's revert, the antibot's ban, a
  push to the operator) is a policy change of [Chat moderation](../../../docs/moderation.md)'s, where every ban and
  revert is the operator's, and its own step.
- **A word in several flags at once, or painted over more than the window**, is read in part or not at all; one
  painted partly over shields was never on the map whole (Madagascar, 2026-11-27).
- **A word painted over more than 6 hours later**, whose own paint never read, is named after who painted it over.
- **A word painted over in another flag stays after its writer's revert**: the revert gives back the writer's takes,
  not the ones painted over them. The graffiti is seen again, under its writer.
- **Letters four tiles tall or less, turned past about 15 degrees, written top to bottom, mirrored, or of another
  alphabet.**
- **No swastika in strokes two tiles wide or more**: none was ever painted, so none is in the samples.
- **Nothing painted during an arena battle**: the ledger's read leaves out what was played on an arena's map.
- **A drawing painted over more than the window, or in several flags, is seen in part or not at all.**

## Configuration

`vandalSquad` (see [Configuration](configuration.md)): `enabled`, `database` (schema `vandalsquad`, one connection in
production), `redis` (planet's, for `PlayerForgotten`), `gameUrl` (the page a link opens,
`https://clickplanet.lol/play`), `window` (1h, at most the 72h the ledger reads at once), `lookBack` (6h, from the
window to 72h: how far back a new graffiti's painter is read), `interval` (1m, at most the window) and `bannedWords` (none: the words a writing is flagged for beside `writings.DefaultWords`). It asks planet over the internal listener. Off, it is never built, and `vandalsquad.v1.AdminService`
404s.

`vandalsquad.v1.AdminService/ListGraffiti` is on the admin listener, so the connector offers it as
`vandalsquad_list_graffiti` (see [Claude as a connector](connector.md)), and the backoffice's Graffiti page draws each
graffiti from its tiles, for the operator to judge by eye, beside its painter's ban and revert (see the backoffice's
[Graffiti](../../backoffice/docs/graffiti.md)).

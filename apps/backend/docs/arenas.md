# Arena battles

**A battle whose rule set has `arena.on` is fought on a fresh map, and the map from before comes back, tile for tile,
when it ends** (the owner, 2026-11-09). Planet calls the fresh map an arena and never learns the word battle; the
gamemaster calls it an arena battle.

**An arena is a shell** (the owner, 2026-11-10): it switches the map that plays and seeds it, and plays no game rule.
Each rule a battle plays on the fresh map is a knob of its own in its rule set, and plays on any map: [the
reach](reach.md), and [the capitals' rules](capitals.md) (the knock-out, fixed capital shields, the cut-off). Until
2026-11-10 the arena carried those rules, so no other mode and not the world's map could use them. A game mode is a set
of knobs: Capital Siege is one rule set ([below](#capital-sieges-set)).

## The order

**Every step waits on an answer kept in postgres, never on a time margin**: the schedule, the plan tick and the map
tick run each second with no order between them. Day K ends as the battle starts (T1), and day K+1 starts as it ends
(T2):

1. At T1, the antibot plays the battle's set; the other modules keep the set before. The judge reads whether the set
   makes an arena battle and plays the knock-out, and keeps it. Scoring closes day K on the world's map.
2. Once day K is answered, planet opens the arena: it saves the world's tiles not flushed yet, keeps the arena, lays
   the seed, and plays the empty map with a new epoch, every stream cut.
3. Once the arena is kept opened, every module plays the battle's set (decided at T1), and scoring opens the battle's
   round from nothing.
4. At T2, scoring closes the battle's round on the arena.
5. Once it is answered, planet closes the arena: it deletes the arena's map and plays the world's again, with a new
   epoch.
6. Once the arena is kept closed, scoring opens day K+1 and the gamemaster tells `DayStarted`.

- **Nothing opens on the map while an arena battle that ended before it has its arena open** (`Plan.Waits`). It holds
  a round's and a book's open, the day told (so the flag missions draw on the world's map), a season's reset (a reset
  before the restore would be undone by it) and the next arena.
- **The battle's set plays on planet only once its arena opened** (`Plan.SetWaits`; the owner, 2026-11-10). A rule of
  the set plays on any map, so at T1 it would play 2 to 4 s on the world's map: a knock-out there would clear a real
  country's land. Every module but the antibot waits with planet, so a battle's boxes come with its map. The arena's start
  freeze covers the moment between the fresh map and the set. At T2 the next set plays at once: the end freeze holds
  the arena until the world's map is back.
- **An arena battle whose arena never opens gets no open in scoring, and scores nothing**: its close is answered missed,
  and the arena closes with the map left as it is. Until 2026-11-10 its round opened from nothing all the same, was
  scored on the world's map, and each country gained its whole land.
- **An arena battle is judged once, as it starts, and kept**: a set edited during the battle changes neither its
  judgement nor its round's ranking.
- **A battle that opens its book is plain** (`Plan.Judge`): the season's reset blanked the map already, and an arena
  opened then would keep the old season's map aside.

## Planet's arena

- **One table keeps every map, keyed by `map`**: `world` and each open arena's. Nothing is copied: the world's rows
  stay as they are while an arena plays, and a column added to a tile, or a remap, reaches every map. One map plays at
  a time, and the boot loads the open arena's or the world's.
- **An arena opens once, never after it closed, never at or after its end, and never while another is open.** An arena
  that never opened closes too, with the map left as it is, so day K+1 never waits for ever.
- **`MoveArenaEnd` takes only a sooner end.** An end within the freeze (8 s) or past freezes the map at once.
- **The open and the close run detached from the request**: a caller that gives up never stops a swap halfway.
- **Neither writes a ledger event**: every event names the map it was made on ([below](#the-ledgers-readers)).
- **Viruses, mines and traps stay with their map**: the world's come back with it, the arena's go with it. A rally is
  no map state: it lasts through the open and the close.
- **The freeze**: every play is refused for `arena.freeze` after the map went blank, and from that long before the
  battle's end until the world's map is back. It is read from the battle's set as the arena opens and kept with the
  arena, so a boot keeps it. The start freeze outlasts `GetMap`'s 5 s cache, so a page that reloads reads the new map.
  **`GetBudget` does not say an arena's freeze**: a page that reads `frozen` locks its clicks until it reads the budget
  again. A refused click shakes as a throttled one.
- **No tile is locked while an arena plays**, and an unlock or a transfer waits for the world's map. The world's lock
  marks stay in its rows and come back with it ([Tile locks](tile-locks.md)).
- **A deleted account is taken off every map**, so the world's map played again names it no more.

## The board an arena plays (`arena.board`)

- **A set's `arena.board` names the board its arena plays; empty is the world's board.** `default` may name none, or
  every arena would play it. A board this build does not carry is refused at the save and at the open.
- **Every rule reads the board in play while the arena plays**: its tiles, neighbours, bridges, capitals and spacing (a
  bomb's radius, a rally's ring). The seed is laid on it. The world's era resumes at the close.
- **Pages reload inside the start freeze**: an open cuts every stream, and a page whose stream opens on another board
  reloads (see the frontend's [The board the page draws](../../frontend/docs/board-reload.md)).
- **A play in flight as an arena opens lands on the arena's map**: it passed the freeze check before the blank. On
  another board that is a take of another place, as the gap at T1 already allows.
- **The world's switch of board is refused while an arena plays** (see [Boards and
  eras](boards-and-eras.md#the-worlds-switch-of-board-switchboard)).

## Seeds

- **An arena's fresh map starts from a seed its rule set names** (`seed`, a `oneof` of patterns). The arena knows no
  pattern: a new one is a message in the `oneof`, a type in `seeds` and one case in `seeds.Part`.
- **`capitals {shields}`**: each capital held by its country with that many shields, past `charges.shield.perTile`. A
  sold flag has no ground, so it gets a seat, the land tile nearest its pin, played as its capital (see
  [The seats](capitals.md#the-seats)). No ledger event and no holder: no player took them.
- **The seed is written in one transaction with the arena kept.** Before 2026-11-10 the arena's rows waited for the next
  flush, and a crash in between would have booted an arena with no start.
- **A failed read of the flags' pins refuses nothing**: the open is asked again.

## An arena that finishes before its end (`arena.endsWhen`)

**A battle can end before its end time when its arena's game is over under its rules** (the owner, 2026-12-07).
Capital Siege ends when one flag or none still stands. Capital Siege of 2026-11-14 was won at 19:54 and ran empty to
21:00.

- **The arena decides that its game is over; the gamemaster only hears that it finished**, with no winner and no
  reason, and ends the battle 30 s later (see the gamemaster's [An arena that finishes
  early](gamemaster.md#an-arena-that-finishes-early)). The winner stays scoring's.
- **The last flag standing needs `arena.on` and `capitals.knockOut`**, or the set is refused at the save.
- **Every capital stands, a sold flag's seat too, whether anybody plays for it or not.** An arena that opens with one
  capital or none never had a knock-out, so it never finishes early.
- **The finish is kept once, only while the arena is open, never in its start or end freeze**, with
  `planet.v1.ArenaFinished` in planet's outbox in one transaction. A lost `ArenaFinished` would leave the battle running
  on a frozen map until its end time. Then the map freezes until the close, and every stream hears `arena_finished`.
- **Left on purpose**:
  - Between the knock-out and the finish, a play still lands for a few milliseconds. With the reach, a flag that is out
    reaches nothing.
  - A finish and a close at one moment: the `ArenaFinished` names an arena that closed, which the gamemaster ignores.
  - A stream opened after the finish does not hear `arena_finished`: the page learns the end from the battle's moved
    end.

## Capital Siege's set

**Capital Siege is one rule set, `capital-siege`, saved by hand.** Planet's plays an arena on `siege-1` that ends at
the last flag standing, the capitals seed, the reach, the knock-out, fixed capital shields and the cut-off, with no
bomb, enclosure, spread or rally. Read its values with `planet_get_rules` and `bonuses_get_rules`.

- **On `siege-1`, with no spread** (the owner, 2026-11-17). On the world's board, an unlimited spread of 19 tiles a
  click was there to fill the map fast, and its animation spammed the screen. `siege-1` has 27,259 tiles: with no
  spread, 15 players at a click a second fill it in about 30 minutes. `charges.spread.off` keeps the spread clicks a
  player brought for after the battle. So a battle's XP is a tile a click: wanted, no inflation.
- **No rally** (the owner, 2026-11-18): a ring scales with the board's spacing, so `default`'s ring covers most of
  Europe on `siege-1`, at half a click. The bonuses' set weighs `rally` 0, so a box never draws one that pays nothing.
- **Capitals start with 50 shields** (2026-11-13): a simulation with production's battle numbers let the first
  knock-out wait 20 to 36 minutes with 100, and knocked a flag out after 1 to 4 minutes with 25.
- **The cut-off** (the owner, 2026-11-19): a flag holds one land around its capital, so a march on a capital is a
  corridor the enemy can cut behind it.
- **`SaveRuleSet` replaces every value of the set and has no dry run**: every change carries the whole set. A save
  changes nothing on the map between battles, and a set that cannot play is refused with every reason, which is the
  check.
- A virus or a mine a player brought from the world can still be played when its weight is zero. Set
  `charges.virus.off` or `charges.mine.off` to prevent spending it during the battle.

## The ledger's readers

**Every ledger event names the map it was made on, and its board**, so a reader keeps the events of the map it reads.
No event marks an arena's open or close, and no copy of the ledger is made.

- **The world's readers skip the arena, so the world's map before and after it joins up** (the owner, 2026-11-10):
  `GetReplay`, `GetMapHistory`, `GetRecentMapHistory` and `GetLedger`. Their frames stand still over the battle, and no
  replay of the battle itself is built. While an arena plays, `GetReplay` and `GetRecentMapHistory` rewind from the
  world's map as postgres keeps it. `GetReplay` lists each stretch an arena played (`asides`), so the clip generator
  tells no round that ended in one.
- **A revert waits while an arena plays**: `Forget` hides by position, and would hide the world's takes the revert did
  not undo. After a battle, an arena take is none of the world's, so a revert never blanks a world tile.
- **The readers of the map on screen** (`GetTileHolder`, a province's last fortify) keep that map's events.
- **What counts takes sees the arena's as the world's**: scoring's rounds and standings, progression's counts, the Hall
  of Fame's totals, `TopPlayers` and `FindPlayers`, the antibot, the attack pings, and a player's missions when the
  battle's set keeps them on. A take for the flag is a take for the flag on any map. The flag missions count none: a
  battle is no day.

## Known gaps

- **At T1, about 2 to 4 s** between the cutoff and the blank: clicks land on the world's map after day K was read, and
  count as no gain.
- **At T2, about 2 to 3 s** between the restore and day K+1's open: clicks become part of K+1's start.
- **An operator's paint during an arena** is lost with it.
- **`TopPlayers` and `FindPlayers`' tiles held** match each tile's last take to the map that plays, arena takes
  included: just after a battle, a tile the arena's taker's flag also wears on the world's map counts as held. Telling
  them apart would take the arenas into `find_players_usecase`, past five ports.
- **A set with `arena.on` on a plain entry** plays its rules on the world's map: only a battle is judged.
- **An arena battle in a break**, when no season runs, is no round and is not judged: no arena opens, and its set plays
  on the world's map, the knock-out included. Production's battles run inside a season.
- **A freeze of 0**: the fresh map plays the day's rules for the second before planet plays the battle's set.
- **The knock-out without the reach**: a flag that is out can still take tiles. Fix it when a mode needs it: the
  allegiance refuses a take for a flag that does not stand.
- **An end moved sooner less than a second before it**, or while planet does not answer: the arena freezes once the
  move lands, at the next pass or a minute later.

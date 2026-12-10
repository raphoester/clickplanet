# The capitals' rules: fixed shields, the knock-out and the cut-off

Three knobs of a rule set play on the capitals (`capitals.fixedShields`, `capitals.knockOut`, `capitals.cutOff`). All
are off in `default`. Capital Siege plays all three on its fresh map; any set may play them on the world's map too. The
rules are pure (`clicks.CapitalRules`, `clicks.CapitalPlay`); the tile storage only does the atomic work under its lock.

## The seats

- **A flag with no ground of its own (a sold flag) plays from a seat, which is a capital in every rule**: the knock-out,
  fixed shields, the cut-off, the standing and the crown. On the world's map a sold flag has no capital.
- **The seat is the land tile nearest the flag's pin that is no capital and touches none.** The flags sit in the order
  of their codes, and each seat counts as a capital for the flags after it, so two flags pinned on one city sit apart.
- **A pin is a point, never a tile.** The seat is snapped on the board the arena plays, as it opens: each board numbers
  its tiles its own way, so no seat outlives its map.
- **The seats are kept with the arena's map** (`planet.seats`), written in the transaction that opens the arena and
  deleted with its map.
- **A flag opened while a siege runs joins the next one.** It has no seat on this map, so while the knock-out plays it
  does not stand and a pledge to it is refused. **A flag closed while a siege runs plays to the end**: its seat stays,
  and the rules' lock keeps it playable.

## Fixed shields (`capitals.fixedShields`)

- **No shield is added to a capital**, whoever holds it: a placement is refused and the charge given back, and a fortify
  raises every tile of the province but it. A capital keeps the shields it has, the seed's on a fresh map.
- **No mine goes on a capital while the knock-out plays**: its take would clear the flag's land, the mine with it,
  before the mine went off. **A trap goes on one**: it springs inside the take's own claim, before the knock-out. See
  [Charges](charges.md#mine).

## The knock-out (`capitals.knockOut`)

- **A take of a flag's capital knocks the flag out: the taker keeps the capital, and every other tile of the flag goes
  blank.**
- **It is decided under the tiles lock, right after the take**, where a fortify is, so two takes racing for one capital
  knock the flag out once.
- **The rule reads the capital's flag, not the tile's last owner**, so a capital left blank by a bomb still falls to the
  next take. A bomb takes no tile for the bomber, so it never knocks a flag out.
- **An enclosure asks once its whole pocket is written**, so the clear never takes a tile the same pocket takes after it.
- **A knock-out is one event** (`knock_out`) at one map version, with every tile it cleared, after the take's own event.
- **The flags out are written by the flush that writes the tiles**, so a flag is never saved out apart from its blank
  land. A flag out on a map stays out there while the rule is off, and is out again if it comes back on, until a wipe.
- **In the ledger, its takes are each cleared tile, for nobody, as a bomb's**, so the map history sees the blank. It
  strikes nothing.
- **The chat announces every knock-out. No Discord ping.**
- **Scoring places a battle that plays the knock-out on survival**: the flags still standing first, then the last one
  out first (see [Scoring](scoring.md#the-rules)).
- **The allegiance reads which flags still stand** (see [Allegiance](allegiance.md)).

## The cut-off (`capitals.cutOff`)

- **A flag's land must hold to its capital at all times: a take that cuts land of a flag from its capital clears the
  land cut off.** The taker keeps the tile it took.
- **Land holds together through the same links as [the reach](reach.md)**: the flag's own tiles next to each other, and
  the bridges whose both ends it holds. So with the reach, every take joins its flag's land.
- **The rule reads only the edge**: the flag's tiles linked to a tile it lost. Nothing is cut when the edge holds
  together by itself and the capital is still the flag's, which is most takes at a front. Otherwise a walk from the
  capital stops once it reached every edge tile. So land cut off before the rule played stays: a set switched on over
  the world's map clears nothing at once.
- **Every write asks once per flag it took tiles from, with every tile that flag lost** (a claim, a virus's tick, a
  mine's explosion), after its takes and their knock-outs. Two tiles of one enclosure, or of two mines' blasts, can cut
  together what neither cuts alone. A spread is one claim per tile.
- **With the knock-out, a take of a capital knocks its flag out first**, and the cut-off finds no land left. **Without
  it, the capital taken cuts the flag's whole land**, and the flag still stands.
- **A cut-off is one `cut_off` event per flag** at one map version, after the take and its knock-out.
- **In the ledger, its takes are for nobody**, so no account gains XP or a take for it. **No fact goes to the other
  modules and the chat says nothing**: a cut-off is too common for a line.
- **Known gaps**: a bomb, an operator's paint and a revert clear tiles with no cut-off after them. Without the reach, a
  take away from the flag's land is not cut.

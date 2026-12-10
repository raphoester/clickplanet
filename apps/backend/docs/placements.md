# A shield's way from the hand to the tile

**A shield leaves the hand in postgres and lands on the map in memory, so no one transaction holds both.** A placement
(`internal/planet/internal/placements`) is the shield between the two: a row in `planet.placements` from the spend until
the map's flush saves the shield, or until the shield goes back to the hand. So a shield is never lost, and never given
twice.

Why not one step:

- **The map step cannot run inside the postgres transaction.** One lock guards the whole map; held across a database
  call, a slow database would stop every click.
- **The map step cannot come first.** Every player would see a shield that can then go away, and a click could break it
  in between.

## The steps

1. **The gate** refuses before anything is spent: an unknown flag, a tile out of range, a tile of another flag or a full
   one, a flag the caller does not play for, a refused caller.
2. **The take**: one transaction, under the account's lock, spends the shield and keeps a placement.
3. **The map** checks the tile again under the tiles lock, adds the shield, and keeps the placement's id beside the
   tile's dirty bit.
4. **The flush that saves the tile ends the placement, in the same transaction.** A failed flush keeps the ids with the
   dirty bits. A reset and an arena's end flush first, so the shields placed before them are confirmed too.
5. **A refusal by the map** (the tile changed hands between the gate and the lock) gives the shield back: one
   transaction ends the placement and returns the shield. **The return has no cap**: it grants nothing, it puts back what
   step 2 took. So a hand above a stack size that a battle's set made smaller still gets its shield back. A grant keeps
   its cap.

## A stop between the steps

- **A placement ends only in the transaction that saves its shield to `planet.tiles`.** So a placement left at boot is a
  shield the tiles do not hold: the map never took it, refused it, or took it and was killed before its flush.
- **The boot gives every one back**, before any request. A failure is logged and leaves the rows for the next boot: none
  of them is a shield this boot placed.
- **It needs one server at a time**, as the map does ([Durability](durability.md)): the deploy stops the old server
  before it starts the new one.
- **Each step is safe to run again.** The return reads the placement under a row lock and changes only one still under
  way, so the request and then the boot give back one shield.
- **What stays open**: another tab that reads `GetCharges` in the millisecond between the take and a return sees one
  shield fewer. A grant in that millisecond, on a hand at its size, leaves the hand one above the size after the return,
  a hand the rules keep ([Charges](charges.md)).
- **An ended placement is no row**: nothing reads it, and it would keep an account id.

## Not the other charges

A bomb, a spread and an enclose spend, then act on the map, but **their map step never says no**: a clear fails only on
a tile out of range, and a spread or an enclose strikes a shielded tile rather than refuse it. So there is nothing to
give back. Their one gap is a hard kill in the second between the spend and the flush, which every take shares
([Durability](durability.md)).

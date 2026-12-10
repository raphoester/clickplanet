# The capitals

The rules are the server's: no shield on a capital, the knock-out and the cut-off (the backend's [The capitals'
rules](../../backend/docs/capitals.md)). The page learns which play from `GetChargeRules` and draws them.

- **The board's capitals file is read once, the first time either rule plays**, and a file written for a map of another
  size is refused. **An arena's seats come with every map read**, and the globe's capitals are the file and the seats
  together: the crown, the fixed shields, the mine's gate and the standing read them all.
- **A capital still standing wears a gold crown on the top of its tile**, as a crest on a shield. A ring in the middle
  read as a pink shield.
- **The crown is drawn last, over every ring and flash of the tile**: the front's white ring runs through the top of the
  tile, and a crown under it read as a bug. Its texture is read on every fragment of the tile and kept inside its box:
  read only inside the box, the edge had no gradient and drew a grey frame around the crown.
- **A capital's badge counts every shield it holds.** Its 100 shields read 10, the most a tile holds, so its first 90
  hits changed nothing on screen. The sheet of badges grows by tens to the most a tile holds on the map, and falls back
  once no tile holds more. Past 16 cells it is laid out square: 255 stay under 4096 px.
- **A knock-out and a cut-off are one event each, after the take.** The globe flushes the earlier updates first, as for a
  bomb, then clears each tile at its version. **The page needs no cut-off rule**: it only draws the blank tiles.
- **The flags still in mirror the server's rule** (`domain/standing.ts`): every flag while the knock-out does not play,
  else a flag with a capital not out. A sold flag stands on its seat; on the world's map none has one.
- **The out window can be closed, to watch.** A click out of reach opens it again.
- **A pick in the out window asks to be confirmed, and Confirm takes no click for 1 s after it shows**
  (`CONFIRM_ARM_MS`). The window opened under a player still clicking the globe, whose next click picked the flag under
  the finger and locked it.
- **The fake backend plays neither rule.** Check them on the local stack.

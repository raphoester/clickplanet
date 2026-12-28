# Charges on the page

What each charge does is the server's call ([Charges](../../backend/docs/charges.md)); the page predicts and draws it.
This doc holds the page's decisions: how it follows the charges, the switches, the inventory, and how each kind is
aimed and drawn.

## Following the charges

- **Only a grant pushes the charges.** The page reads `GetCharges` at load, when a click goes out under a new token, and
  when its stream comes back after a gap. A grant from outside the player's own clicks (a box, a right answer, an
  operator) comes on the planet stream as `charges_granted` and replaces them with no read. Otherwise the page follows
  its own calls, and a charge spent in another tab stays on screen until the next read.
- **A use takes its charge off at once, and gives it back unless the server says none is held**: a bomb, a virus, a
  mine, a trap, a rally, a shield.
- **An accepted click sent with spread on takes a spread click off, and the player's own `tilesEnclosed` an enclosure**,
  unless that kind is unlimited or off. A ring around only Void still has a wall and an empty fill.
  Play its outline and sound, count the charge once and let the Void update show the damage. No flag changes
  hands underneath the tissue. Clearing the last piece of Void over a friendly wall tile can complete the ring.
- **Base sizes and switches are rules** (`GetChargeRules`), read at load, on each `rulesChanged`, and when the stream
  comes back after a gap that may have hidden one.
- **Storage levels belong to the account.** `ChargesHeld.storageLevels` carries a level per upgraded bonus.
  At level zero the inventory shows the active base. Each higher level selects its total from the same
  bonus in `GetChargeRules.storageLimits`. This keeps the shop and inventory in sync when a battle changes
  those totals, including a return to a smaller limit with surplus charges still held. A [storage purchase](coins.md)
  updates the hand on the same stream as other grants. Its empty reward list avoids a spurious reward notice.
  New reads supersede earlier reads, and a grant supersedes an inventory read sent before it arrived.
- **The gates come from two modules**: whether they are on and the open kinds from bonuses' `GetGrantRules`, the ladder
  from progression's `GetLevel`. Bonuses has no stream, so `GetGrantRules` is read at load and each time the
  gamemaster's turn moves to another entry. **With no session held the page reads no level**, so a page that has not
  clicked makes no session; a gated kind shows "Locked for now" until then.

## Switches: off by default, one at a time

- **Nothing is used until the player says so.** Spread, enclose and shield are switches, off at load. Every click
  carries spread and enclose, and the server spends a charge only when its switch is on. Shield is not sent: it changes
  what a click on the player's own tile does.
- **A switch goes off by itself when its pool runs out** (`switchesHeld`), so it never says a click does something it
  will not.
- **One bonus at a time, the bomb included.** A switch turned on turns the others off. Aiming a charge turns every
  switch off and puts the other aimed charges away. `globe.ts` holds the one copy of this state.
- **While spreads or enclosures are unlimited, that switch is the one at rest** (`restingSwitch`, spread first): on
  whenever no other switch is on and nothing is aimed. The player can still turn it off, and it stays off until they
  turn it on or the set changes. When the set stops, the switch goes off, so a click never spends a held charge by
  surprise.
- **Every kind can be disabled while the player holds it.** A rule change hides the slot and the corresponding
  coin offers, cancels an active aim or switch and stops automatic use of a sign-in refill. The held count stays
  intact and shows again when the kind returns.

## The inventory

- **The bar holds the kinds held, then All**: 2 on a phone held upright, 3 on a wider phone, 4 on a desktop. A kind
  past that room waits in the tray; All counts it and wears the state of one switched on or new, so nothing on goes
  unseen. The bar was chosen over a strip that scrolls sideways and over rows that wrap, on screenshots at 5, 8 and 11
  kinds, because the dock keeps its size whatever the number of kinds. An upright phone holds one kind fewer: in 38 px
  slots, the counts ran over each other.
- **All opens a tray that floats above the dock, and the dock keeps its height.** The tray was first a row inside the
  dock, and the desktop board's room shrank each time it opened; the owner turned that down.
- **The order is the order the kinds unlock**: the open kinds, then the gated ones by the level each opens at.
- **A kind is locked while the gates are on, it is not open, and its level is above the player's**: dimmed, with a
  padlock and its level in the gold chip the player's own level wears, so a player sees what to chase. The level was
  first in the count's grey pill, and went unread. **A charge held is never drawn locked**: it stays usable whatever the
  level.
- **A slot is a square with no word in it.** Its name and state are in its `aria-label`. A name under the icon widened
  its slot ("Encerclement"), and two state words side by side ran over each other in other languages.
- **A switched-on or aimed bonus has a gold plate and a check.** The check stays visible on hover and with motion
  reduced, so a player can distinguish an active bonus from a new one. When the slot is outside the bar, All shows
  the bonus icon beside the check and includes its name in the accessible label.
- **A stack shows a count only once a hand may hold more than one** (`stackCountOf`): while a hand holds one bomb at
  most, its slot shows none.
- **A slot speaks in a bubble, never a `title`.** Most players who came from TikTok play on a phone, where a `title`
  never shows, and they asked in the chat what enclose and shields do. The bubble says what a slot does on a hover, how
  to get one on a press of an empty slot, the level on a press of a locked one, and how to use it on the first
  `LEARNING_USES` presses.
- **A refill on a full bank sends nothing** and says "Full": it would be wasted.
- **Enclose's "Shape is not closed or is too big" is guessed on the page.** `Click` answers nothing about bonuses, and
  the server cannot tell an open shape from one too big either. The globe waits 1.5 s after an accepted click for the
  player's own `tilesEnclosed` at that tile, and says it when none came. Never while enclosures are unlimited: nearly
  every click would say it.
- **A reward into a full slot names the kind alone.** The kind is drawn whatever the hand holds, so a full slot beside
  empty ones is common. "Your inventory is already full" read as the whole inventory; the owner chose a top-up with no
  word.
- **The first box of each kind stays up until "Got it"**: the passing award lasts 2.9 s, and a tap anywhere closes it,
  which in a clicking game is before its line is read. What the player learned is kept in the browser.

## Bomb

- **A bomb is aimed or put away, never aimed on its own**, not even when it is caught. While aimed, a click claims no
  tile.
- **It drops on a press held still for 0.7 s, never on a click** (`HoldToDrop`). A click also ends every drag of the
  globe, and releasing a drag over the planet used to drop it. A press that moves more than 6 px is a drag, and one let
  go early is a change of mind. Mouse and touch share one flow.
- **The aim follows the sphere under the pointer, not the tile picker**, which finds nothing over water: a ring that
  followed it blinked. The page sends the point; land or sea is the server's call.
- **Rings are meshes with a ring shader, not tiles.** Drawn out of tile discs, they broke up over the sea and crawled as
  they moved.
- **The ground effects are in the tile shader**, from a few uniforms per blast: a blast costs a uniform write per frame
  and nothing per tile. Each blast slot owns its flash and debris, allocated once.
- **The effects are compiled and drawn once at load** (`renderer.compileAsync`, then `Blasts.prime` at zero opacity).
  Built at the first bomb, they froze the page for about 0.8 s, even on a fast laptop.
- **The clear waits for the explosion** (`IMPACT_DELAY`), so the ground goes when the bomb hits:
  - A tile update that comes while a clear waits wins its tile: it came after the blast on the wire. Flushing the whole
    clear early made craters appear before the explosion on a busy map.
  - `PlanetBackend` flushes its pending batch of updates before a blast, or a tile taken just before it would repaint
    the crater.
  - A hidden tab draws no frames, so there the clear is applied at once.
- **An off-screen blast's pointer carries a drawn burst, not a character**, as the box's carries a drawn question mark:
  a glyph is a different picture on every platform.
- **The page decides nothing about a wave.** Over the sea the aim shows the wave's reach; sea or land is the server's
  rule made again on the page (`aimedAtSea`). Each tile changes at its own arrival (`landingsOf`: `IMPACT_DELAY` plus its
  `afterMs`), and a tile update that comes first still wins its tile. The wave is drawn on the sea alone, so the land
  hides it.

## Shields

- **A tile's count is a tile value under the one version rule** (see [The counts are the server's](counts.md)). The
  server zeroes it on every change of owner, so nothing on the page ties a count to a flag. An update whose flag is
  unchanged changes the shields alone: it moves nothing on the board and plays no click glint.
- **While shield is on, a click on the flag's own tile sends `PlaceShield` and spends no click.** A full tile, or a
  capital whose shields are fixed, sends nothing and the slot says why. Any other tile gets an ordinary click.
- **A take is predicted only on a tile with no shield**, so a paint never has a count to drop. A click on a shielded tile
  paints nothing and plays the hit; the update brings the count.
- **The count is on the shield, not on a badge in its corner**: a badge leaves a digit a third of the tile, unreadable
  until about 40 px.
- **A shield is drawn in the tile shader and animates nothing**, so it costs no frame. It fades out under the painted
  flags from orbit.
- **The player's own hit and placement play at once, and their echo is skipped.**

## Fortify

- **`province_fortified` names the province; the page adds a shield to each tile of it the flag holds**: the server's
  rule, so no tile list travels. It flushes its pending tile updates first, so the shields go on the owners the server
  had.
- **It is the one value that comes as "one more"**, so it is taken at once only on a tile read at the stream's opening or
  after; any other waits for its next read.
- **The count is right at once; only the drawing waits** for the wave from the closing tile. The wave's constants in the
  shaders must match the TypeScript ones.
- **The pulse on the tiles a flag still misses is drawn at 20 frames a second, only while a pulsing province faces the
  camera**, and stops a minute after the last input (see [Drawing only when something
  changed](render-on-demand.md)).
- **A province absent from the board's province names is a country's whole main landmass**, and reads as the country.

## Virus

- **The globe refuses its own flag's tile, or a shielded one, before the call**, and the virus stays aimed after a
  refusal.
- **Its hint says what it does**: it takes a tile, then spreads on its own. "Tap an enemy tile with no shield" explained
  nothing, and a phone shows only that bubble.
- **A tile's infection is a tile value under the one version rule**: any change of owner cures it, as on the server.
- **An infected tile is drawn as the bonus's icon: its flag, at the size of every tile, in a membrane with pods past
  it.** A tile washed in purple that swelled was "pretty lame" (the owner), and a flag shrunk into a smaller body looked
  smaller than the other tiles. The sprite is 1.8 times the tile and drawn nearer the camera, so its pods lie over the
  tiles next to it. The pods' edges are hard: a soft edge would write depth where it hardly draws.
- **While any tile is infected, the loop keeps drawing**, until nobody touched the page for a minute: then the pods stop.
- **A spread and a cure are drawn as goo** (`@clickplanet/globe/virusSlime.ts`, which Country Clicker plays too).
- **The tiles turn when the goo lands, not when the event comes** (`SLIME_IMPACT`, 0.4 s): a tile that turned before its
  goo reached it read as the goo arriving late. A later change of a tile wins by its version. A hidden tab lands spreads
  at once, with no goo.
- **The goo's edge wobbles in lobes of no common count**, turned by each goo's seed: one count made every blob the same
  star. Its timeline is TypeScript, written into the quads' attributes, so tests pin it.

## Mine and trap

- **They stay aimed while one is held**, so several are laid together. **A tap on a tile of another flag, or of none, is
  a plain click**, as with shield on: it takes the tile, and the next tap lays.
- **The flag's mines and traps are read, never public.** `GetMap` carries none. The page reads `GetMines` and `GetTraps`
  as each stream opens and each time its flag changes, and forgets them all when it plays for another flag.
- **A mine or a trap is a tile value under the one version rule**, kept with the map version it is known at. A lay counts
  no version, so it is kept only while its tile has not changed since. Any change of its tile's owner takes it off, and
  so does a bomb's strike.
- **They are drawn still**: a mine can wait days, and a beat would keep the loop drawing all that time.
- **On a shielded tile they step down to the shield's tip** at half size, as the count fades in: in the middle they
  covered the count. A mine and a trap on one tile stand side by side.
- **No ghost on a mine or a trap** (see [Ghosts](ghosts.md)).
- **A mine's blast is drawn as a bomb's at its impact, with a sound of its own.** The bomb's whistle is the fall, and its
  boom would land 0.8 s after the blast.
- **A sprung trap is drawn in the DOM over the canvas**, so the globe's loop draws nothing for it.
- **The bank may read below zero, down to minus one bank**: the meter shows the debt, refuses every click and counts the
  wait to the first one it allows. A take with no answer of its own (a virus's tick, a mine's blast) comes with `yours`
  on the stream, and the page reads its bank again.

## Rally

- **A tap calls the rally on the point under the finger, not on a tile**, so a tap on the sea near a coast is a rally
  too, and the reach does not hold it.
- **The page turns each rally's time left into an end on its own clock** (`performance.now()`), so a phone's wrong date
  changes nothing.
- **A halo, never a line**: a soft light along the ring's edge, so every tile under it stays readable. Another flag's is
  fainter. One color for one concept: the flag says whose.
- **The halo's edge is a clock that moves in 360 steps**, a frame drawn at each: about one every half second of a
  3-minute rally.
- **The flag at its centre is a DOM pin, not a mesh**: seen from above, a pole on the globe would be a dot, and a waving
  cloth on the GPU would keep the loop drawing. A pin behind the globe peeks over its edge.
- **An arrow points at the newest ring of the page's flag only when its flag is not seen.**
- **The page counts a click inside a ring of its flag at the rally's cost** (`clickCostOf`) and checks the bank against
  it. The server's answer anchors the bank.
- **A cheaper click pops its price ("−0.5"), never a factor**: the click costs half, it is not doubled. **The bank shows
  tenths of a click**, so the half shows.

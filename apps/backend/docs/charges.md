# Charges

Every bonus is a charge that planet's wallet (`internal/planet/internal/charges/`) holds for an account until the player
spends it. This doc holds the wallet's decisions, then those of each kind. What grants a charge is the
[bonuses module](bonuses.md); the boxes are the [boxes module](boxes-module.md).

## The wallet

- **Every kind is a charge, kept until the player uses it. Nothing lapses and nothing is used on its own.** A timer
  rewarded speed, not planning: with a bank of clicks, a 10 s spread let a player dump the whole bank at seven tiles a
  click, and a bomb held 30 s was dropped on the first target in sight. A refill replaced `triple_clicks`, which
  multiplied the refill for two minutes: it was worth nothing on a full bank, and a different amount for every country's
  pace. A refill is the same good, clicks, at a moment the player chooses.
- **Only an account holds a charge.** The holder is the account the click token names, so a charge survives a closed
  tab, a new address and another device. A caller with no token holds nothing.
- **Every kind has a base size in the rule set** (`charges.<kind>.held`, or `charges.spread.clicks`).
  The seeded default starts with room for one bomb, one virus and 16 spread clicks. Operators can adjust each limit.
- **A grant never takes from a stack.** A stack above a smaller size is kept, and a grant adds none until it is under
  the size.
- **Nobody asks the wallet what a hand has room for.** A grant keeps what fits and says, for each kind it paid, how many
  it kept: 0 for a full stack. While the bonuses module asked for the room before each draw, a player who kept every
  other kind full was drawn the one kind left at every box, and farmed it.
- **A kind paid into a full stack is told with 0 kept**, so the page names the kind won and never says "inventory
  full".
- **Each grant has an id, so a grant told twice pays once.** A fill and a call with `lasting` (the sign-in refill)
  keep the id for good in `charge_grants`, in the grant's transaction. A call without it (a box's or an
  answer's, whose id is its token's) keeps it 10 minutes in memory: a token never outlives a restart, so no table
  grows. **A grant asked again answers what the first one kept**, so a caller that lost the answer learns the outcome.
  The coins' shop refunds by it.
- **A grant reaches the player on the planet stream it has open** (`charges_granted`: the hand after, and what the
  grant added), once committed. It reaches every stream whose token names the account, a guest's too. Delivery is at
  most once: the client reads the charges again when its stream comes back. `ClaimBox` and `AnswerQuiz` pay nothing,
  so the page shows their rewards from this event.
- **Only a grant pushes the charges.** Otherwise the client reads `GetCharges` at load and when its account changes,
  then follows its own calls. A charge spent in another tab shows until the next read. **`Click` answers nothing about
  charges**, so that a shadow-banned caller could not tell its clicks were dropped. A ban is told now
  ([A ban is told](antibot.md#a-ban-is-told)), so the answer could carry them.
- **No memory copy: every grant, spend and read goes to postgres**, one row per account in `planet.charges`, each change
  one transaction under an advisory lock on the account. So a spend is atomic: two tabs racing for the last charge get
  one, and the other `ErrNotHeld`. A failing database fails the call; a spread click then fails with its tile taken.
- **A return undoes a spend, reads no rule and has no cap**, since it grants nothing. A charge refused after the spend
  (a shield, a virus, a mine or a trap the map refused, a rally a second tab called first) comes back this way.
- **The common sizes and effects come from rules.** `GetChargeRules` answers every base size and switch of the set
  in force, so the page can show the whole table. The page reads this uncached GET at load and on each `rules_changed`.
- **Spread and enclose on one click are refused** (`clicks.ErrBonusesTogether`) before anything is written or spent:
  a spread's tiles and an enclosure's pocket would each take what the other decides.

## Permanent storage

- **Each account holds a storage level for every charge.** All nine start at level zero.
  The player can buy the next level with [coins](coins.md) when it is on sale. New slots start empty.
  Ordinary grants can fill the new space. Gaining a player level
  still fills only to the common base limit. Storage has no effect on a charge's strength or on the click bank.
- **The active rules determine the capacity.** Each field of `charges.<kind>.storage`
  holds that level's total increase in basis points. The stack holds `base + floor(base × bps / 10000)`.
  The calculation always starts from the active base, so level 2 at 10% gives 66 shields on 60 and 88 on 80.
  The three percentages must stay equal or increase. `GetChargeRules` sends the three resulting limits for each
  kind so the page can apply the level in `ChargesHeld` as soon as the rules or the account change.
- **Spread starts at 16 and its two shop upgrades bring it to 18 and 20.** Apart from spread and shields,
  each kind starts with one upgrade on sale. Rally goes from three to four held and still allows only one
  active rally per player. The migration computes each initial percentage from the configured default size, rounded
  up to give one extra slot. Subsequent base changes scale that benefit with the same percentage.
- **Each battle inherits or overrides each percentage.** URF's initial overrides are zero to keep a larger
  spread pool from amplifying the gap between players. Every account gets the same storage ceiling there.
  Any stock over a lower ceiling remains spendable. No new charges fit until the player goes below that ceiling.
  A rule or board switch leaves purchased levels intact. They survive spending the last charge too. The final
  `PlayerForgotten` event erases the entire hand.
- **The holder lock and the grant ID protect separate cases.** A retry of the same lasting grant receives its
  original result. A new request for an out-of-order level, a disabled or unlimited kind, or a level that adds no
  whole slot under the rules at delivery keeps zero and is fully refunded. A successful grant reports the target
  level and pushes the updated hand without a charge reward.

## A rule set that turns a kind off or makes it free

Every charge has a `charges.<kind>.off` switch. Enclosures and spreads also have
`charges.<kind>.unlimited`. Each applies on any map.

- **Off: a grant keeps none, and what is held is kept** for when the set stops. A box's, a quiz's, a level's fill and
  the operator's grant alike.
- **Off: a click is never refused for it.** A click sent with spread or enclose on takes its tile alone and spends
  nothing, so an old tab still plays. For other kinds, the wallet checks the switch under the holder lock before
  spending. A disabled charge stays held even when a player uses a tab that has yet to receive the new rules.
- **Switching a charge off stops new uses.** It leaves shields, viruses, mines, traps and ongoing rallies on the map.
  Fortification can still add shields. Set the rally cost to 1 to suspend discounts inside existing rings.
- **Unlimited: the switch stays the player's.** The server reads `ClickRequest.spread` or `enclose`, and the page turns
  it on by default while the rule plays. A click spends no charge, a guest's too, and the charges held are not touched.
- **`off` and `unlimited` both on is refused** when the set is saved.
- **The bonuses' set of the same name must weigh 0 a kind its planet set turns off or makes unlimited**, or a box drawn
  that kind pays nothing. The bonuses module cannot see planet's switches, so the operator keeps the two sets in step.

## Fighting the world Void

On the [live world](void.md#binding-the-world-adapter), a charge can affect the invading tissue while the
original flag and holder remain underneath. The opening wave and a paused invasion reject damage.
Ordinary strikes, spreads, explosions and viruses hit exposed cells. A closed ring also reaches the
buried cells inside it. A liberated tile immediately returns to its former state. One paid click
counts once towards the Void's activity, regardless of secondary hits. During [contraction](void.md#eruption-and-safeguards),
mature hearts spend connected outer shields to replenish their own energy. The affected tiles take fewer
hits to clear. The shields and the flag on the land underneath stay intact.

| Bonus | Effect on the live map |
| --- | --- |
| Spread | Aim on land or exposed tissue. Each exposed neighbour in reach takes one hit. A protected cell stays intact. A neighbour that was covered before the click cannot become a conquest during that spread. The rest of the disc follows normal PvP rules. |
| Enclose | Close a continuous ring of visible tiles under one flag. Each Void tile inside takes one hit, even buried tissue and sealed hearts. A heart loses one energy and dies immediately at zero. A ring containing only paused or erupting tissue costs nothing. |
| Bomb | A blast deals one hit per exposed tile. A tsunami spends water against ordinary tissue shields and hits, or against the exposed heart’s remaining energy. Sealed tissue blocks the wave. |
| Virus | Aim at an exposed, uninfected cell, even above your own flag. Each seed attacks one available exposed neighbour per tick, or bites its own cell again. The usual dose limit and interval apply. Pausing suspends the seeds. Liberation cures them. A land virus can hit adjacent exposed tissue without starting a seed on it. |
| Rally | The rally discount applies to a direct strike just as it does to a land click. |
| Refill | Restores the same click bank, including fractional debits. |
| Shield | Place on your land. A combat advance consumes one shield and fails. A second attempt on that beat cannot strip another shield. |
| Mine | A combat advance after shields are gone triggers the mine. Its explosion damages exposed tissue in range and applies the ordinary mine rules on clear land. |
| Trap | The advance fails and the attacking heart loses up to the configured amount of energy. Losing the last point kills it. No human pays for the Void's step. |

A covered cell cannot receive a new shield, mine or trap. An armed or shielded site is skipped during the
initial eruption. Afterwards those defences work on contact, including at a sea landing. Their removal
travels with the map version even when the owner stays the same.

## Spread

- **The server picks the tiles, off its own map.** A client that named the tiles could name any tiles it liked.
- **A spread takes every tile within `charges.spread.rings` steps of the tile clicked, by a walk over the map's
  neighbours** (`clicks.Disc`), not by an angle as a bomb. So a spread never jumps a strait.
- **A spread click is spent only once the rule accepted the click.** The spread sits inside the ban, the reach and the
  throttle, so a refused click spends nothing. It is one click to the throttle and the metrics, whatever its size. Its
  tiles are not reported to the antibot jury: only the tile clicked is a click the caller made.
- **The reach checks the tile clicked alone.** For a day a spreading click was in reach when any tile of its disc was;
  the owner found it confusing and took it back.
- **Each tile meets its shields, exactly as a click on it would.** A bonus is never a way around the rule. **Accepted
  side effect**: with 2 rings or more, a shielded tile of the first ring keeps its flag and a tile behind it is still
  taken, an island of the flag joined to nothing.
- **Each tile of a spread is its own `tile_update`**, and one `tiles_spread` notice lets pages animate it. One stream
  message per spread, as for an enclosure, would cut the frames by up to 19 if it ever counts.

## Enclose

- **It looks for a small inside, never for the outline.** On a sphere every loop cuts the planet in two, and both halves
  are inside it. So after an accepted click, a flood runs from each neighbour of the tile clicked over tiles that are
  not the caller's. A flood that ends before `charges.enclose.maxTiles` found a pocket; one that passes it is open
  ground. The limit is also what tells closed from open: there is no second rule.
- **A pocket is walled by the caller's tiles alone.** A flood that reaches a tile with fewer than six neighbours (a
  coast, a lake's shore, a lattice corner) is open. So ringing a country means holding its coasts and lakes too.
- **A shape too big takes nothing.** Taking part of it would mean choosing which part, and there is no good answer.
- **Only a click that takes a tile closes a shape**, read from the claim's outcome after the write. A click on a tile
  already held, or one a shield stopped, closes nothing. Liberating the final wall tile also closes a ring if
  the flag it reveals is the caller's. A covered tile never forms a wall, even above the caller's own flag.
  The size limit counts land and Void together. The same charge claims the clear interior and deals one hit
  to every enclosed Void tile. The damage never takes the underlying flags. A pocket of tissue alone sends
  its damage in a Void update and its wall with an empty fill in the enclosure event.
- **A charge is spent only by a click that closed a pocket.** **One click that closes several shapes fills them all
  for one charge** (the owner: that is skill); each shape is held to `maxTiles` on its own.
- **Why 25 tiles**: the wall around a 25-tile pocket costs about 20 clicks, so the reward matches the planning.
- **The search holds no lock across the map.** A tile can change under it; the worst that does is fill a pocket that
  opened a moment ago.
- **A capital inside a pocket knocks its flag out once the whole pocket is written**, so the clear never takes a tile
  the same pocket takes after it.
- **An enclosure is one `tiles_enclosed` event at one map version, and no `tile_update`.** The storage claims every
  tile under one hold of the tiles lock. A pocket of any size then takes one slot in each stream's buffer (1,024): as one
  update a tile, a pocket of more than about 1,000 tiles would cut every stream at once.
- **A ledger event of many takes is one fact to the other modules, cut in parts of 4,096 tiles.** One `TileTaken` a
  tile once lost takes silently: every `XADD` trims a stream to `redis.maxLen` whether its groups read the entries or
  not, so giant pockets dropped the oldest takes before the slowest group read them. The subscribers read in batches
  (see [The composite layer](composite-layer.md#telling-other-modules-what-happened)).
- **To measure giant pockets again**: `CP_GIANT=1 CP_GIANT_DUMP=<dir> go test -tags testing
  ./internal/planet/internal/clicks/usecases/click_usecase/enclose_click/ -run TestGiantEnclosures -v` closes Russia,
  Africa and Afro-Eurasia in process and writes their rings; `CP_GIANT_SCENARIOS=<dir> go test -tags testing ./e2e/ -run
  TestGiantEnclosuresOnTheWholeStack -v` plays them on the whole stack (Docker, about 8 minutes).

## Bomb

- **The client names a point, never a tile.** The sea has no tiles, and whether an aim is on land is the server's call:
  past one tile spacing from the nearest tile, it is the sea. A bad aim far from any coast costs the bomb.
- **The blast is a true circle by arc (`Geography.Within`), not a walk over neighbours (`Disc`).** Rings of neighbours
  make a hexagon, which showed in production as a hexagonal crater inside a round ring. And a walk stops at water, so an
  island just offshore survived a bomb that covered it.
- **The radius is `charges.bomb.rings` times the tile spacing measured at boot**, not a number in the config that could
  drift from the map. The page gets the same radius, so the ring it draws is the clear.
- **A bomb meets a shielded tile as a click does**: one shield off, the flag kept. **It takes off every mine and trap
  it hits, with no blast and no spring**: the bomb is their counter. It takes no tile for the bomber, so it never knocks
  a flag out.
- **The drop checks the flag, the aim and the ban before it spends the bomb**, so a bad request costs none. It is not
  throttled: holding a bomb the server granted is the gate.
- **The blast is one event on the tile feed's own channel**, not one `TileUpdate` a tile and not a notice:
  - *Order.* Two channels have no order between them. A tile retaken just after the blast could reach a client before
    it and be blanked, with nothing to repair it until a reload.
  - *Timing.* The client holds the clear until its drawn bomb hits the ground, which needs the whole clear in one
    message. Some 200 updates in a burst would also overflow a slow subscriber's buffer.

### A bomb at sea raises a wave

- **`charges.bomb.tsunami.off` turns waves off**; a bomb at sea then splashes: spent, nothing cleared, and tile 0 told
  so every screen draws a splash. So does a bomb with no coast in reach.
- **The water fills only the sea joined to the point, within `charges.bomb.tsunami.rings`.** It never crosses land: a
  coast behind a cape stays dry, and a bomb in a lake floods that lake's shores alone.
- **Shields are dams.** Each shield the water meets takes power and breaks. Enough shields stop the water, and the tile
  keeps its flag even with 0 shields left.
- **A wave is capped at `charges.bomb.tsunami.bombs` bombs' work**: each tile flooded and each shield struck counts
  one, a tile nobody held too.
- **The flood reads the shields, so it runs under the tiles lock** in the storage's `Clear`. The rule is pure
  (`clicks.Wave.Flood`).
- **The board walks the sea on its lattice and keeps no table of the sea's points**, only each tile's lattice point (4
  bytes a tile).
- **A wave strikes as many charges on one tile as its water broke there**, and the ledger tells one strike for each, so
  a revert and the history count every one.

### The fish a bomb at sea fries

- **Only the blast's circle counts, never the wave's** (the owner: a tsunami frying fish makes no sense). A bomb on land
  fries none.
- **The biomass data is FishMIP (ISIMIP2a) under CC BY 4.0, which asks for this credit**: _FishMIP / ISIMIP2a,
  macroecological model (Cefas), CC BY 4.0_. The page credits no data source yet: an open point.
- **`make fish` downloads the data, and `cmd/fish` writes the grid planet embeds.** The model leaves out its land cells.
  Each takes the value of the nearest cell it holds, because a coast's sea points, where waves hit, often fall in one.

## Shields

- **Each shield takes one foreign click.** A strike is an accepted click: it spends from both buckets, sets the pace and
  is reported to the antibot jury.
- **A tile's shields are part of the tile**: owner, shields and holder are one value under one lock
  ([A claim is one lock](tile-claim.md)). **Every change of owner sets them to 0** (a click, a spread, an enclosure, a
  bomb, a revert), so no shield ever stands for a flag that lost the tile.
- **`clicks.Claiming` is the one way a player's take reaches a tile**: under one lock it reads the tile, applies the rule
  and writes. So a placement cannot land between the read and the write.
- **A shielded click writes no owner and records no take.** Its `TileUpdate` keeps the owner and brings the new count.
- **Shields ride the map's own channel.** Every `TileUpdate` carries the tile's shields after it, and every `GetMap`
  batch the shielded tiles, so the client needs no read of its own and gets them in order.
- **The click's outcome never reaches the wire.** The client predicts it from the shields it holds.
- **A placement refused after the spend gives the shield back** ([A shield's way from the hand to the
  tile](placements.md)).
- **A tile above a smaller per-tile cap keeps its shields**, and takes none until it is under it.
- **A switch of the world's board keeps the shields' total.** Each old tile's shields are split evenly over its new
  tiles, so the switch creates no protection. Only an old coast tile the new board draws as sea loses its shields.

## Fortify

- **A take that makes a province whole for its flag gives every tile of it a shield. The same flag never fortifies a
  province twice in a row**: another flag must take all of it first. That is the whole defence against retaking the
  last tile for a free refill, and it costs no timer.
- **Fortify plays on provinces, not landmasses** ([Provinces](../../../docs/provinces.md)): on `earth-2` the lower 48
  states are ~54,000 tiles, and nobody held all of that. A board with no provinces file fortifies nothing.
- **The lock lives with the tiles and is checked under the take's lock**, so two takes racing for the last tile fortify
  once.
- **Only a player's take fortifies.** A revert or the boot that finds a province whole locks it to its holder with no
  shield, so the launch and an operator can never hand out a free fortify. A switch of the world's board drops every
  lock and settles each new province the same way.
- **The locks are written by the flush that writes the tiles**, so a lock and its shields are never saved apart. A lock
  is keyed by the provinces file: another cut numbers its provinces again, and the boot settles the provinces it finds no
  lock for.
- **`province_fortified` names the province, not its tiles.** The client adds the shields to each tile the flag holds,
  as the server did, rather than read a list of 20,000 tiles.
- **A ledger `fortify` event from before 2026-11-18 names a landmass and no province**: every reader must take both.

## Virus, mine and trap: charges kept on the map

- **They are map state, in the tile storage beside the board**: a virus spreads, and a mine or a trap waits, only on the
  map it was used on. The rules are pure, in `clicks`. The storage applies one rule of the tile: **every change of owner
  cures a virus and takes a mine or a trap off** (`putLocked`), so a cure needs no event.
- **They are flushed with the tiles, in the same transaction**, so a hard kill loses at most the last second of both,
  and they never disagree. A charge spent in the second before a hard kill is lost, as a bomb dropped then: the hand is
  postgres, the map is memory.
- **A use checks the tile again under the tiles lock, after the spend**; a refusal there gives the charge back.
- **A lay changes no tile**, so it counts no map version, and no map stream hears it.
- **An arena opens with none, and the world's come back with the world's map.** A reset wipes them. A remap and a
  switch of board end every virus (it lasts minutes) and move each mine and trap to its tile's new tile (they may wait
  days), losing those whose tile the new map lost.
- **Only the flag's players see its mines and traps.** Nothing public carries one before it goes off: `GetMap` holds
  none. `GetMines` and `GetTraps` answer the caller's flag's, and `mine_laid` and `trap_laid` reach only that flag's
  streams. Every pledge moves every stream of the account to its new flag.
- **A take with no request (a virus's tick, a mine's blast) is made for the player kept with the charge**: its account,
  its scope and whether it was signed in.
- **A deleted account's mines and traps leave the map with no effect**: a blast is recorded under its player's account,
  and a purged one has none. **A banned player's virus, mines and traps go on.**
- **The antibot does not hear their takes**: they are not the caller's clicks.
- **A virus's and a mine's takes have a ledger kind of their own, and reach `TilesTaken`.** They take tiles for the flag
  with a charge the player spent, as a spread does. Every reader reads takes through `Event.Replay`, so a kind that took
  tiles and told no `TilesTaken` would break the parity of progression, scoring and the readers with the ledger. **Side
  effect**: a take on a day the player did not click counts a day played, and a mine that waited may keep a streak a
  day or two.
- **A trap and a rally have no ledger kind.** They change no tile. The takes around them are already in the ledger as a
  click, a spread, an enclosure, a virus or a mine.

## Virus

- **Every infection counts toward the cap, a shield struck too** (`charges.virus.infections`), so a virus always ends,
  against shields too.
- **It spreads into blank tiles and every other flag, never its own.** The first rule, the flag it hit alone, stopped a
  virus at the first border. It walks the map's neighbours, so it never crosses water.
- **Its values are read at each tick**, so a smaller cap stops a live virus at its next tick.
- **None spreads while the map is frozen**; it spreads at the first second after.
- **One `virus_spread` event per use or tick, and no `tile_update` for its tiles.** Its fortifies and knock-outs follow
  as events of their own. `GetMap` lists the infected tiles, so a page loaded mid-virus draws them.

## Mine

- **Every take by another flag sets a mine off**: a click, a spread's tile, an enclosure, a virus, another mine's blast.
  **Any other change of owner takes it off with no blast**: a bomb, a knock-out's clear, an operator's revert. A mine
  never expires.
- **Every mine a blast reaches goes off, whatever its flag**, each for its own flag, in the order the blasts reach them.
- **The enemy's take counts.** The click took the tile and paid, so the ledger keeps it as a take, and the mine's event
  takes it back. The page sees its click land, then the blast, so a click never looks refused.
- **The take trips the mine inside the claim, and a runner explodes it under the next hold of the lock.** So the
  claim's own change and its events go out as before. A write that slips between the two is read by the blast as it
  is. The map's freeze does not hold the explosion back: the take that set it off was played before.
- **No mine on a capital while the knock-out plays**: the take would clear the flag's land, the mine with it, before
  the mine went off.
- **The fortifies wait for the last blast.** Two flags' mines can go off in one explosion. A fortify between their
  blasts would raise a shield the second blast then struck, while every stream hears the fortify after the whole
  explosion and would raise it again.
- **A mine of a flag knocked out goes with its land**, the ones set off and waiting too, so no land of a flag out comes
  back.
- **A failure stops the explosion**: what it wrote is kept and told, the mine that failed is lost, and the others go off
  at the next second.

## Trap

- **A trap takes clicks, not land**: the player whose take sprang it loses `charges.trap.clicks` from its bank, and keeps
  the tile.
- **The clicks go to nobody.** Given to the trap's player, they would let a second account on another flag feed a bank.
- **The bank may go below 0, down to minus one bank** (`cpratelimit.Limiter.Drain`). Players at war spend each click as
  it refills, so their bank sits near 0: a floor at 0 would take almost nothing. See [Rate
  limiting](rate-limiting.md#a-trap-leaves-a-debt).
- **A guest also pays from its network's guest bank**, or a new private tab would escape the debt. The network's bank
  that every account behind it shares stays as it is.
- **A tile holds one trap and one mine at most**: an enemy's take springs the trap and sets the mine off.
- **A trap goes on a capital, while the knock-out plays too.** It springs inside the take's own claim, before the
  knock-out, so the mine's reason does not hold.
- **The trap leaves the map and the bank pays under the same hold of the tiles lock**, in the claim.
- **A click that springs a trap answers with its bank read again after it**, so the page shows the debt at once. A take
  with no request has no answer: the taker's streams hear `trap_sprung` with `yours`, and the page reads its bank again.
- **A bank's debt is lost on a restart**, as every bank: the limiter is memory. `log_snare`'s line is the only record of
  a spring.

## Rally

- **A rally is a point and a time, never a tile**: every tile whose centre is within `charges.rally.rings` spacings of
  the point, by arc. The area counts, and no tile at its centre gets more than the others. So a ring covers an island
  offshore, a ring on the sea near a coast is a ring, and the reach does not hold a call.
- **A cheaper click, not a faster refill.** The design doubled the bank's pace inside the ring. A pace is set by each
  take and lasts until the next ([Rate limiting](rate-limiting.md)), so a player whose last click was inside would
  refill twice as fast after the ring ended. A click inside costs `charges.rally.cost` instead, from every bucket the
  click spends from, so the effect is exactly the ring and its time.
- **Rings of one flag that overlap cost no less**: half a click, never a quarter. A flag's clicks get only its own
  rings.
- **A ring changes the price of a click, never what the click does**: shields, capitals and the reach still hold.
- **A player has one rally on at a time**, kept as the account's last rally under a lock on the account, so a second
  tab's call is refused and its rally given back.
- **A ring keeps the radius and the end it was called with, and belongs to the flag it was called for.** The cost is read
  at each click.
- **A failed read of the rallies costs a whole click**: postgres down takes the discount away, never a click.
- **The antibot reads a click inside a ring at the tempo its cost makes**, so a player clicking twice as fast inside
  reads as at its bank's pace.
- **Every player sees every ring**, on every stream and in `GetRallies`. `GetRallies` is not `NO_SIDE_EFFECTS`: the time
  left changes at each read, and a cached answer lies.
- **A rally is a row in postgres, not map state**: a restart loses nothing, and a ring lasts through an arena, a reset
  and a remap until its end. A freeze refuses a call.
- **The chat's line comes through planet's facts log, which is at most once**: a restart in the tenth of a second before
  its relay loses the line, never the rally.
- **`charges.rally.off` is for small boards.** A ring is `rings` × the spacing of the board in play, so a ring the size
  of France on `earth-2` would be about 2,860 km across on `siege-1`.

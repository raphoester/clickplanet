# Matches

A match is a few nations of a few seats on one board, for a few minutes; the numbers are the [rules](rules.md). Every
room is public: guests share it, and bots fill the seats left. **Much of a match is ClickPlanet's code and rules,
copied** (the limiter, the reach and its bridges, the shields, the knock-out, the cut-off, the charges, the stream's
feed): a rule marked "ClickPlanet's" is one.

## The room

- **A new room opens with the last valid rules the server read** (`postgres_rules_store.Remembered`). The row is edited
  by hand, with no call that says so, so `Play` reads it at most every 5 s. A row that does not read or is not playable
  (a typo) is logged at Error and changes nothing: before, every `Play` answered `Internal`. With no valid rules read at
  the boot, the boot fails.
- **`Play` picks the room; it never asks the caller to change flag.** A room counting down with a seat for the flag:
  near the flag first ([near](#near)), then the most guests, then the one that starts first. A far room still beats a
  new one. It never routes to a room whose owner stopped its countdown: such a room is reached from the list or a link
  alone.
- **A full flag is `ResourceExhausted` with a `FullRefusal`**, so the page tells it from a rate limit, which carries no
  detail. **Nobody joins a match that plays.**
- **A guest is in one room at a time.** A join elsewhere leaves the room it waits in; one who plays elsewhere gets that
  match back.
- **The countdown starts with the room's first guest and never resets** when others join. When guests hold every seat,
  the match starts at once.
- **`LeaveRoom` follows the room's phase** (`leaveAt`):
  - A room that waits: the seat goes, the crown passes, and a room its last guest leaves goes without playing.
  - A match that plays where the caller's nation is out, or a match that ended: the caller walks out of the room's
    guests alone. Its seat stays in the match, so the result keeps its line for the others. A room left with no guest
    goes at once, its match unfinished: the bots play for nobody.
  - A match that plays where the caller's nation lives: `FailedPrecondition`.
- **A flag has a seat only where its nation has room**: a guest sits in its flag's nation while it has a free seat. A
  flag with no nation yet gets one while the room has a nation free, when its capital is not another nation's nor
  touching one. Otherwise the flag has no seat in that room.

## Near

**The nations of a room are near each other, so they meet in the first minutes.** Two capitals are near when the great
circle between them is `near_km` or less. At the start, the bots' nations are drawn from the flags near a guest's
nation first, at random; when they run out (an island, a far country), the nearest of the rest. `Play` sends a newcomer
to a room near its flag before a room with more guests. A room keeps the `near_km` and `capitals_apart` it opened with.

## Capitals apart

**A nation the draw adds has its capital `capitals_apart` steps (6) or more from every other capital.** A step is a
take's: a neighbour or a bridge's other end. Measured on `d100` with 3 bot nations: an enemy touched the guest's capital
within 10 s in 96% of rooms where the nearest enemy capital was 2 or 3 steps away, 26% at 7 to 10, none at 16 or more.
A guest who starts there keeps 1 tile: every take is retaken at once.

- **It is a filter before the ranking**: the flags too close are skipped, then [the fair draw](#the-fair-draw) and
  [near](#near) choose among the rest.
- **A guest is never refused**: it chose its flag, so its capital only must not touch another's, and two guests'
  capitals can be closer than 6. The draw keeps each bot nation 6 steps from all of them.
- **The match always starts**: when no flag is that far, the draw looks a step nearer, down to 2.
- **The cost is near**: 6 steps between each nation makes the line of bot nations longer than `near_km`, so in about two
  rooms of three a bot's nation is out of near of the guest's.
- **Tried and dropped**: coming a step nearer whenever 6 steps sends the draw out of near left the guest's nearest enemy
  under 6 steps in a quarter of the rooms.

## The fair draw

**A guest's nation never starts between its enemies when the board has a better draw.** In a playtest France started
between Andorra, Ireland and Germany, was attacked on every side and knocked out at once.

- **A front**: two nations have one when no third nation's capital is nearer the middle point between their capitals
  (`ground.Fronts`, on the great circles; land, sea and bridges are not read).
- **The draw** (`pickNations`, `fairest`): each bot nation in turn is the flag that leaves the guests' nations the
  fewest fronts, the most surrounded guest compared first. Among flags as fair, [near](#near)'s order chooses, so the
  draw stays random and near. A guest's flag fixes its seat: the draw moves only the bots.
- **One guest nation has one front on every board, from every flag** (`fair_test.go`). With several, the draw puts a bot
  between two guests when one fits; with none between (New Zealand and Australia), one guest has two fronts.
- **No rule, no knob, no wire**: only the flags of the bots' nations change. Measured over 200 matches of bots: the
  flag's nation went from the first out in 35% of matches to 11%.

## Clicks

- **The refusals carry ClickPlanet's details, copied** (`HeldRefusal`, `ReachRefusal`, `ClickBudget`): the page tells
  the `FailedPrecondition`s and the `ResourceExhausted`s apart by them.
- **The reach is checked before the cost**: a click refused as held or out of reach spends nothing.
- **Bridges are ClickPlanet's reach**: a bridge's two ends touch.

### The click quota

**A click costs clicks, as on ClickPlanet**: each seat holds a stock that refills, and a click with too few left is
refused and spends nothing. With free clicks a match was a race of click speed, and the fronts froze: 40 tiles changed
hands for each one a front moved. The values and why they were chosen are in [rules](rules.md#the-click-quota).

- **The limiter is ClickPlanet's `cpratelimit`, copied, on the match's own clock**, so a paused match refills nothing.
- **The refill is the nation's**, split evenly between its seats, so four bots refill no faster than one guest alone.
  The split is fixed at the start: a seat kicked or out later takes its share with it.
- **A click on another nation's tile costs more** (`enemy_click_cost`), a shield struck there too. A spread or an
  enclosure is one click; a bomb, a virus, a shield and a refill spend none.
- **The wire is ClickPlanet's `ClickBudget`**, after each click, in the refusal and in the state, and the state tells
  `enemy_click_cost`, so the page refuses a click it knows the seat cannot pay without a call.

## War

- **Any change of owner zeroes a tile's shields** (ClickPlanet's rule), a knock-out's and a cut-off's included.
- **The knock-out**: a take of a nation's capital knocks it out at once. Its other land goes blank (ClickPlanet's rule)
  or to the taker's nation, the room's `knock_out` rule. A bomb never knocks out. The stream tells one `KnockedOut` at
  its own version, after the change that took the capital.
- **The cut-off: a nation holds only the land linked to its capital through its own tiles**, next to each other or
  across a bridge, as a take walks. A change that cuts land off blanks it in the same change, at its version. Every
  change can cut: a click, a charge, a bomb (the bomber's own land too), a knock-out's hand-over.
  - **The change's own event tells the cut tiles** (`cut`): a separate event would not do, since the page skips an
    event at a version it already counts.
  - **The capital is the root, even blank**: a bomb that blanks a capital wipes its nation out.
  - **The order**: the cut runs once the whole change is written, before the knock-outs, and skips a nation a knock-out
    takes out.
  - **The cost**: it walks only a nation that lost a tile that could cut (its capital, or a tile with two or more of the
    nation's tiles around it), with marks and a queue kept between walks. On the largest board, a nation that holds
    every tile walks in 0.33 ms with no allocation, under the room's lock.
  - **Known gap**: only the nations that lost a tile are walked, as on ClickPlanet. A spread of 2 or 3 rings that
    strikes a shielded capital may take tiles past it that link to the spreader only through that capital; they stay.
    The default of 1 ring never does it.
- **A nation with no tile left is out**, at once. Its players stay to watch and chat, and are refused clicks and
  charges. Its bots stop.
- **When one nation is left, or none, the match ends at once.**

## Loot

ClickPlanet's six charges, won from boxes on the map. **Every distance is in tiles or lattice steps, never km**, so a
knob means the same on every board.

- **A box never drops on a capital or next to one**, so it never hides a capital's shields.
- **The match keeps the occupied box tiles in tile order.** A drop, an opening or a restore invalidates the bots'
  distances to the nearest box. The next bot walks four steps from all boxes together, across bridges too. Every bot
  can reuse that table until a box changes, since ownership and shields do not affect those distances. Opening a box
  on home land leaves the map version unchanged, so the version alone cannot tell when to rebuild the table.
- **A seat's own click on a box on its own land opens it**, takes nothing and counts no version: the page sends a tap on
  a box as a click on its tile. The bots never click their own land, so they leave those boxes to the guests.
- **A full stack keeps 0, and the loot is told all the same** (ClickPlanet's).
- **A refill fills the caller's seat alone, never its nation's.** A full stock is refused before the charge is looked
  at, so it spends nothing.
- **An enclosure spends a charge only when it filled a pocket.**
- **The bomb's blast is a circle, ClickPlanet's** (`ground.Within`): every tile within `(bomb_rings + 0.5)` mean
  spacings of the tile hit, across water too. The state tells that radius, so the ring the page draws is what the server
  clears and what the bots score. Before, the blast was rings of neighbours: a hexagon inside the round ring, and an
  island just offshore survived a bomb whose ring covered it. A spread and a virus still walk the rings.
- **The board keeps each circle once asked** (`Ground.circles`): a circle scans every tile, and a bot that holds a bomb
  scores one on each enemy tile in range, every turn.
- **A capital starts above the shield cap** and takes no placed shield until clicks bring it under.
- **A charge's refusal follows ClickPlanet's order**: the tile or the stock first, then the stack.

## Bots

**A bot spends from the click quota as a guest does**, so the difficulties differ by how well they spend, not by how
fast they click. Each has a turn every `rules.BotTurn`, give or take 40%; one with no click and no free charge skips
it. On its turn it scores every move it may make by its difficulty's plan, and makes the best one its thrift lets it
pay (`plans.go`).

- **Every bot of a nation goes for the same target**, the rival whose capital costs least, kept while no other costs
  less by more than `stick`.
- **The thrift**: easy does not count its clicks. Normal and hard keep the stock full, and push on enemy land only when
  the nation's bots together hold what the target's capital costs. A move worth `urgent` points a click never waits: a
  capital to defend, a cut.
- **The arena tests run 200 seeded matches, in CI** (`arena_test.go`): hard must win 65% of its duels against normal.
  With 50 matches, a 70% bot fell under a 35-win bar by chance.
- **Tried and dropped**: a rule that takes back the enemy tiles next to a joint (a tile whose loss cuts land off) lost
  to no rule at every weight, since a retake trades a click for a click. Shields on the joints do the job.
- **One goroutine ticks all rooms every 100 ms.** The room lock lets each bot borrow the same buffers for its turn.
  One pass finds the nation's land and the tiles it can take. The bomb search and shield scores reuse that land.
  The order matters for seeded ties. Land stays in board order, with neutral targets scored before enemy targets
  and each group in discovery order. `BenchmarkABotsTurn` measures a turn on the smallest and largest boards.

## The end

At the match's end the nation with the most tiles wins, a tie to the lower index, unless one nation was left standing
before. **The result carries its own names and flags**: the room's next match may already count down when it is read.

## The rematch

**A rematch is the room's next match**: the same room id and link, the same rules, a fresh map. The first press opens
the lobby, whose countdown never resets; it is a room like any other, which `Play`, the list and the link fill. **A
match's id is the room's id plus its own**, so the [funnel](funnel.md) counts each match's steps apart.

## The result's lifetime

**A result stays while a page listens to its room, and two minutes after the last one leaves** (`linger`), so a page
that reconnects finds it. While a rematch lobby counts down, the result stays beside it. A result whose last guest left
by `LeaveRoom` goes at once. The cap on rooms (`max_rooms`) counts only the rooms waiting or playing.

## The owner and the kick

- **A room's owner is its first arrival still in it**, then the next oldest guest. A guest who left comes back last.
- **A kicked guest never comes back to that room**: no join, no rematch, no routing, no chat. In a match that plays its
  seat stays idle, and its bots never take over. Nothing follows it to another room.
- **The guests survive a restart** (`matches.room_guests`, with their order and kicks). A room kept with none: the boot
  reads its seats in their order.

## The owner's controls

- **A stopped countdown keeps the room out of `Play`'s routing**; the list and the link still reach it.
- **`StartNow` may start with fewer nations and seats than the rules**: a nation no seat holds does not play. Fewer than
  two nations is refused.
- **`ChangeSettings` never unseats a guest**: settings that would leave a seated guest without a seat are refused, and
  nothing changes.
- **`Offer.Allows` is the one check of what a room may play.** Every option is free now; a paid option would make the
  offer per room there.
- **The settings live in the room's rules**, kept in its row: a restart and a rematch keep them.

## Map sizes

**Each size plays its own board** (`rules.Size.Board`; see [the boards](../../countryclicker-frontend/docs/board.md)).
The boot loads all five. `Play` opens its rooms on medium alone, but sends newcomers into an open room of any size.

- **A size changes in the lobby alone**: each nation is seated again on its flag's capital there. A flag with no
  capital on the new board, or a capital that touches another's, refuses the change.
- **A capital's shields count tiles, so the board computes them** (`ground.CapitalShields`): Capital Siege's 50 on
  `siege-1` scaled by the tile count, 14 on `d150` to 50 on `d79`.
- **The loot's knobs stay the same on every board** (the owner's call), so a blast covers less ground on a huge map.
  `near_km` is a distance, not a count, so it does not scale either.

## The stream

- **The state goes first, then the result if there is one, then each change.** A guest's new name reaches its seat in
  a room still counting down; a seat that plays keeps its name.
- **A listener 512 events behind is closed, not skipped** (copied from ClickPlanet's feed): its page reconnects and
  reads the state again.
- **Every event counts one** (`MatchEvent.seq`), whatever its kind, stamped under the room's lock. The map's `version`
  counts only the map's changes, so a page could not tell it held every event. A heartbeat carries the count of the last
  event sent. No epoch is needed: a restart cuts every stream, and each opens again with a state.
- **The time left is the server's** (`time_left` on the state and the heartbeat): a phone whose clock is wrong shows a
  wrong timer from `ends_at`.

## A deploy pauses a match

**The rooms play in the process's memory, kept in postgres every 2 s and once more at the stop.** ClickPlanet's map
pattern, copied: the pool closes only after the last keep (`cppg.CloseAfter`), since closers run before the runners
stop.

- **The keeps and the ticks run on two goroutines**: a keep waits for postgres up to 10 s, and on the tick's goroutine
  it stopped every room's bots, countdowns and ends for as long. At the stop the ticks end first, then the last keep
  runs. One keep at a time; a keep reads each room under its lock and writes with none held.
- **A keep writes only the tiles changed since the last one**; a failed keep's are written by the next. The rest of a
  room is written whole.
- **The clock pauses**: a room keeps the time it had left, not a deadline. At the boot every room resumes from the
  moment the server is back, the countdown, the next box and each virus too.
- **The war and the result are resumed**, a rematch lobby with them. A room that closed has its rows deleted by the
  next keep.
- **A room that does not restore is skipped, and the boot goes on.** It is logged at Error and its rows go at the next
  keep. Failing the boot on one bad row was a crash loop under `restart: unless-stopped`. A failed read of the kept
  rooms still fails the boot.
- **The page reloads on the new boot id**, calls `GetCurrentMatch` and listens to its match again.

## A new board

**A new board renumbers every tile, so the rooms kept on the old one cannot restore.** The migration that brings it
deletes them all (`DELETE FROM rooms`, with their rows): the deploy ends the matches in play, their results and lobbies,
with no result. The pages reload, find no match and go home. The funnel's steps stay.

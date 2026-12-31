# Ops

Ops contains the Timeline, each module's rule sets, the rule schedule, the seasons, the live Void controls, the rehearsal and two one-off tools.

## Void on the live map

**Ops → Void · live map** controls the actual world. Players see the event on the globe, spend real clicks and
temporarily lose occupied land from their flag totals. Try the [local world](../../frontend/docs/void-art.md#play-on-a-local-world)
first. Check the board and the season calendar before launch. The controls are unavailable on an arena.

1. Choose one to five **Starting fronts**. The default is five. For each, use **Pick on map**, enter decimal
   **Coordinates**, select an exact **Tile ID**, or leave it on **Automatic** to prefer open ground.
   The second front needs a separate large landmass about 4,100–15,900 km from the origin.
   Fronts three to five can share a continent. Their opening territories must stay separate.
   Automatic placement skips Antarctica and breaks ties on held land in favour of fewer shielded
   tiles. Pins and exact tile IDs still work in Antarctica.
   Select **Preview eruption**. The server looks for a viable centre within 75 km of each pin. It refuses
   an unusable tile ID. Check the actual coordinates on the globe using the links, then compare **Already
   held** with **Projected area**. **Shielded tiles** counts the tiles whose existing shields the wave
   covers temporarily. The owner keeps these shields when the land is freed. Changing the count or a
   site cancels confirmation. A preview reserves nothing and never starts the event.
2. Choose **Base power** (initially 175%) and whether to **Block growth after the wave**. Confirm **Start live event**.
   The origin appears first. All other spores arrive together at 6 seconds. A shield added after launch
   blocks only that spore. Each unobstructed front reaches 400 tiles and six hearts at 15 seconds,
   for up to 2,000 tiles and 30 hearts with five fronts. **Pause** and **Stop live event** work
   throughout. Players then have 30 seconds to attack while the Void can repair and reconnect.
   Normal expansion resumes afterwards if growth is allowed.
3. Watch occupation, net change, hearts, clicks per second, effective power and sea links. **Strengthen** and
   **Weaken** adjust base power by 25 points. Use **Target power (%)** and confirm **Set power** for any
   whole percentage from 10 to 300. **Reset power** returns to the 100% baseline. **Max power** sets 300%,
   triple the baseline income. Power changes both income and the shared rate of
   [energy transfers](../../backend/docs/void.md#reinforcing-a-colony). Changes apply on the next
   beat and preserve every heart's balance. For a full multi-front opening, the rolling 30-second
   growth allowance is six tiles at 10%, 30 at 50% and 60 at 100% and above. Restarting keeps
   the selected percentage and counts recent growth.
   After the counterattack, mature hearts save 36 energy before ordinary expansion. During automatic
   defence, growth stops. Mature hearts with quiet cores can reclaim energy from their outer shields.
   Strikes to a heart or its lobes prevent both that conversion and gifts to the heart for eight beats.
   Breach repairs and rescues still cost energy. **Use manual** cancels the automatic response. The
   [rolling growth limit](../../backend/docs/void.md#eruption-and-safeguards) remains in effect in both modes.
   There is no ceiling on total area.
4. **Block growth** keeps combat open while stopping new occupations after the wave. **Allow growth** reverses
   that order. **Pause** stops the clock and rejects strikes immediately. Occupied land still counts as lost.
   **Resume** continues from that point. Closing the tab has no effect on the event.
5. **Stop live event** releases all land. Verify that the area returns to zero and the globe clears.
   Previously settled scores stay unchanged. A new event requires a new launch. Neither stopping nor losing
   the event ends the season.

The heading keeps the original launch coordinates. Open **Living colonies** to see where the surviving
hearts are now. **Settling** means a colony is forming its first pair. **Advancing** marks the
latest established colony of a launch site. Its predecessors keep **growing** and can replace lost
hearts. **Defending** indicates a recent attack. [Other hearts](../../backend/docs/void.md#reinforcing-a-colony)
can send energy across continents. A receiver needs collecting tissue and at least three live neighbours.

Under the live counters, **Lv 1** through **Lv 5** count hearts at each [earned level](../../backend/docs/void.md#heart-levels).
Their sum matches the number of living hearts. Only level 5 can send a distant spore, and it still
needs 144 energy, at least 37 local tiles, intact cover, a companion and healthy donors.
Crowded hearts below level 5 can relocate inside connected tissue to find room to advance.
At most one spore travels at once. Between successful landings and the next attempt the world
normally waits 90 active seconds, shortened to 30 during dispersal after a loss.
An interruption or a failed search restarts the wait at 18 seconds.

During [seeding](../../backend/docs/void.md#heart-migration), the live panel shows the parent,
destination link and active seconds until landing. **Block growth** holds the flight and lets players
interrupt it. **Pause** also stops attacks. The parent stays put. An ordinary birth creates a heart
with 108 energy and occupies 37 tiles, or 19 if the rolling allowance cannot fit three rings.
An allowance below 19 prevents distant seeding. Local births can still occur. A temporary shortage
of free growth holds the last beat until the whole footprint fits.

**Colony trend** updates every 30 active seconds. It shows births and deaths, sites with at
least three hearts, net territory and the share of paid clicks spent attacking the Void directly.
Group moves preserve the population. After five minutes, **Sustained losses** flags a net loss of
at least three hearts and 20% of the starting population, together with fewer sites or a 15% area loss.
In automatic mode, [quiet hearts](../../backend/docs/void.md#eruption-and-safeguards) can then gain
up to 25 power points for two minutes. Attacks at 35% over the full window or the latest interval
cancel that extra income. The panel shows the time left and the cooldown. Base power stays unchanged.

A [group transfer](../../backend/docs/void.md#group-transfers) moves five existing hearts with
95 tiles or ten with 190. A concentrated or long-established body needs at least ten hearts to
send five and twenty to send ten. The rest must stay connected. An adult of any level can mark the origin.
The group keeps its energy and saves more for defence for five active minutes.
**Group transfers recovering** shows the remaining ten-minute cooldown. Births continue during
recovery. When the clock clears the Void checks live territory and safety again. Losses elsewhere
never require a return to a previous population.

Read status again after a timeout, restart or conflicting order. A successful command can outlive its reply.
[Release and recovery](../../backend/docs/void.md#release-and-recovery) covers rollbacks and older game clients.

## Void rehearsal

This page controls a [single in-memory practice match](../../backend/docs/void.md#shared-rehearsal).
It cannot change the active season, country totals or a player's ordinary click budget. The demo backend
only models command receipts. For a running clock use the [local rehearsal](../../frontend/docs/void-art.md#rehearse-with-the-operator-panel)
or an API with the practice handlers.

1. Pick a starting point, simulated group, arrival pattern and seed. **Start eruption** or **Start crossing**
   launches the bots. **Invite players** stages a paused match. Share the player link, check the joined
   count and choose **Resume**. Use **Humans
   only** for a match with no bots. A hosted invitation needs `VITE_VOID_PLAYER_URL` at build time.
2. The eruption lasts 15 seconds. **Channel crossing** opens directly in combat with 24 pending filaments.
   Watch **Sea links** for how many have connected. Zero effort with active simulated players lets the
   humans defend both coasts. A match with nobody clicking stops expanding. The first growth comparison
   in this scenario includes the 30 seconds before departure.
   The combat clock starts at zero when strikes open. The chart and recent
   commands use total event time. The page refreshes 500 ms after each completed read while running.
   The server keeps playing if the tab closes.
3. **Max power** sets 300%. Hearts earn energy at the new rate on the next beat. Each heart dies at
   zero energy. **Reset power** returns to 100%. **Use manual** cancels temporary corrections. The
   [growth rate limit](../../backend/docs/void.md#eruption-and-safeguards) still applies. The 30-second
   allowance renews over time. Total occupation can keep increasing.
4. **Block growth** allows strikes and prevents all new occupation once combat starts. **Pause** freezes
   both sides, including the opening wave. **End rehearsal** releases all territory without a victory.
   Each command needs confirmation. Conflicts and timeouts refresh the view without repeating the action.

## The rule pages

- **Every rule page edits a set the way the backend plays it.** `default` holds every value. Another set holds only
  what it changes, and an empty field plays default's value, which the field shows. A save sends only what the set
  holds, zeros included. The list shows each set as it plays (`overlay.ts`), so this page repeats the backend's
  overlay: a change of the backend's rule is a change here too (see the backend's
  [Rules](../../backend/docs/rules.md#a-rule-set)).
- **A save of the set that plays now takes over at once**, and the save's question says so.
- **The page checks numbers and the precision of storage percentages.** The server checks the rules together. Its
  refusal is quoted with the value's path, and the form stays. A warning in red (a battle off the daily cutoff, a season that will be refused)
  never turns Save off.
- **No value can be left out of a form.** Planet's, the boxes', the bonuses' and the quizzes' forms name each value by
  its path in the module's `Rules`, and a test per module (`edits every value of a set`) fails when the proto gains a
  value the form does not name. `arena.board` is named by hand: `toJson` leaves out an optional field that is unset.
  The antibot's form is read off the proto (`PARTS`, `LEAVES`), so a new watchdog or value shows with no edit, and a
  kind of value it has no field for (an enum, a map, a string) fails loud.
- **Each module keeps its own sets.** Planet keeps what a hand holds and what a charge does; the boxes, the bonuses and
  the quizzes keep theirs. The bonuses have no frozen switch: the boxes' and the quizzes' sets freeze them.
- **Disabling a charge in Game rules preserves existing stock and blocks use and grants.** Set its weight to 0 in the
  matching Box & quiz rules set as well. Both sources share the same draw, and the draw cannot see the Game rules.
  A disabled charge would leave a win empty. Give unlimited charges zero weight too.
- **A set a battle plays needs a set of that name in each module the schedule plays**, or that module plays its own
  default. The schedule page says which. A set no module keeps is the one red warning.
- **The flag missions' numbers and the coins are one document each, with no sets.** The gamemaster plays no coin set: no
  battle sells at other prices. The coin rates and the offers are saved whole and together, so a save never drops the
  offers.

### Spread rewards

**Box & quiz rules → What a box or a right answer holds → What it grants** controls the spread reward for both
sources. Enter a positive whole step and a positive maximum divisible by that step. The initial step of 2 and
maximum of 8 give equally likely rewards of 2, 4, 6 or 8 spread clicks. The draw weight and shop quantity are
separate settings.

### Storage upgrades

**Coin rules → Offers** sets one price per bonus and level. Players buy levels in order. Withdrawing a level keeps
existing purchases and still lets its owners buy the next one. The player's Coins tab shows the level bought, its
price and whether it was delivered or refunded.

Initially the shop offers three shield levels, two spread levels and one level each for enclosures, refills,
viruses, traps, bombs, mines and rallies. The base limit of 16 spread clicks rises to 18 at level 1 and 20 at level 2.
Each bonus with one level on sale gains one slot at its initial base limit. Rally capacity costs 300 coins
and raises the limit from three rallies to four.

**Game rules → Storage upgrades** sets what each purchased level means in this set. Enter each level’s total
increase as a percentage of the set’s base limit. Use 0 to 100, with up to two decimals. Percentages must stay
the same or rise from one level to the next. Open a bonus to edit its levels. The preview shows the base and
all three limits, including levels off sale, rounded down to whole slots. For example, 10% at level 2 gives
66 shields on a base of 60 and 88 on a base of 80. Check the
preview before offering a level. When rounding leaves two limits equal, players cannot buy the upgrade between them.

For a battle, leave a field blank to follow the default percentage, or enter 0 for all three levels to suspend that
bonus’s upgrades. The initial URF settings do this for all bonuses. The account keeps its levels and any stock
above a lower limit. Restoring the usual rules restores the usual caps.

## The rule schedule

- **Only an entry to come has Edit and Delete.** A running entry runs to its end. To change what plays, add an entry at
  a higher priority. No button switches the set at once: the set that plays is edited on its rules page.
- **The operator writes the entry's description**, the words the game shows behind the battle chip. The client cannot
  know a set's values. It holds 300 characters at most, the server's bound.
- **The kinds are read from the proto** (`gamemaster.v1.EntryKind`), so a kind added to the contract shows with no
  edit.
- **A battle's times are what its points are worth**, a whole number from 1 to 10 (the server's bound). A plain entry
  has no round and sends 0.
- **A season's Final Battle is listed but edited on the Seasons page alone.**

## Seasons

- **The operator picks times, never durations** (the owner: no arithmetic in the head). The page turns the start and
  end into the break and the length the server keeps. **A time left as it was sends its duration as kept, to the
  nanosecond**, so an edit of one field moves nothing else.
- **Once a Final Battle started, its end, its hours and its set are locked** (the server refuses them). **Its times and
  its description stay open until it ends**: a ×10 once had to go back to ×3 in the middle of a battle. The server
  sends the new times to scoring, whose round takes them.
- **Only the last season, before it starts, can be deleted.**
- **Every time is in the operator's own time zone**, named above the fields.

## The Timeline

**It reads and changes nothing.** It works out on the page what the gamemaster does next, from `GetSchedule`,
`GetSeasons` and planet's `GetRules`, with the gamemaster's own rule: a season's finale above all, else the running
entry of the highest priority (the one made last at a tie), else `default`. A change of that rule in the gamemaster is
a change in `timeline.ts` too.

## One-off tools

- **Reconcile titles** (`ReconcileTitles`): after a deploy that adds a title or changes a rule. Harmless twice.
- **Link Discord members** (`LinkMembers`): for players in the Discord server whom no sign-in linked. Harmless twice,
  but it links again an account unlinked on the player page that is still in the server. The server's owner and the
  members above the bot cannot be renamed, so they count as failed at each run. See the backend's
  [Discord pings](../../backend/docs/alerts.md#the-players-a-sign-in-never-joined-linkmembers).

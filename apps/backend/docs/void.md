# The Void

**The world event starts only on an operator's order.** Use [Void · live map](../../backoffice/docs/ops.md#void-on-the-live-map)
in Ops. The normal [play page](../../frontend/docs/void-art.md#play-on-a-local-world) renders the event from
Planet's own map. No operator control is sent to a game client. There is no automatic start at a season boundary.

The [offline game and shared rehearsal](../../frontend/docs/void-art.md) use the Go rules in WebAssembly and
in the Void module respectively. The native simulator uses the same rules, input order, 250 ms player clock and
geography. A rehearsal has its own in-memory map and click balances. It cannot change a claim or a season.

## Planet and Void

[Void](../internal/void/module.go) runs the organism, the live clock, the rehearsal and the four operator
commands. The [context map](context-map-arrows.md) has one dependency from Void to Planet. The two modules
use the same immutable [terrain](map-geography.md) in the API process. The live adapter talks to Planet
through [two internal operations](../../../proto/planet/v1/internal.proto). A player click never calls Void.

| Owner | World behaviour |
| --- | --- |
| Void | Chooses sites, resistance and vulnerability, spends energy, grows hearts, recovers tissue and routes crossings. |
| Planet | Validates and spends clicks, applies the occupation and defences, protects claims, updates totals and commits the map. |
| Scoring | Reads the same projected totals at opening, live and close. Its held-and-gain formula stays the same. |
| Game and backoffice | The globe renders the affected sites. The operator reads a preview, chooses the origin, tunes the event, pauses or releases the land. |
| Gamemaster and Progression | Season awards run as usual. Progression uses each player's lifetime direct strikes for XP and the Void title track. |

The Void has the temporary flag `void`. It owns no underlying territory and has no player account,
stake or donation path. Players on the side of a country
may strike any exposed tile anywhere. A player can also choose to [support the invasion](#supporting-the-void).
The event ends when all tissue is gone.
A new invasion requires a fresh manual start. There is no fixed territory cap. An ignored invasion can keep
growing into reachable land while other players spend clicks. The rehearsal only has its local board. Filling
it has no effect on a season.

### Supporting the Void

After the 45-second opening and counterattack, the world offers **Join the Void**. The player
wears its emblem and uses its chat room. Country missions and bonuses are unavailable.
This [temporary choice](allegiance.md#temporary-support-for-an-occupation) applies
to one invasion and lasts across tabs and restarts. The player gets their flag back when the
event ends. Only the operator can start an invasion.

- A supporter can extend the existing front by one neighbouring land tile per tap. Any front
  works. A sea route never counts as a land edge. A heart tap inspects it. Heart decisions,
  offshoots and sea crossings remain autonomous.
- The [normal bank](rate-limiting.md#supporting-an-occupation) buys one action for four ordinary
  clicks. A shield absorbs one action. A mine or trap also stops the attempt and triggers its
  normal defence. A refused, out-of-date or duplicate placement on covered land costs nothing.
  The flag underneath remains in place. Support grants neither a country conquest nor strike XP.
- The [advance reply](map-version.md#occupation-by-the-void) updates the edge immediately.
  A tap that needs a pending neighbour waits up to half a second and checks the edge again.
  It expires on sleep or reconnect. The client never repeats an unconfirmed purchase.
- Player tissue begins with **one hit**. The AI spends no energy repairing it unless a heart
  absorbs it into its core. The first pulse assigns its supply. A liberated tile stays unavailable
  to supporters for the rest of the same pulse. No flag bonuses or friendly fire are available.
- The [organism](../internal/void/internal/organism/support.go) offers at most six new tiles per
  1.5-second pulse across all supporters. Its rolling growth allowance and the space reserved
  for a spore also apply. Pausing, containment, braking and losing the last heart close the offer.
- Completed placements never feed the ordinary activity estimate. Their rate uses a five-second
  half-life. The autonomous income multiplier falls by 0.25 times that rate in placements per
  second, capped at 12%. The effective strength still respects the operator minimum. Merely
  changing sides, breaking a shield or keeping a tab open has no effect on the multiplier.

Run the [support simulation](../internal/void/internal/organism/world/support_simulation_test.go)
from `apps/backend` on Earth 2. Compare adding supporters to a fixed group with moving some of
the same players to the other side. Each spends at the base refill rate. The scripted supporters
prefer sheltered sites, and the scripted attackers focus the highest-level heart. The model omits
player bonuses, hidden defences and opening reserves.

```sh
go test -count=1 -tags 'testing voidsim' -timeout=40m ./internal/void/internal/organism/world -run '^TestSupportBalance$' -v
```

### What the front can reach

The sea has no tiles. The [board's bridges](reach.md) locate potential crossings. The
[shoreline walk](../internal/void/internal/organism/shoreline/chart.go) extends each pair along both
coasts in matching directions, stopping at a cape or at 24 pairs. Each pair must touch a connected
body of water shared by the original anchors. Adjacent coastal tiles can face separate lakes.
The board builds the water components once from lattice edges and keeps only the coastal memberships.
Each anchor occurs only once within
its crossing. Two different passages may touch the same small island. The rehearsal crops this chart
after the walk, so the edge of its viewport cannot manufacture a coast.

Earth 2 has 1,422 passages covering 3,987 distinct pairs. All 718 single-pair crossings touch a one-tile
island. Before protection checks, every passage between two larger land masses offers at least two
anchors per shore. Only 21 reach the full width of 24. A volley can still be narrower if the Void holds
only part of the coast or targets are protected.

A flood from tile 301477 reaches 539,785 of
1,004,443 non-capital tiles over land. Including every potential sea link raises this to 1,004,390.
Both figures exclude capitals at every step and assume no other protections. They bound geographic
access. They ignore time, energy, defence and the smaller rehearsal region. Total occupation remains
an unreachable condition for global defeat.

### Crossing and reconnection

1. In an outbreak a level 3 or higher heart can fund a sea crossing. It pays three units of surplus
   for each bud. Each uses one of its three ordinary growth purchases that beat. While preparing
   the crossing, it widens the shore inland to give new anchors
   a second attachment. An unsupported branch cannot launch buds. The group launches when all lanes
   are accounted for or no remaining pair has a usable anchor or a way to widen the shore beside it.
   Payments for intercepted buds still count towards departure. No particular tile controls the group.
2. The volley charges for four beats, then crosses for four beats (six seconds each). The issuing
   anchor is exposed throughout. A cut immediately removes its strand. The other end becomes an
   ordinary three-hit tile on arrival. Growth pauses at zero activity, under containment or braking
   and when the rolling allowance runs out. Each landing checks protection and capacity separately.
   A lock cancels that tip. At an armed shore the usual [defences](charges.md#fighting-the-world-void)
   intercept the landing.
3. A live link passes supply in both directions. The engine includes it when assigning tissue to hearts,
   finding isolated fragments and routing transfers. Exposure, land expansion, core rings, embryo sites
   and terrestrial repair paths still use land edges. A paid tip that loses its inland supply can finish
   while its anchor lives. It inherits the fragment's original deadline.
4. Either anchor breaks the connection. When the last path to a heart disappears, a stranded colony
   has the normal twelve beats (18 seconds) to reconnect. After a full beat of grace, a fragment without
   a land route can try one of its recently broken links per beat. Both shores must still have tissue
   on or adjacent to the old ends. Replacing the filament costs three units plus three for a missing
   departure tile. A rescue travels for four beats. A tip arriving on the last beat can save the colony.
   The organism skips a rescue that cannot reach the fragment by that deadline. A local heart requires
   ordinary gestation and can sustain its own land if the passage closes.

The `channel` rehearsal fast-forwards a real eruption inland from Calais with three accepted world clicks
per beat until the first volley sails. It opens with six hearts in France, no British heart and 24
independently funded tips. A single bank of 60 can immediately cut 20 intact filaments. Replenishment,
repairs, further attacks and the much narrower routes via other islands can change the result. In this
drill, focused pilots prioritise exposed anchors. Other encounters keep their usual targeting.
The playback clock starts at departure and retains the preceding growth history.

```sh
go run ./internal/void/internal/organism/lab/simulate -scenario channel -seconds 120 \
    -players 10 -effort 0,10,20,30,40,50 -pattern rally -style focused,mixed -seed 8601 -runs 100
```

This produces 1,200 matched trials with zero through five initial defenders. The Channel columns record
direct connections at 6 and 30 seconds, tiles under the Void on the British flag at 6 seconds, 30 seconds
and the end, and the first beat with no direct route at or after 6 seconds (`first_gap_s`, zero if none).
`reconnected` records a later direct connection. A blank sample falls outside the run.

With two initial defenders and focused targeting, all 100 runs had a break by 30 seconds. In 59 runs
there were no British tiles under the Void after two minutes. With mixed targeting those figures fall
to 19 and 5 respectively. Each pilot in the mixed group has a one-in-three chance of prioritising
anchors on each burst. The other pilots start on a random exposed tile and then attack nearby.
Both profiles give everyone a full bank, stagger the first attack by up to one second and allow later
bursts to switch targets. These outcomes measure the scripted attacks. Human reaction time and accuracy
remain unknown.

## Eruption and safeguards

The world event opens on **one tile**. The operator chooses one to five fronts. The live panel
starts with five automatic fronts at 175% power. An API request that omits the count keeps the
two-front default. Each front needs room for 400 connected tiles and six mature hearts.
The first two use separate land bodies. Automatic placement skips Antarctica. Operators can still
choose a valid site there by pin or tile ID. Among sampled sites with equally many occupied
tiles, the automatic planner prefers the one with fewer shielded tiles.
The preview resolves all explicit sites first. Additional sites may share a landmass if their planned
territories do not overlap. The operator confirms the exact IDs. A failed recheck rejects the entire
launch. Once the wave starts, each colony rechecks protection and adjacency as it spreads.
All spores land on beat four (6 seconds). The opening covers existing shields without consuming them.
Adding a shield to a landing site after launch blocks just that spore, even if the site already had shields.
Each checkpoint retains the starting shield levels for the planned cells until the wave ends.
The colonies share one activity budget and have independent energy supplies. With five unobstructed
fronts, the wave finishes with 2,000 tiles and 30 hearts.

The first ten beats are protected. With two fronts, as in the `outbreak` rehearsal, the unblocked combined
area follows `1 → 7 → 16 → 36 → 65 → 107 → 189 → 296 → 434 → 602 → 800`. The crossing is visual only.
There is no supply line to sever. Strikes spend nothing and do no damage during the 15-second wave,
regardless of activity, power or containment. Pause and stop apply immediately.

At 15 seconds players can strike. For the next 20 beats (30 seconds), hearts can repair breaches and
reconnect tissue while outward growth, new sea expeditions and reproduction wait. Further growth uses
the actual opening area and the settings then in force. Legacy 507-tile events keep their original
timing, as does the Channel exercise.

| Condition in combat | Effect |
| --- | --- |
| Loss of at least 10% over 20 beats, or a lost heart in the first 30 seconds | Contract and suspend expansion. Multiply base income by 1.4, up to 300% power. The response starts on the qualifying strike and moves energy on the next beat. The defence cannot trigger below half the opening area. |
| Gain of at least 6% over 20 beats | Multiply base income by 0.55, down to 10% power. Block new occupation, including reconnections. |
| Any mode, including manual at 300% | All colonies share a rolling 30-second allowance of at most 60 tiles or 12% of actual opening area, whichever is smaller. Below 100% base power, scale this by base power / 100 and round down, keeping at least one tile for a positive allowance. The Channel drill retains its original allowance. |

Both automatic thresholds compare against the level 30 seconds ago, using the opening area until the first
window fills. The denominator is the greater of that reference and the opening area. A response expires on the
twelfth following beat, up to 18 seconds later. Then 20 beats pass before another response can fire. Corrections
never stack. Switching to manual clears an active response immediately, preserving the cooldown.
No correction resurrects dead hearts, refunds attacks or launches a second wave. Players can still outpace it.

**Sustained losses.** The live world takes a census at the end of the opening wave and every
30 active seconds thereafter. Eleven samples cover five minutes. The server counts a site with
three or more surviving hearts by founding location, including descendants. The count used to
rebalance [territory](#group-transfers) has a higher threshold. Net population change plus deaths
gives births. A transfer changes neither count. Only direct strikes paid for by a player count
against all paid world clicks. A bonus can damage multiple cells without adding direct strikes.

Automatic recovery needs a full window with at least three net hearts lost and at least 20% of
the initial hearts lost. The number of sites must fall or occupied area must drop by at least 15%.
At least two hearts must survive. The last interval needs paid activity. Both the five-minute and
30-second attack shares must be below 35%, allowing players one click of rounding at the boundary.
The server checks again every 30 seconds. A rally, an end to the decline or an idle interval cancels
recovery. Switching to manual, containing growth or changing the base power cancels it immediately.

For at most two active minutes, quiet hearts get up to 25 additional power points, capped at a
quarter of base power and at 300% total before the usual supporter adjustment. Recently hit,
damaged or defending groups receive their ordinary income. The short responses take priority.
Recovery can start only once per five active minutes. The sample window and timers survive a restart.
Older saves start collecting samples on the next active beat. Pausing freezes both clocks.

**Contraction** happens after income and before supply on each active beat of an automatic defence.
A mature heart can convert up to 13 shields into as many units of energy, limited by its remaining capacity.
After the opening a hit to a world heart or its lobes blocks that conversion for eight beats.
It takes them from its own connected territory, farthest first. It skips core tiles, embryos and tiles born
on that beat. Each tile keeps its last hit. A cut keeps the detached tissue out of the next transfer.
Tuning power cannot grant stored energy. No shields move while paused or at zero activity.

All hearts suspend expansion, new sea investments and ordinary gestation during this response. They can still
protect a core or an embryo, patch a breach, rescue a fragment and help another heart. A previously funded
crossing can land. A fragment can finish a viable egg with its own sap. The operator's growth block applies
even to returning strands and landings.

The same rate check covers growth, breach repair, reconnection and widening. The operator's `growth_left`
shows how much net growth is currently permitted. A value of zero can be temporary even without operator
intervention.

## Heart levels

Every new heart in an outbreak starts at **level 1**, including a distant founder that arrives with
108 energy. Each [level](../internal/void/internal/organism/level.go) adds an ability to those already
earned. To unlock it, keep enough tiles connected to this heart for the required time.

| Current level | Current ability | Local tiles to keep | Active beats to next level | Time from zero |
| --- | --- | ---: | ---: | ---: |
| 1 | Expand and defend | 75 | 27 | 0:40.5 |
| 2 | Begin a local birth | 115 | 122 | 3:03 |
| 3 | Fund sea crossings | 145 | 76 | 1:54 |
| 4 | Give up to two energy per transfer | 180 | 167 | 4:10.5 |
| 5 | Seed a distant colony while staying home | — | — | — |

After the 45-second opening and counterattack the server counts one 1.5-second beat per qualifying
pulse. For example, a level 4 heart at 177 tiles with 3:45 left holds its progress. At 180 tiles it
resumes. At 195 tiles the timer runs at the same speed, with a buffer of 15 tiles. Zero activity,
pause and containment freeze progress. Reaching zero unlocks the next ability even at low energy.
A cut, a birth or a change of supplier never takes earned levels away.

Energy is the only life meter. Physical maturity raises capacity from 36 to 144 independently of
levels. A heart can only *use* its abilities when it can pay for them and the site is safe.
Scripted teaching encounters keep their preset abilities. Checkpoints retain the fractional progress
earned under earlier rules. Saves from before levels give adult hearts past the opening and
counterattack level 2, and any parent already committed to seeding level 5.

A tap on a heart shows its [two gauges and next reward](../../frontend/docs/void-art.md).
Only centres carry the level, progress, required tiles, remaining beats and clock hold. The client
counts local tiles from the same supply field as the map. The
[live operations panel](../../backoffice/docs/ops.md#void-on-the-live-map) reports counts in
ascending order in `WorldVoidStatus.hearts_by_level`.

### Growth from the interior

Each tile with a living supply path counts for its nearest heart by path length. Ties go to the
lower tile ID. A cut leaves an isolated fragment without a supplier. Loading an old save removes
remote sponsorship and republishes local suppliers. A gift of energy never transfers territory.

A [boxed-in heart](../internal/void/internal/organism/roaming.go) below its threshold can move to a
sheltered pocket on the edge of its own connected body. At most one centre moves per world every
12 active game beats. The new site must have three layers of cover and enough room for the timer
to run, measured against the neighbouring hearts. A mature heart needs a quiet core, a reserve,
no active wounds, nest, embryo or flight commitment and at least 80 beats since its last move.
The move swaps two occupied positions and preserves total area, energy, armour, level and time.
The engine recomputes local territory before it awards progress or spends energy.

### Measuring the level distribution

Run the [balance experiment](../internal/void/internal/organism/world/levels_simulation_test.go)
from `apps/backend`. It runs in memory and needs no live server or database.

```sh
go test -count=1 -tags 'testing voidsim' -timeout=40m ./internal/void/internal/organism/world -run '^TestHeartDistribution$' -v
go test -count=1 -tags 'testing voidsim' -timeout=40m ./internal/void/internal/organism/world -run '^TestHeartTurnover$' -v
go test -count=1 -tags 'testing voidsim' -timeout=40m ./internal/void/internal/organism/world -run '^TestEstablishedHeartTurnover$' -v
go test -count=1 -tags 'testing voidsim' ./internal/void/internal/organism/world -run '^TestGroupMigrationOnEarth$' -v
```

Seventeen deterministic runs use two fronts at 100% on Earth 2. Start in Kansas, near Sofia or in
Fujian and let the normal placement algorithm pick the second site. Compare quiet and busy play
without attacks, spaced assaults, focused assaults and varying activity. The busy six-hour run
and the overnight run start in Kansas only. The latter brackets nine quiet hours with two
90-minute periods of variable activity and raids. Each raid spends part of the ordinary click
budget on the highest-level survivor, attacking from exposed tiles. The scenarios omit player
shields and bonuses.

Each `distribution` line reports the region, profile, beat, occupied tiles, paid strikes, direct
heart kills, first launch beat (zero until launch), living hearts at levels 1 through 5,
relocations, successful landings and surviving colonies.
Forty beats equal one minute. Counts are snapshots of survivors, so a birth and a death between
samples can leave the same total. Treat these runs as sensitivity checks against different attack
patterns. Live players choose their own tactics.

The two turnover runs start from a 90-minute Kansas save and a larger 270-minute save. Each
reuses the same starting map across its attack profiles. It directs 20%, 30%,
35%, 40% or 70% of ten clicks per beat at the highest-level heart. The wave profile alternates
ten minutes at 80% with ten minutes off. A 35% raid alternates three and four strikes. After a
kill, the next target takes the rest of the volley. Every half hour the run reports the actual
attack share, initial and remaining area, surviving original hearts, births, kills, landings and
hearts descended from those landings. A heart that moves retains its identity. The simulation
ends on extinction or after three hours of attacks. The balance target is a gradual retreat
under sustained, coordinated attacks at 35–40% with strength at 100%. The game never checks
this percentage to force a loss.

The [group migration experiment](../internal/void/internal/organism/world/division_simulation_test.go)
grows one body near Kansas before opening the rest of the map. After the first group lands,
the quiet run checks that the original region loses tiles and falls to 60% of the
worldwide Void or less within two hours while the organism keeps at least its starting area.
Three attack runs replay the same landing. One challenger directs 301 hits at the weakest heart
over six minutes starting a minute after arrival. There are 12 world clicks per beat, including
these strikes. Check that the raider kills at least one heart, the group receives remote energy
and an existing adult, and some hearts survive. The other two runs use four attackers.
They start 15 seconds after landing with 60 clicks each
and recover 0.4 clicks per second each. They focus on the weakest heart through exposed tissue.
With five minutes of attacks, some hearts should survive and take land during ten quiet minutes.
Continuous fire should clear the group within fifteen minutes. The test uses no player bonuses
or shields.

## Heart migration

Only a world outbreak can [seed a new colony](../internal/void/internal/organism/migration.go).
The sponsoring heart stays in place. The first attempt requires
60 active beats (90 seconds) after the opening and counterattack. A successful landing restarts
that clock, shortened to 20 beats during [dispersal](#dispersal-after-a-loss).
An interception or a failed search delays another attempt by 12 beats. Only one spore
can travel at a time. Idle play, containment, pause and automatic braking hold the clock.
Emergency defence cancels a flight.

- A parent needs **level 5**, at least **37 local tiles**, a mature heart,
  two complete inner rings, a companion from its colony and eight quiet beats at its core.
  It cannot abandon a local nest or an embryo. The most recently founded eligible colony gets
  first choice so a daughter can extend the range. Ties favour higher reserves, larger territory,
  then lower tile ID. During dispersal, the fullest eligible parent takes priority over colony age.
  The chosen parent keeps priority while eligible. It stops ordinary expansion
  and must reach **144/144** to launch.
- If no level 5 parent can launch, a single eligible level 4 heart can save instead of dividing
  locally while it completes the last level. This happens only when three or more hearts survive
  and the waiting period is over. A new loss of cover or territory removes that opportunity. No
  parent commits to a new birth until level 5. The collective can still move existing hearts.
- For a birth, a successful parent spends 72. Healthy mature helpers anywhere in the world supply another 36
  for the new heart and three units per surrounding tile. Helpers keep at least 72 each, or 36
  during dispersal. Richer helpers pledge first. With a shortfall, the two richest eligible
  helpers also save up.
  Defence comes first and the pledges are checked again on arrival.
- A normal landing buys 36 armoured tiles around the new heart. With a rolling maximum of
  19–36 tiles, only the inner 18 are bought. The price is 216 or 162 energy respectively,
  including the child's **108/144**. A maximum below 19 prevents seeding. Ordinary expansion
  leaves room during flight. Repairs can still use that room and delay the last beat.
- The event seed chooses a range before [sampling open ground](../internal/void/internal/organism/world/continents.go).
  The first two searches are regional (about 900–2,400 km on Earth), including across straits.
  The third and every fifth search thereafter seek a different large landmass about 4,100–9,000 km away.
  Successful landings can have a different mix when players defend an entire coast. A departure from Antarctica
  always seeks another landmass outside Antarctica. A sample compares up to 32 candidates among
  2,048 probes, keeping clear of existing colonies. Only if the entire sample fails can the search
  draw another, up to three samples in the same range. Prefer fewer recent active beats within
  570 km, then more open tiles. The opening still uses its own placement rules.
- The parent pulses for 12 beats before the spore flies for six. A hit on the parent or one of
  its lobes interrupts the flight. Damage to distant skin alone does not. Losing the required
  mass, the companion or the reserve also cancels it. The parent cannot spend or collect in flight.
- The destination is fixed at launch. On the final beat the entire footprint must still
  be clear of other tissue, shields, traps, mines, capitals, recent liberations and locks.
  Planet checks the map revision again before committing the birth. Failure leaves every
  contribution unspent. The newborn can act from the following beat.

The public `SeedWindow` shares the minimum, remaining wait, suspension, charging parent,
current landing size and total journey duration once per map update. Parent selection records
why a large enough heart was skipped. These reasons last one decision and never enter a checkpoint.
Only a fixed destination has an arrival countdown. The client takes its time from the server's
remaining beats, including the gathering phase. On the beat a colony is actually founded,
`landed_from` identifies the parent. An aborted flight never sets it.

### Territorial balance

The [territory policy](../internal/void/internal/organism/territory.go) uses the same supply
flood that assigns living tissue to hearts. Bodies are connected by land or live sea links.
The totals exclude detached tissue. Family names and country borders have no role.
On each active beat, even between launches, the Void compares two shares.

| Signal | Start correcting | Stop correcting |
| --- | ---: | ---: |
| Largest body's share of all supplied tiles | Above 70% or twice an equal share | At most 60% and at most 1.5 equal shares |
| Share of each large body's own tiles held for at least 24 hours of simulation | Above 20% | 10% or less |

With one or two strong fronts the 70% and 60% thresholds apply. As more fronts
take root the target tightens. Count one front per separate body with at least
10 hearts and 750 supplied tiles (75 per heart on average for a group of ten).
Divide the total supplied area by that count to get an equal share. With five
such fronts the largest starts giving ground above 40% and stops at 30%.
A convoy of bare cores cannot tighten the target. Losing a front relaxes it.

Concentration takes priority. Measure age separately inside every body with at
least 10 hearts so growth elsewhere cannot hide a long occupation. Among the
bodies above the age threshold, choose the one with the most old tiles. The two
thresholds prevent a few captures from reversing the decision. Neither threshold
limits total growth.

When another body has at least two hearts and 75 tiles, a source with at least 20
hearts can redirect ordinary frontier aid. Its established adults leave six energy
available for donations before buying more local territory. If nobody can use the
surplus they can keep growing. Repairs, births and existing commitments retain priority.

Only a successful full-price advance on a quiet frontier in another established body
can replace one safe edge tile in the source that beat. The Void picks the oldest
eligible tile, leaving each supplying heart at least 75 tiles. It skips injured tissue,
thin advances, hearts, buds, bridge anchors and any tile whose removal could cut supply.
With only age pressure it can relinquish only tiles at least a day old. Normal growth
avoids the vacated tile for one simulated hour. Players can reclaim it immediately.
There is no debt to collect later. A blocked advance, a lost outpost or a decline over
the last 30 seconds never forces a retreat. The usual migration controls apply.

### Group transfers

At a launch opportunity the [collective](../internal/void/internal/organism/division.go)
first considers moving **10 existing adult hearts and 190 tiles** overseas. A smaller source
or one without ten safe travellers can send **5 hearts and 95 tiles** instead. An existing
flight always finishes or aborts first. A level 5 parent still saving for a birth can yield
the route. If a safe transfer cannot be planned, ordinary seeding remains available that
beat. The next group search waits 12 active beats to bound repeated geography scans.

The departure marker is a sheltered adult in the source body, at any level, with two
complete rings, a quiet core, at least 36 energy and no nest or embryo. Higher reserves
win, then lower tile ID. The marker stays home. A hit on its core interrupts the journey.
The travellers bring their own reserves and armour, so the marker never has to reach
144 energy or collect pledges. Only a new distant birth requires level 5.

- The source identified by the territory policy has priority. Otherwise a body
  qualifies when more than 70% of all hearts are within 800 km of one heart
  and physically connected to it. This preference lasts until the share drops below 60%.
  On very large maps the search samples at most 256 centres in stable tile order.
  A body needs at least 10 hearts to send five and at least 20 to send ten.
- Each adult takes its own two intact rings, level, progress and remaining energy.
  It needs at least 36 energy, a quiet core, no nursery, no embryo and no bridge anchor.
  Prioritize old cores when the age trigger is active, then fuller reserves. Removing
  all travelling cores together must leave the rest of the body connected.
- Rank quiet overseas sites by distance to the nearest living heart, greatest first.
  Exclude centres within about 200 km of any living heart. If the last group died out,
  include its last landing in the ranking so another region gets the first chance.
  Check at most six full formations among the usual 32 candidates. Ordinary spore
  flights retain their 900 km spacing between founding sites.
- The [landing](../internal/void/internal/organism/division_landing.go) joins five or ten
  non-overlapping disks in a quiet area. The count and destinations are fixed at launch.
  All hearts remain attackable. On the final beat, choose eligible travellers again
  and recheck every tile. If either side fails, nobody moves. Otherwise release
  and occupy exactly 19 tiles per traveller in one update. No birth or death is counted, no
  additional energy is charged and the net growth allowance is unchanged.
- For five active minutes the group holds back 72 energy per heart for defence
  before optional expansion. An intact sibling can buy its first collecting tile
  [during a raid](#reinforcing-a-colony) while keeping 36. This grants no extra energy or armour.
  Automatic growth leaves the vacated tiles alone for an hour of simulation.
  Players can reclaim them immediately under the normal placement rules.
- Groups wait at least ten active minutes after the last group landing. A lost
  outpost affects future decisions through today's territory and available adults.
  Requiring the worldwide population to recover would trap a healthy source after
  a defeat overseas. The launch clock governs both the five and ten minute timers.
  Checkpoints retain the previous population for compatibility only. They save the
  route and the formation together so a rollback can discard an uncommitted order
  without interpreting the marker as a fully charged parent.

During preparation, flight and the confirmation beat, `SeedWindow.moving_hearts`
is 5 or 10 and `colony_tiles` is 95 or 190 respectively. The administrative status reports the remaining
group recovery beats. Reaching zero permits a new search without promising a departure.

### Local reproduction

The [new colony](../internal/void/internal/organism/colony.go) directs ordinary purchases along a
[broad shoot](../internal/void/internal/organism/shoot.go) six steps long. Each row has three rings.
Starting at level 2, a single surviving heart can rebuild a pair at 75 locally supplied tiles.
Losing territory after earning the ability preserves it. Established colonies
need 182 per parent and steer three in ten purchases along legs of eight steps. A cut or blocked
direction lets ordinary growth and defence resume.

A sheltered tip takes priority. Otherwise the farthest eligible site in stable supply order wins.
A nursery needs three complete rings supplied by the same heart. Its marker stays on the selected
tile as long as that cover and the required mass hold. A lone founder can start at **72 energy**.
Other parents save the full 144. After eight beats without a hit to the core or lobes the
parent invests one unit, then up to four per beat from its surplus. It suspends ordinary expansion
during gestation. The child inherits all 30 paid units and starts young, with a capacity of 36.

### Dispersal after a loss

When a heart dies, ordinary tissue within three steps recedes on the next beat. For 40 beats
(one minute) the Void [prioritizes reproduction elsewhere](../internal/void/internal/organism/dispersal.go).
It uses the usual activity, containment, pause and automatic response gates.

A spore in flight takes priority over an emergency bud. Landing consumes the pending replacement
and starts a settlement period. During flight and settlement a dead heart gives up **four** rings
and growth costs full price. During settlement, a raided outpost can request a fully sponsored
bud. Ordinary births, existing buds and the next flight can still proceed. A cancelled flight
creates no settlement period.

At landing, divide the cost of the new colony plus one adult's full capacity by the current world income
per beat (minimum one), rounding up. A 37-tile colony uses 360 units for this calculation and a
19-tile colony uses 306. Group transfers use the same delay as the birth they replace.
This determines a delay without charging energy twice. A new landing can
extend the deadline. Pausing freezes it and a restart preserves it. A later loss can still fund
a bud if its one-minute window is open when settlement ends.

- If at least 26 points of tissue were removed, they can fund **one** bud. The latest loss
  replaces any unused opportunity. All colonies share one cooldown based on the time needed
  to earn 36 energy at the current world rate. Losing hearts faster can exhaust the network.
- If an established outpost loses a heart within eight beats of an attack, this loss takes
  priority over simultaneous losses at home. If the tissue was stripped or settlement
  still blocks recovery, a quiet adult elsewhere can spend **26 of its own energy** to
  start the bud and must keep 36 after that payment. This sponsorship is available only
  if the outpost has fallen or has fewer than 75 supplied tiles per surviving heart.
  Larger colonies wait for ordinary recovery. The same window, cooldown and
  interruption rules apply. That loss can fund only one bud, even across a restart.
- A mature parent of level 2 or above needs eight quiet beats, at least 36 energy, 75 local
  tiles and room for 75 tiles per heart in its colony after the birth. The parent and bud must
  both be at least 200 km from the loss. Prefer quiet ground, then outposts and parents below
  level 5. Keep an existing nursery or find a site with at least two rings of cover.
- The bud appears with 26 of 30 units invested. Its parent pays the remaining four on a later
  beat. A player can cut it off or destroy it. The new heart starts at level 1. The fallen
  heart and its territory stay lost.
- Undisturbed hearts with fewer than 75 local tiles at the start of the beat and far from
  the loss can buy one-hit tissue for one energy outside flight and settlement.
  Only tiles away from recent clicks qualify. Shields and other defences still cost the full
  three units. The usual rolling occupation limit applies. A thin tile stays fragile until
  a heart takes it into its core and pays for repairs.

### Reinforcing a colony

[Shared energy](../internal/void/internal/organism/colony_aid.go) flows between colonies, including
descendants of different opening sites. On an active beat after the opening, a receiver normally needs
collecting tissue and at least three attached neighbours. Hits to the core or lobes stop incoming
gifts for eight beats. A flight or a pledge also prevents an ordinary gift.

The world spends one [shared allowance](#activity-and-calibration). A mature donor with an intact
first ring needs spare energy, no injuries, no embryo and eight quiet beats. One heart can donate
to one receiver per beat. It gives one unit or, from level 4, up to two. The recipient can have
only one donor. Connected donors take priority, then the previous donor, then the fullest reserve.
The current transfer identifies both endpoints and whether they share a living path. On the
[globe](../../frontend/docs/void-art.md#supply-between-hearts) selecting the recipient shows a vein
along connected tissue or a tentacle between separate bodies. A gift leaves the territory unchanged.

During a raid on an outpost of up to ten hearts, intact outer hearts with fewer than
37 tiles have first claim for eight beats after each hit. They need a live connection
to another heart, two full rings and a quiet core. A heart with no collecting tissue
can spend three above its ordinary 36-unit reserve on the first tile. After that purchase
the normal landing buffer applies again. A continuous attack on one core still prevents
that core from receiving energy.

On the pulse after a casualty, an outpost that has already formed a pair and now has
two to nine survivors and fewer than 750 supplied tiles can
[receive one adult](../internal/void/internal/organism/relief.go) from a body with more than
ten hearts and at least 750 tiles, at least 200 km from the loss. Choose a quiet adult with
two intact rings and at least 39 energy. Check that removing its 19 tiles leaves the donor
body connected. Place the same core on the flank farthest from the loss, touching at least
two intact allied tiles in one connected group. Respect shields, traps, recent cuts, old
vacancies, active flights and the usual migration controls. A blocked order costs nothing.
One successful transfer starts a two-minute wait shared worldwide, independent of the
ten-minute group clock. Neither a lone survivor nor a wiped-out colony receives a core.

Outside that priority, a lone founder or a recovering colony gets first claim. A newly landed group has
only cores and cannot collect income. During the five-minute reserve period an intact
heart on its edge can receive enough to pay for its first outer tile above the 72-energy
reserve. It needs both full rings and a live connection to another heart. Give priority
to the heart closest to affording the purchase. Ordinary gift limits and the usual
cost, shields and growth allowance still apply.

Pending launches and local births come next. Among new pairs that can expand,
the heart with the most local territory gets help first
so it can reach the next level. Ordinary frontiers use the remaining allowance.

The back office groups descendants by landing. A first pair changes `settling` to `advancing`.
Earlier established colonies in the same family show `growing`. A recent attack shows `defending`.
Every qualifying parent can send a spore regardless of that history.

The checkpoint preserves the chosen parent, search sequence, destination, remaining time, parentage,
local nursery and growth direction. A pre-migration save starts a full waiting period. The server
cancels legacy relocation orders without spending energy. An older reader ignores the new flight
field on rollback. Planet transports [public appearance](../../../proto/void/v1/void.proto) and checks
the ordinary map transaction. The internal map protocol and database schema stay unchanged.

The continent index also measures the largest coordinate change along any land edge. Before searching
for an eight-tile repair, the world checks the XYZ bounds of each connected piece, including both
ends of live sea links. If nine land edges cannot span the gap, the organism skips that search.
Nearby pieces still use the ordinary shortest path and pay for every tile.

## Shared rehearsal

[Ops → Void rehearsal](../../backoffice/docs/ops.md#void-rehearsal) operates one room in each API process.
The room loads only geographic data, on demand. A waiting runner advances the match only after a manual start.
The event expires after six hours of play. A restart loses the room. Keep an operator and the invited players
on the same process. There is no failover, durable event log or job that can restart an extinct match.

- `void.v1.AdminService.GetVoidRehearsal` returns the state, the last two minutes of samples and 16 recent changes.
  `ControlVoidRehearsal` accepts `start` for bots, `prepare` for a paused invitation, then `players`, `tune`,
  `pause`, `resume` or `stop`. Every order quotes the current opaque revision. Accepted commands and terminal
  states rotate it. A beat leaves it valid. After a conflict or timeout read again before issuing another order.
  The initial group fixes the scenario (`outbreak` by default, or `channel`). The readout separates pending
  and connected filaments. The player frame carries the two tile IDs and the remaining phase of each strand.
- `void.v1.RehearsalService.GetVoidFront` and `StrikeVoid` require a [click token](sessions.md) and a separate invitation.
  They share one lock with the controller and clock. The front includes only public tissue and the caller's
  practice wallet. A read with the current version can omit unchanged tissue. A shot names the board, tile,
  growth beat and next accepted strike number. Stale, repeated, protected or paused hits spend nothing.
- A room admits up to 100 distinct accounts. Each gets 60 practice clicks, refilling by one tenth of a click
  per tick. The same account shares its wallet across tabs. Finishing discards the wallets and identifiers.
  The old invitation can read the terminal frame until another event starts. Only extinction credits victory.
- The [local launcher](../internal/void/internal/organism/lab/sandbox) exposes just these four handlers and their
  pages on a random loopback port. Its temporary operator key and separate browser cookies work only in the
  launcher. It loads no application secrets and opens no database connection.

## What a hit buys

- Ordinary tissue has two shields and a final hit. The heart stays covered while any adjacent tissue survives.
  Press a heart to see its current energy. The maximum appears when the heart is exposed or charging
  a spore. A covered heart costs nothing to inspect.
- **Energy is the heart's life.** Young and mature hearts use the same rule. A direct strike on an exposed
  heart or an Enclose hit on a covered heart drains one energy. A heart with 13 energy dies on the thirteenth
  hit if nothing changes between hits. The centre disappears immediately and reveals the flag underneath.
  Each neighbouring tile keeps its own shields.
- The same energy pays for repair, growth, reproduction and supply. A heart can spend down to one energy on
  emergency work. It will leave a breach open if closing it would kill it. Traps can take that last point
  during an attempted advance, before another heart or the next income payment can help.
- Every 1.5 seconds the engine assigns tissue to the nearest living heart through occupied neighbours. Ties
  go to the lower centre id. After the opening a world heart leaves each hit unhealed for four full beats.
  It can then repair up to four damaged tiles per beat. Each point costs one unit. Cores and embryos come
  first. A low reserve stops peripheral care without cutting off a branch. Rebuilding an adjacent lobe
  costs three units and uses the same grace period. A world heart can replace one per beat.
- When a world heart dies after the opening, three surrounding rings of ordinary tissue retract on the
  next pulse, or four during [flight and settlement](#dispersal-after-a-loss).
  Neighbouring living cores and funded embryos survive. The underlying flags reappear.
  The lethal strike counts once. Retraction gives no additional kills or player XP.
- A young heart holds up to 36 units and keeps 12 for emergencies. With 37 connected tiles, two full rings and a
  quiet core, it grows from 7 to 19 core tiles. Its capacity becomes 144 and it keeps 36 for emergencies.
  Each mature founder in a two-site outbreak starts with 48 energy. Maturing during play preserves the actual balance.
  A hit to the heart or its lobes pauses that heart's expansion, gestation and outer repairs for two beats
  in either control mode. A distant loss can still request support and delay growth while tissue heals.
  Only automatic defence lets a heart withdraw shields.
  Growth buys up to three armoured tiles per heart per beat. It favours compact edges and vacant land,
  and avoids newly liberated ground for 20 beats in the world and eight in smaller encounters.
  A new land tile needs two supported neighbours.
  A heart can replace its first lobe and a dead end with just one geographic neighbour can be filled.
- Each active pulse checks which occupied tiles would lose their last path to a heart after one cut.
  Even a wide patch at the end of a narrow neck cannot fund new land or sea expansion there. A heart
  inside that patch makes it independent. When possible, the supplying heart spends its growth on a
  second path around the neck. Links between hearts come first, followed by the largest dependent
  branch. Each alternate route costs one or two fully armoured tiles.
- Two surviving hearts on opposite sides of a cut try to rejoin over a shortest land gap of up to
  eight eligible tiles. They share three purchases per beat and each can fund at most one such rescue.
  Both ends can advance. A heart defending its core leaves the expense to the other end. A one-tile
  gap can be widened on the same beat. Supply resumes on a subsequent beat with a continuous route.
  These repairs use surplus above the emergency reserve and leave a freshly cut tile open for
  four beats in the world or one in a small encounter. Shields, traps, protected sites, containment
  and the rolling allowance still apply.
- A heartless fragment can strand up to nine units from its former supplier's surplus. Both ends work on
  one shortest route across at most eight unoccupied, eligible tiles. They buy up to three armoured tiles
  per fragment per beat and use spare capacity to widen contact. A severed cord can repair immediately.
  Replacing a freshly cut neighbour of a heart observes the same grace period, even from the fragment side.
  Repeated cuts do not redirect the route.
  Without a rescue the fragment dies after twelve beats.
- World outbreaks follow the [local birth rules](#local-reproduction). In smaller encounters
  a mature heart can start a brood at 182 locally supplied tiles after eight quiet beats.
  It prefers three full layers of surrounding tissue and can fall back to two or one.
  Existing eggs stay where they were planted. The egg costs 30 units, funded from surplus over multiple beats. Under attack
  it keeps prior investment. After a distant loss, an egg within three units of birth can still receive
  energy unless its supplier is defending its core. An isolated egg can finish from stranded energy. Rehearsal hearts start with 15 energy. Destroying an egg loses its investment. Without a living heart
  or viable egg, the remaining tissue collapses on the next beat.

## Activity and calibration

In the world adapter, only accepted human clicks anywhere on the world feed the Void, including strikes. In a
rehearsal the inputs are simulated clicks and accepted practice strikes. Empty tabs, refusals, passive
charge effects and the Void's own actions add nothing. The short exponential average has a five-second half-life
and falls to zero after four empty beats. Approaching zero stops new income and expansion. Existing reserves
can still fund repairs and rescues. The long average has a 72-hour half-life. Before launch, a minute containing paid clicks triggers a checkpoint
of the reference rate. A quiet world produces no repeated writes. The event freezes that reference at launch
so a fight cannot change its own reference rate.

```text
reference = 4.8 clicks/s in the lab (12 linked players spending 0.4/s each)
share = 0.40 for outbreak, 0.41 for the older campaign
global income per beat = 1.5 × share × reference × (short average / reference)^0.90
```

In regulated events, multiply that income by `effective / 100`. Base power is a whole percentage from
10 to 300. The engine baseline is 100%, and the live panel proposes 175% for a new event.
At typical activity and 100%, a world outbreak earns 0.40 energy per accepted
click. A saved event retains the operator's percentage and all stored energy. On restart the server
recalculates the growth allowance using the saved rolling lows, so growth already spent still counts.
The back office echoes `controls.max_strength` when sending settings. Pause, resume and stop do not
take a power setting.

All living hearts divide that budget, retaining fractional credit. With six neighbours the supply limit
is four units per beat when young and nine when mature, multiplied by the same income factor. Each
missing link removes one sixth of this capacity. Each connected tile outside the core and embryos can
collect at most one unit per beat. Income lost to disconnection stays lost.

After the world network activates, a hit to the core, a lost tile or a fresh wound on connected
tissue reduces that heart's collection by one quarter during the four-beat repair delay. Hits
can renew the delay. They never multiply the penalty. This gives attacks on the edge an effect
before the first heart dies. The lost income stays local, with no change to stored energy or to
the other hearts' shares.

**Energy transfers** share 60% of the current global income rate, up to six units per beat.
Only the fractional remainder carries across beats and restarts. Unused whole units expire. At
zero activity there is no aid. A transfer always debits a donor. The world uses the
[colony rules](#reinforcing-a-colony) after the counterattack. Mature hearts then save 36 before
ordinary expansion, in both automatic and manual modes. The growing number of hearts never
multiplies the allowance or concentrates everyone's bonus income on a wounded core.

During the counterattack and in smaller encounters, a wounded heart can draw up to two units per
route on up to three routes. In this phase automatic outbreaks above 100% effective power also
redirect some fresh bonus income towards threatened cores. Each contributor keeps at least its
unboosted share and at least half the available rate. Before the world network takes over,
automatic outbreaks hold 72 energy back from ordinary expansion.
With at least 37 connected body tiles, a threatened or depleted mature heart can spend up to three
energy per beat to finish its most advanced embryo once it reaches 20 of 30 units. The parent always
retains at least one unit. After a cut, an embryo can only use its fragment's stored sap.

A bare heart or one with only its own lobes gets no fresh energy, even at 300% strength. It can still pay to
regrow lobes, but they cannot pay for themselves. One restored link to a large body carries at most a sixth
of the full rate on the next beat. Existing energy from a reattached fragment, a living donor or reclaimed
shields is still limited to what the connected tissue actually holds. Reproduction adds a store and another
active front without multiplying income.
The sublinear exponent makes the cost per click fall as more players engage. The 40% share sets the
energy budget. Heart survival also depends on attack timing, existing reserves and the paths to donors.

### Eruption trials

Run `npm run void:study` in `apps/frontend` to rebuild the 5,100 trials and the interactive report.
The matrix covers 2,000 trials with and without corrections, 1,000 delayed interventions, 1,500 initial
power trials and 600 longer runs. Each series shares seeds with its controls. An individual replay from
`apps/backend` uses the following command.

```sh
go run ./internal/void/internal/organism/lab/simulate -scenario outbreak -seed 8101 -runs 1 \
    -players 25 -effort 60 -style focused -pattern rally -seconds 135 -retune 6=200
```

`seconds` and `limit_seconds` include the 15-second wave. The first loss of a heart, first response,
`area_30s` and `retune_after_s` use the combat clock. `retuned` is false if combat ended before the order.
The report keeps these runs in the denominator. `max_rise_30s` checks the rolling increase at beat boundaries.

For a quick two-continent replay, use `-seconds 195 -seed 33201 -runs 9 -players 25 -effort 40,60,100
-style focused -pattern rally` with the outbreak scenario at default power. Before recalibration, with all 25 players focused,
the median clear time was 97.5 seconds of combat across those nine scripts. Five of nine groups at 60%
and none at 40% cleared within three minutes of combat. These are deterministic examples. They exclude
real reaction times, bonus use and coordination.

To check sustained growth across many rolling windows, run two hours of combat with 25 players
spending all their clicks elsewhere. Before recalibration the native and WebAssembly engines reached
4,489 occupied tiles and 36 hearts at normal power. Both accepted 72,004 world clicks. The largest
rolling 30-second increase was 41 tiles. In the browser run the Calais link arrived at 26 min 18 s.

```sh
go run ./internal/void/internal/organism/lab/simulate -scenario outbreak -seed 8101 -runs 1 \
    -players 25 -effort 0 -style mixed -pattern steady -seconds 7215 -strength 100
```

### Campaign trials and player profiles

From `apps/backend`, run a short sample or repeat the validation sets. The commands write one CSV record per
match, stop on extinction and keep the original time limit in each row.

```sh
pkg=./internal/void/internal/organism
go test -tags testing "$pkg/..."
go run "$pkg/lab/simulate" -players 12 -effort 20,40,60 -runs 2 -seconds 120
go run "$pkg/lab/simulate" -runs 100 -seed 3001 -seconds 480 -pattern steady,sessions,rally -style scattered,mixed,focused > /tmp/void-8m.csv
go run "$pkg/lab/simulate" -runs 50 -seed 3201 -seconds 1800 -pattern steady,sessions -style mixed > /tmp/void-30m.csv
```

The separate `campaign` exercise starts with three mature hearts on 507 tiles. The two-continent
outbreak uses the Earth 2 terrain around both landings. In the lab
a non-Void click consumes a player's bank and contributes to activity without simulating an entire PvP game.

- **Steady** starts with small balances, staggered bursts of 3–11 clicks and a warm global rate.
- **Sessions** distributes initial balances across 0–60, staggers arrivals and keeps one goal per visit.
  Visits last about 25–120 seconds with 10–70 second breaks. One in four simulated players refills at
  the slower guest rate of 0.2/s. The rest refill at 0.4/s. The guest share and visit lengths are assumptions.
- **Rally** opens with full banks and a coordinated fraction committed to an initial 60-click burst.
  Subsequent bursts choose again. This tests a concentrated opening.
- **Scattered** picks a random exposed tile, then stays nearby. **Focused** prioritizes vulnerable embryos,
  cores and damaged cells. **Mixed** aims deliberately one time in three. The scheduling and targeting
  random streams are independent so the same seed gives each strategy comparable opportunities.

`effort` is the requested participation. `strikes / clicks` measures what players actually spent.
`final - initial` is the net territory change from the Void's perspective. `saved` counts direct liberations,
including a repeat if the Void regrew. `won` means players removed every occupied tile. `start_units` and
`final_units` include remaining tissue health, stored energy and egg investment.

### What the older campaign trials showed

These historical results predate the change to energy as the heart's only life pool.
The two long commands above produce 8,100 eight-minute trials and 900 thirty-minute trials. Each setting uses
the same seeds as its peers. Tuning used different seeds. At 12 players with mixed targeting, each row below
averages 50 half-hour trials. Actual effort pools paid strikes and clicks. Early victories keep a final size
of zero. A negative change means players pushed the front back.

| Spending | Target | Actual | Mean change from 507 | Median change | Human wins |
| --- | ---: | ---: | ---: | ---: | ---: |
| Steady | 20% | 19.8% | +520.2 | +522 | 0/50 |
| Steady | 40% | 39.8% | −4.7 | +4 | 0/50 |
| Steady | 60% | 60.0% | −507 | −507 | 50/50 |
| Sessions | 20% | 20.7% | +449.7 | +437.5 | 0/50 |
| Sessions | 40% | 40.1% | −26.1 | −8.5 | 2/50 |
| Sessions | 60% | 58.8% | −496.2 | −507 | 47/50 |

Target selection matters. In the eight-minute session trials with a 40% target, focused attackers cleared the
same three hearts in 10/100 games at five players, 50/100 at twelve and 96/100 at twenty-five. The targeting
model can see every exposed tile and the energy of each heart. It is an upper bound on coordination.

The most brittle opening was a synchronized rush with full banks. In the 25-player rally with 10 focused
attackers, all 100 groups cleared three hearts, with a median time of about ten seconds. Changing starting
conditions is a manual lever. Six hearts also start with almost double the area and reserves. They still
divide the same income. In a separate set of 40 matched trials, 40 groups cleared three hearts within 30
seconds, compared with 9 for six hearts. With 15 focused attackers all 40 groups cleared even the six-heart
opening within 30 seconds. Adding hearts alone cannot guarantee an event length.

The 640 opening checks can be repeated with these settings. The initial number of hearts is in
`initial_hearts`. To inspect one run in the browser use [the replay parameters](../../frontend/docs/void-art.md).

```sh
for n in 3 4 5 6; do
    go run "$pkg/lab/simulate" -hearts "$n" -seed 4101 -runs 40 -seconds 120 -players 25 -effort 40,60 -pattern rally -style focused > "/tmp/void-rally-$n.csv"
    go run "$pkg/lab/simulate" -hearts "$n" -seed 4101 -runs 40 -seconds 120 -players 25 -effort 40 -pattern sessions -style focused > "/tmp/void-session-$n.csv"
    go run "$pkg/lab/simulate" -hearts "$n" -seed 4101 -runs 40 -seconds 120 -players 12 -effort 40 -pattern steady -style mixed > "/tmp/void-steady-$n.csv"
done
```

## Binding the world adapter

The [live adapter](../internal/void/internal/live/loop.go) owns a [front](../internal/void/internal/organism/world)
for one board epoch. A frozen map or an arena suspends its 1.5-second clock. The arena saves its own map.
Returning restores the world and its stored organism together. A wipe or carry clears the event.

1. `ReadOccupation` reads the epoch, accepted batch, operator revision, paid activity and ordered impacts.
   The advance bit marks player placements in the same journal as hits. The adapter replays each
   paid action once in order. A purchase invalidates a speculative pulse that missed the new land.
   A new controller loads its private checkpoint. The first active read or preview gets one packed array
   of site facts. A cursor then limits updates to changed sites, including armed and disarmed hazards.
   No account data crosses this interface.
2. Void replays new impacts once, computes the next beat off the tile lock and proposes one batch.
   A tile carries a local limit on covered neighbours. Void sets five for tissue and zero for a heart.
   Planet rechecks the count when charging a hit. Paused and emerging occupations reject every hit.
   Void opts its sites into enclosure damage, which can reach the covered cells inside the wall.
3. [`ApplyOccupation`](../internal/planet/internal/clicks/inmemory_tile_storage/occupation_apply.go)
   checks the epoch, base batch, impact prefix, eligibility, defences and trap costs before changing anything.
   A hit on an energy source or a conflicting change rejects the proposal. Independent late hits remain
   visible and carry over as a journal on the new checkpoint. The controller makes at most three attempts
   per beat or order. A lost reply forces a fresh read before further work. A repeated batch returns
   the receipt without spending another shield.
4. Planet publishes the map change and stores the accepted checkpoint alongside the visible occupation.
   An admin command flushes before replying. A competing command or a new event invalidates the operator
   revision. [The integration tests](../internal/planet/internal/clicks/inmemory_tile_storage/occupation_loop_test.go)
   compare identical strikes with the synchronous simulation, including a restart between beats.

- **Opening.** `GetWorldVoid` with `preview` plans the ten beats on the local copy. Each automatic front samples
  eligible sites, preferring fewer claims. A pin searches in distance order out to 75 km, testing up to
  12 candidate plans per front. An exact tile ID never moves. Confirmation uses the previewed tile IDs
  and rechecks them. The preview reserves nothing. Actual expansion checks the ground
  again on every beat. Capitals, locks, active viruses, mines and traps are excluded. Automatic placement
  prefers an unshielded core. The preview counts both claimed and shielded tiles. During combat the
  ordinary shield cost applies to every advance. Claims carry no
  acquisition time, so recent ordinary claims do not have a guaranteed grace period.
- **Clicks.** The [click decorator](../internal/planet/internal/clicks/usecases/click_usecase/occupation_click/usecase.go)
  counts successful, paid ordinary clicks. [Strikes](sessions.md) go through the same authentication,
  country and refusal checks. A strike has a world opening version and a cell's birth beat. The tile lock protects
  target validation, the single click debit and damage. An out-of-date target cannot attack a flag. Each accepted
  strike counts once for activity and earns no PvP take. The [nine bonuses](charges.md#fighting-the-world-void)
  use their existing inventory. Bonus damage increases the operator's hit count without increasing the
  human activity estimate. Only directly paid clicks contribute to that estimate.
- **Activity on the map.** During an invasion Planet passes the controller up to 16 recent
  paid tile IDs per pulse. Each committed beat keeps at most two of those IDs and the latest
  strike in a [40-beat ring](../internal/void/internal/organism/activity_trail.go). There are
  no account IDs in this sample. A region counts at most once per beat. The sample guides
  shoots, replacement births and landing sites without increasing click income.
- **XP and titles.** Each successful direct strike earns [1 XP](levels.md#what-gives-xp) and counts once
  toward the account's Void titles, even at a rally discount.
  Hits on shields and hearts count equally, so several players can share the work on a tile. The last
  hit gets no extra credit. Refusals, bonus damage and both practice modes give none.
  The map flush saves the hits by account in `planet.void_strikes` and queues each new lifetime total
  as `VoidStruck` in the same transaction as the checkpoint. Only one flush runs at a time. If the
  commit reply is lost, the retry keeps its batch ID and adds only hits beyond the saved batch count.
  Totals survive a map reset. Forgetting the account clears its pending hits and saved total.
- **Streaks.** The first paid strike or supporter placement of an account on a UTC day is told as `VoidPlayed`, through the
  outbox of the flush that saves it. Either side then counts as a [day played](progression.md#the-days-played), though it
  takes no tile. Bonus damage and refusals tell nothing. The last day told is only in memory, so a restart tells the day
  again and the receiver ignores it.
- **Ownership and scoring.** A covered claim remains in the tile store. A claim, charge, move or province lock
  cannot change it. Occupation immediately subtracts from country, province and landmass holdings. Liberating the
  tile or stopping the run restores the counts. As in [daily scoring](scoring.md), a flag at zero held tiles drops
  out of the ranking. A loss today reduces both held and daily gain. An occupation already present at the daily
  cutoff reduces held without deducting the loss a second time. A later recovery increases that day's gain. Completed
  scores, PvP transfers, individual take counts and season titles are untouched.
- **Publication.** A map write sends changed cells, freed IDs, sprung defences and any replacement set of filaments in one
  [versioned event](map-version.md). The map's `OccupiedTile.hp` is the remaining resistance. For a heart this is
  its energy, with `energy_capacity` giving the maximum. Spending and income update even a covered heart.
  The game combines `planet.v1.Occupation` with `void.v1.Outbreak` and `void.v1.Tissue` only for kind `void`.
  The `contracting` flag identifies a heart that converted shields on the latest beat of an active defence.
  A beat with no visible change advances only private state. Each `GetMap` range includes the
  relevant cells beside its regular flag data. The first range holds the complete route list. Area zero removes
  the overlay. Strictly separate versions per site keep a late read of an owner from reversing a streamed hit.
- **Recovery.** [The existing `planet.world_void` row](../internal/planet/internal/clicks/inmemory_tile_storage/occupation_persistence.go)
  stores the controller checkpoint, surface, paid clicks awaiting the next beat and ordered impacts together.
  A restart loads the surface immediately. The next controller read restores the private state and replays
  only the pending impacts without charging players or awarding XP. A legacy row holds just the private
  checkpoint. Planet protects its occupied IDs until Void republishes the same footprint, without a beat.
  Failed writes become dirty again. No time passes offline. New epochs invalidate old hit targets.
- **Crossing compatibility.** The old checkpoint numbered launch groups and strands by their position in
  the chart. Changing one bridge can shift many later indices. The world matches groups by their original
  two anchors and strands by their own endpoints. A retired route disappears without transferring its
  charge or moving its tiles. The `Coastal` field holds the current routes. The original fields keep
  the shared routes in their old slots. This compatibility concerns the private checkpoint only.
- **Limits.** Real-time age and effort estimates come from the server. No user identity is included in the Void
  layer. There is no fixed territory cap, automatic season loss, automatic victory award or automatic restart.
  A global defeat without titles would need a separate decision and a path around the ordinary
  [finale awards](season-titles.md). Stopping an event simply returns the land.

## Release and recovery

1. Run the [local world test](../../frontend/docs/void-art.md#play-on-a-local-world) first. Deploy the API, generated
   clients and [Caddy routes](../../../deploy/vps/caddy/Caddyfile) together. The public route
   `/void.v1.RehearsalService/*` serves the invitation. `void.v1.AdminService` stays private. No SQL
   migration is required for the module split. The [backend workflow](../../../.github/workflows/deploy-backend.yml)
   and the Workers for the [game](../../../deploy/vps/README.md#the-games-worker) and
   [backoffice](../../backoffice/docs/deploy.md) deploy independently. Wait for all three before starting an event.
2. The [game reloads on restart](../../../docs/reload-on-restart.md). Refresh the backoffice by hand
   and use the matching client builds. In
   [Ops → Void · live map](https://backoffice.clickplanet.lol/#/worldVoid), verify the target board and
   preview again. Check that the season is still playing and no switch, reset or arena is imminent. Use
   [the live controls](../../backoffice/docs/ops.md#void-on-the-live-map).
3. For an immediate hold, pause. This keeps land occupied. To restore holdings, stop and confirm that the area
   returns to zero on a fresh page. If a command times out, reread the status before deciding what to do next.
   Neither operation changes an already recorded score.
4. Restarting this release resumes a live or paused event. For a downgrade to the immediately preceding
   Planet-hosted version, **stop the invasion and verify zero area first**. Stop the API, take a backup
   and run the following once offline. It unwraps only the idle format, preserving the old private snapshot,
   including the activity history and strike totals. Pending idle clicks since the last pulse are discarded.
   A paused or still-active world cannot match the prefix. If no row changes, verify that the row is absent
   or already in legacy format before starting an older binary. Restore the matching clients as well.

```sql
UPDATE planet.world_void SET state = substring(state FROM 17)
WHERE map = 'world' AND substring(state FROM 1 FOR 7) = convert_to('CPIDLE1', 'UTF8');
```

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

The Void has no flag, player account, allegiance, stake or donation path. Anyone may strike any exposed tile
regardless of their own position or country. There is no minigame. The experiment ends when all tissue is gone.
A new invasion requires a fresh manual start. There is no fixed territory cap. An ignored invasion can keep
growing into reachable land while other players spend clicks. The rehearsal only has its local board. Filling
it has no effect on a season.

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

1. A calm heart pays three units of surplus for each bud. Each uses one of its three ordinary growth
   purchases that beat. While preparing the crossing, it widens the shore inland to give new anchors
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

The world event opens on **one tile**. The operator chooses one to five fronts. The default preview
finds two separate land bodies with room for 400 connected tiles and six mature hearts apiece.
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

**Contraction** happens after income and before supply on each active beat of an automatic defence. Every
mature heart can convert up to 13 shields into as many units of energy, limited by its remaining capacity.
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

## Heart migration

Only a world outbreak can [move a heart](../internal/void/internal/organism/migration.go).
After the opening and counterattack, the clock counts 120 active beats (three minutes) before trying
the first move. It restarts on landing. A failed search or interception costs 40 beats before another
attempt. The whole organism gets one flight at a time. Idle play, containment, pause and automatic
braking hold the clock. Emergency defence cancels a flight. A move has zero net growth, so an exhausted
growth allowance alone does not stop it.

- A mature, well supplied heart needs a companion from its own colony and at least 112 tiles in that
  colony, enough to move 37 and leave 75. Its three rings must be intact and free of embryos and
  other hearts. A connectivity check before launch and again on arrival rejects departures that
  would strand any attached tissue.
- The event seed chooses a range before [sampling open ground](../internal/void/internal/organism/world/continents.go).
  Four in five seed values choose a regional hop (about 900–2,400 km on Earth), including across straits.
  The rest seek a different large landmass about 4,100–9,000 km away. A departure from Antarctica
  always seeks another landmass outside Antarctica. The search compares up to 32 candidates among
  2,048 probes, keeping clear of existing colonies. The opening still uses its own placement rules.
- The heart gathers for 12 beats and flies for six. During both stages it stays connected to the
  original map. A hit on any of its 37 tiles or on tissue it supplies interrupts the move. The heart
  spends and collects no energy in transit. Clicks and bonuses still hit ordinary targets.
- On the final beat all 37 landing sites have to be free of other tissue, shields, traps, mines,
  capitals and locks. The map commits departure and arrival together. The former claims resurface
  without liberation credit. The same heart arrives with its reserve and fractional credit intact.
  A fresh birth stamp prevents a stale strike from hitting a returning heart. Combat stays open.

The [new colony](../internal/void/internal/organism/colony.go) steers its paid expansion along a
[broad shoot](../internal/void/internal/organism/shoot.go). Each step fills a three-ring disk before
the next. The first tip lies six land steps away, leaving room to move three rings without taking
the neighbouring heart's two-ring core. A fully covered tip can start gestation at 75
locally supplied tiles. The ordinary cost of 30 energy and birth reserve of 15 still apply.
A colony down to one heart uses the same short shoots to raise a replacement. Colonies with a
pair steer three in ten purchases along legs of eight steps. A cut, blocked site or failed
direction leaves the normal growth and defence rules in charge.

Each opening site has its own line of colonies in landing order. Every survivor can grow and
reproduce within the same world budget. Only the newest survivor in each line can send a flight,
once it has its own pair and enough land. In the back office, a new colony is `settling` until
its first pair. The latest established colony is `advancing`, older ones are `growing`, and a
recently attacked colony shows `defending`.

### Reinforcing a colony

[Reinforcement](../internal/void/internal/organism/colony_aid.go) follows the line of living
colonies. It needs no bridge on the map. A hit anywhere on a receiving colony cuts incoming aid
and onward transit for eight beats (12 seconds). Every beat the organism checks again for a calm
receiver with a collecting body and six intact links around a heart. A living, cut-off colony
blocks the route. If it dies, the survivors reconnect in landing order. No aid builds up during
an interruption. Reinforcement stops during inactivity, containment, pause, braking and emergency
defence.

- A mature, fully connected donor without recent wounds, damaged tissue or eggs keeps its growth
  reserve and at least a quarter of its remaining fresh income. Up to a quarter can feed intermediate
  colonies and the rest of the offer can reach the newest accessible descendant. Unused income stays
  with donors. Nearby donors pay first. A colony below two hearts or 112 tiles can give only from a
  heart above 75% capacity.
- When growth is allowed, one such rich heart can also spend one stored unit on a rebuilding
  descendant. The poorest eligible receiver gets priority. The limit is **one unit per beat worldwide**.
  Both kinds of aid fit within collection capacity and stop at one beat of ordinary expansion
  (nine units) above the receiver's growth reserve, including fractional credit.

The private checkpoint retains the destination, remaining time, parentage, directional growth and
recent pressure. A pre-migration save starts a full waiting period. Existing waits are capped at
120 beats. Flights keep their target and progress. Five-step shoots that completed a row finish
their original path. Earlier orders re-aim while keeping all purchased tissue. Six-step shoots use
an optional field that a rollback can ignore and re-plan. The original launch pins remain
unchanged. Planet transports the [public appearance](../../../proto/void/v1/void.proto) and checks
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
  Press a heart to see its current energy and capacity. A covered heart costs nothing to inspect.
- **Energy is the heart's life.** Young and mature hearts use the same rule. A direct strike on an exposed
  heart or an Enclose hit on a covered heart drains one energy. A heart with 13 energy dies on the thirteenth
  hit if nothing changes between hits. The centre disappears immediately and reveals the flag underneath.
  Each neighbouring tile keeps its own shields.
- The same energy pays for repair, growth, reproduction and supply. A heart can spend down to one energy on
  emergency work. It will leave a breach open if closing it would kill it. Traps can take that last point
  during an attempted advance, before another heart or the next income payment can help.
- Every 1.5 seconds the engine assigns tissue to the nearest living heart through occupied neighbours. Ties
  go to the lower centre id. A heart can repair up to four damaged tiles per beat after a full beat of grace.
  Each point costs one unit. Cores and embryos come first. A low reserve stops peripheral care without cutting
  off a branch. A recent core breach can be rebuilt for three units per lobe, one or two lobes per beat.
- A young heart holds up to 36 units and keeps 12 for emergencies. With 37 connected tiles, two full rings and a
  quiet core, it grows from 7 to 19 core tiles. Its capacity becomes 144 and it keeps 36 for emergencies.
  Each mature founder in a two-site outbreak starts with 48 energy. Maturing during play preserves the actual balance.
  A hit to the heart or its lobes pauses that heart's expansion, gestation and outer repairs for two beats
  in either control mode. A distant loss can still request support and delay growth while tissue heals.
  Only automatic defence lets a heart withdraw shields.
  Growth buys up to three armoured tiles per heart per beat. It favours compact edges and vacant land,
  and avoids newly liberated ground for eight beats. A new land tile needs two supported neighbours.
  A heart can replace its first lobe and a dead end with just one geographic neighbour can be filled.
- Each active pulse checks which occupied tiles would lose their last path to a heart after one cut.
  Even a wide patch at the end of a narrow neck cannot fund new land or sea expansion there. A heart
  inside that patch makes it independent. When possible, the supplying heart spends its growth on a
  second path around the neck. Links between hearts come first, followed by the largest dependent
  branch. Each alternate route costs one or two fully armoured tiles.
- A threatened heart can receive up to two units per living route on up to three routes per beat, subject
  to the [activity limit](#activity-and-calibration). The engine greedily finds shortest routes, excluding
  intermediate cells already used. Supply is settled on that beat.
  The travelling pulse shows the route. Cutting it stops subsequent deliveries. Two surviving hearts
  on opposite sides keep circulating locally and try to rejoin over a shortest land gap of up to
  eight eligible tiles. They share three purchases per beat and each can fund at most one such rescue.
  Both ends can advance. A heart defending its core leaves the expense to the other end. A one-tile
  gap can be widened on the same beat. Supply resumes on a subsequent beat with a continuous route.
  These repairs use surplus above the emergency reserve and leave a freshly cut tile open for one
  full beat. Shields, traps, protected sites, containment and the rolling allowance still apply.
- A heartless fragment can strand up to nine units from its former supplier's surplus. Both ends work on
  one shortest route across at most eight unoccupied, eligible tiles. They buy up to three armoured tiles
  per fragment per beat and use spare capacity to widen contact. A severed cord can repair immediately.
  Replacing a freshly cut neighbour of a heart must wait one full beat, even from the fragment side.
  Repeated cuts do not redirect the route.
  Without a rescue the fragment dies after twelve beats.
- Outside a [covered migration tip](#heart-migration), a mature heart can start a brood at 182 locally supplied tiles, after eight full beats without losing a
  tile or taking a core hit. It prefers three full layers of surrounding tissue, then two, then one if
  necessary. The farthest eligible site wins within a tier. A coastline counts as an exposed edge.
  Existing eggs stay where they were planted. The egg costs 30 units, funded from surplus over multiple beats. Under attack
  it keeps prior investment. After a distant loss, an egg within three units of birth can still receive
  energy unless its supplier is defending its core. An isolated egg can finish from stranded energy. A new heart starts with 15 energy. Destroying an egg loses its investment. Without a living heart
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
10 to 300, initially 100. At typical activity and 100%, a world outbreak earns 0.40 energy per accepted
click. A saved event retains the operator's percentage and all stored energy. On restart the server
recalculates the growth allowance using the saved rolling lows, so growth already spent still counts.
The back office echoes `controls.max_strength` when sending settings. Pause, resume and stop do not
take a power setting.

All living hearts divide that budget, retaining fractional credit. With six neighbours the supply limit
is four units per beat when young and nine when mature, multiplied by the same income factor. Each
missing link removes one sixth of this capacity. Each connected tile outside the core and embryos can
collect at most one unit per beat. Income lost to disconnection stays lost.

**Local defence** requires a living route through tissue. It is separate from the calm-colony
[reinforcement](#reinforcing-a-colony) above. In regulated events, each wounded heart can receive energy
from other hearts at 60% of the current global income rate, up to six units per beat. The engine
carries only the fraction of a unit left after each beat, including across restarts. A burst cannot
change the allowance for previous beats. Unused whole units expire. At zero activity there is no aid.
Every delivered unit comes out of a donor's surplus. This keeps a large connected colony from
refilling a single target faster than a small group of players can damage it at low power.

In automatic outbreaks above 100% effective power, hearts hit in the core or lobes in the past two
beats get priority for fresh bonus energy. Each donor keeps at least its unboosted share and at least
half the available rate. The recipient's supply and storage capacity limit the transfer.
Mature hearts keep a fixed 72 units before buying ordinary land or sea crossings. Cutting power
cannot release that reserve for a burst of expansion. Repairs, aid and reproduction still have
access to it. Manual mode keeps the usual 36-unit emergency reserve.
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
- **XP and titles.** Each successful direct strike earns [1 XP](levels.md#what-gives-xp) and counts once
  toward the account's Void titles, even at a rally discount.
  Hits on shields and hearts count equally, so several players can share the work on a tile. The last
  hit gets no extra credit. Refusals, bonus damage and both practice modes give none.
  The map flush saves the hits by account in `planet.void_strikes` and queues each new lifetime total
  as `VoidStruck` in the same transaction as the checkpoint. Only one flush runs at a time. If the
  commit reply is lost, the retry keeps its batch ID and adds only hits beyond the saved batch count.
  Totals survive a map reset. Forgetting the account clears its pending hits and saved total.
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

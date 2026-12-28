# The Void

## Play on a local world

Run `npm run void:world` from `apps/frontend`. You need Go, Docker and the ordinary frontend and backoffice
packages installed. The command starts the API with fresh PostgreSQL and Redis containers and selects Earth 2
on an empty world. All addresses are local and the ports change each run. Keep the terminal open.

1. Open **Play** and pick a flag. Open the private **Operator** link in a second tab. Keep the full fragment in
   that link. It controls this temporary world. Claim a free tile, then choose **Give test bonuses** to
   restock every local player who has made a claim. This goes through the normal wallet limits.
2. Choose one to five fronts. Leave each site on **Automatic**, select **Pick on map**, enter coordinates,
   or choose **Tile ID** and use `79722` as the origin on this fresh board. Select **Preview eruption**.
   Check the resolved sites and held tiles. Select **Start live event** and confirm.
3. Open the leaderboard and choose **Void** during the protected first 15 seconds to see the outbreak.
   In combat the same shortcut cycles through exposed tiles on surviving fronts. Up close a pale slash means one hit left on
   ordinary tissue. At a distance the slashes merge into a glint. Press a protected heart to see
   its level, ability and remaining energy. The tip stays open until you tap elsewhere, move the map
   or lose the selected centre. Check the two steps below its name.
   At 177/180 tiles the first gauge should be amber and the timer paused. At 180/180 the gauge
   should show a green check and the timer should count down. A loss pauses the timer and preserves
   the time earned. Check that the next level, its ability and its actual heart appear together as
   the reward. At level 5 the single energy gauge leads to a level 1 heart and its landing size.
   A cooldown shows when the organism can try again. Only the launching heart gets the journey
   gauge and an arrival countdown. On the landing beat a green check confirms the new colony and
   the parent's current balance shows the cost. An interrupted trip never gets a check.
   When exposed, the heart shows its remaining life on a red meter. Both normal growth and
   damage spend energy, so the gap cannot tell you how many hits the heart took.
   Solid plum highlights the heart's local territory. The tally shares the tendrils' incremental
   counter and the membrane pass. It appears once the map read is complete and follows changes of
   supplier. A press needs no server request. An inward violet pulse marks a heart drawing energy
   from connected outer tiles.
   Each shield it absorbs leaves that tile one hit closer to liberation. Ordinary tissue never
   opens this tooltip. A protected heart costs nothing to inspect. Clear every adjacent tile to expose it.
   Tapping an exposed heart also strikes it. Each hit takes one energy and the last one kills the heart.
   Each accepted strike uses the game's click budget. A liberated tile shows its previous flag or returns
   to neutral. Other tabs see the same changes.
4. Try **Pause** during the wave, **Resume**, then **Block growth** in combat. **Stop live event** releases
   the remaining land. See the [operator guide](../../backoffice/docs/ops.md#void-on-the-live-map).
5. Try a spread on the edge from either side. An exposed neighbour loses one hit. An uncovered neighbour
   follows ordinary conquest rules. A virus can start on pale marks even above your own flag.
   With **Enclose** on, close a ring of visible tiles of one flag around a pocket within the size limit.
   All enclosed Void tiles take a hit, even the ones behind the front line. See
   [how all nine bonuses work](../../backend/docs/charges.md#fighting-the-world-void).
6. After the opening and counterattack, choose **Join the Void** from the leaderboard or flag picker.
   Confirm the temporary allegiance. Check that the locator still works, an isolated tap costs
   nothing and a neighbouring land tile takes one action. Tapping a friendly heart only inspects it.
   Pause to test an early exit, or stop the invasion to restore everyone's flag.
7. Ctrl+C stops the local services and removes their disposable data. Restarting creates a new world.

The normal deployed game uses its existing API, authentication and backoffice. The development launcher
supplies a local operator and a local session configuration solely for this test.

## Play the experiment

From `apps/frontend`, run `npm run void` with Go and the usual frontend dependencies installed. Open
`void/dist/ClickPlanet-Void.html` in a recent browser. The file travels on its own. It embeds the engine, fonts,
flags and a 6,623-tile region of Earth 2 around the Luxembourg border. It reads no account, game server or live
claims. Reloading discards the match. The regular site build has no entry point into the experiment.

1. **Éruption** opens on a single tile. Press **Déclencher l’éruption** to start a 15-second wave. The player
   can watch, pan and zoom. The first 507 tiles and six hearts are protected until combat begins. The chart
   button or R opens the live controls without pausing. The clock there starts combat at zero. Adjust power
   by 25 points, press the displayed power to reset to the 100% baseline, or choose **Max** for 300%.
   Power changes income and how quickly connected hearts can help one another. Try turning off
   corrections or blocking new growth. The desk shows the remaining growth allowance for the rolling
   30-second window. Total occupation can keep growing across windows. Pause stops the wave too.
   Ending the match clears the invasion.
2. **Premier contact** waits for the first valid hit. Hit one exposed black tile three times. Follow the gold
   shields inward, clear the lobes touching the heart and drain the centre's energy. The gold line below the tile
   count fills once per beat. The original flag reappears. Your
   liberation count is separate from the flag's holdings.
3. **Simulation** (the sliders on a phone) pauses the match. Try **L’artère** to cut the flow between two live
   hearts or **L’embryon** to race a birth. Both ends of a severed cord can reach back across the gap.
4. **Invasion** is the earlier campaign. It begins with three mature hearts on 507 tiles. Leave it running to watch the simulated
   players or join them. Vary their number, effort, targeting, spending pattern or speed. The report shows
   actual strikes and the territory under occupation. Changing the scenario, number of starting hearts
   (three to six) or spending pattern starts over.
5. **La Manche** starts as 24 filaments leave France. Open `void/dist/ClickPlanet-Void-Manche.html`
   directly to take your time before pressing **Défendre la côte anglaise**. The first volley reaches the
   English shore after four active beats (six seconds). Hit one gold ring three times. Its three segments
   show the armour left. Once a filament lands, either end breaks it. The wave button frames the crossing.
   Other passages can be narrower. The sea itself never accepts a hit.

A full bank can cut 20 fresh strands in a burst. To get help in **La Manche**, use **Simulation**, increase
**Effort contre le Void** and select **Coordonnées**. The default twelve pilots spend their clicks elsewhere.
Cut the last supply route, then watch for a rescue during the next 18 seconds. A heart that finishes growing
on the island can maintain its own tissue. Check the [rules](../../backend/docs/void.md#crossing-and-reconnection)
for the costs and timing. The main eruption and the older scenarios also use the crossings when they reach a shore.

Drag to pan. Pinch, scroll or use + and − to zoom. The target button or F frames the infestation. Space pauses.
Tall screens turn the region a quarter turn to keep a long artery within reach. **Premier contact** defaults
to solo. The other encounters default to twelve simulated players. A manually selected group size carries over.

## Rehearse with the operator panel

Run `npm run void:shared` in `apps/frontend` with Go and both apps' usual packages installed. It builds the
game and the [backoffice panel](../../backoffice/docs/ops.md#void-rehearsal) and prints a private loopback
address. Keep that operator address to yourself. Choose **Humans only**, **Invite players** and **Open player
view**. Press **Resume** after the players join. The invitation works on this computer only. To try two
wallets, open the player link in different browser profiles. Ctrl+C ends the server and forgets the match.

Choose **Channel crossing** as the starting point to rehearse the cut immediately. A group of twelve
steady players with zero effort keeps the clock moving while leaving the defence to the invited players.
With no active clicks, growth goes dormant. The shared rehearsal never spends a season click.

The invitation page `ClickPlanet-Void-Repetition.html` contains neither the WebAssembly engine nor the desk.
The server validates each strike and returns the player's practice balance. At most six taps wait behind a
strike. A stale target or an uncertain result clears the queue. The client polls again before accepting input.
An inactive tab stops polling and catches up on return. A session refusal can refresh the token once.

For a separately hosted test, build with `VITE_API_BASE_URL` and `VITE_TURNSTILE_SITEKEY` in the environment
of `npm run void`. Use the usual allowed game origin, [session configuration](sessions.md) and a single
API process running `void.v1.RehearsalService`. Set `VITE_VOID_PLAYER_URL` at backoffice build time to the complete hosted player page URL.
Only the invitation travels in the URL fragment. The local launcher explicitly clears the two game settings.
Neither build automatically uploads the player page.

## Study and replay

`npm run void:study` uses the native simulator and writes `ClickPlanet-Void-Eruption.csv` and
`ClickPlanet-Void-Eruption.html` to `void/dist`. Keep the game next to them to use the replay links.
Use `npm run void:study -- --report-only` to refresh the report from an existing CSV. The two-minute
survival curves include runs that ended before an operator could act. The second plot shows the mean and
the 10th to 90th percentiles of the final occupied area.

Run `npm run void:study -- --channel` for the separate 1,200 Channel trials. The command writes
`ClickPlanet-Void-Manche.csv` and `ClickPlanet-Void-Manche-Essais.html` to the same folder.
Keep `ClickPlanet-Void-Manche.html` alongside them. The report pairs replays with the same landing
count and first complete break when those runs lead to different outcomes after two minutes.

To replay a full-bank rush with an operator intervention, use
`?scenario=outbreak&players=25&effort=60&style=focused&pattern=rally&seed=8101&desk&retune=6%3D200`.
The wave starts immediately. At six seconds **of combat** the base power rises to 200% if the match is
still running. Tuning manually cancels this scheduled change. `strength=125` changes the initial power and
`auto=0` disables the temporary corrections. The growth rate limit still applies.

The [simulation notes](../../backend/docs/void.md) describe the assumptions and the server boundary. To replay a
specific trial, append its settings to the file URL, for example
`?scenario=campaign&players=12&effort=40&pattern=sessions&style=mixed&seed=3001&speed=10`.
Add `&pause` to inspect the opening or `&until=480` to stop on the simulator's eight-minute boundary.
The default seed is 42. A real strike changes the subsequent match.
The speed control changes simulated time, including recharge.

To see why the opening matters, try
`?scenario=campaign&players=25&effort=40&pattern=rally&style=focused&hearts=3&seed=4101`
and then change `hearts` to 6. The extra centres share one income from the start.

`npm run void:test` rebuilds the file and drives it with the existing Chrome runner at phone and desktop sizes.
It checks the campaign, eruption, crossing and a delayed intervention. To replay a coordinated Channel
attack, open `ClickPlanet-Void.html?scenario=channel&players=10&effort=20&style=focused&pattern=rally&seed=8601`.
Two of the ten pilots attack the Void with a full bank at the start. Later bursts can change targets.

## Art direction

**The infestation itself is the villain.** It should be frightening to see it reach a familiar place and hard to
look away as it takes hold. It clings to its host, spreads aggressively and multiplies. Its movements should feel
so coordinated that it could be alien technology. The film reference is the way the black symbiote in Spider-Man
sticks, stretches and envelops a host. Give the Void its own silhouette and behavior.

- **From orbit, infested land is pitch black.** The body reads as one continuous mass across the tiles it covers.
  Keep the interior black even in the light. Violet belongs only in sparse reflections on wet, raised edges.
  Avoid a purple fill, neon outlines or a glowing haze. Check the silhouette against the [dark sea](terrain.md).
- **Up close, show how it grips the land.** Fine tendrils reach ahead, find purchase and pull a viscous sheet
  over the flag beneath. The last strands stretch and snap as the land is freed. The same flag reappears.
  That reveal makes it clear the territory survived underneath.

The live [globe layer](../src/app/viewer/voidLayer.ts) joins the membrane and
[branching vessels](../src/app/viewer/voidTendrils.ts) in a single relief texture before lighting them.
Tendrils follow adjacent land tiles on the sphere. The first grasp leads the membrane onto a newly
occupied tile. Simultaneous rows advance from the nearest existing tissue. On a confirmed kill the tile
is immediately playable. The probes curl in, the membrane folds toward a surviving neighbour and the
last fibres snap back over 0.72 seconds. An isolated piece collapses in place. Regrowth cancels the
old animation. A loaded snapshot is already settled. With reduced motion,
the same cells, slashes and heart counters are visible without waiting for animation.

## Reading a living heart

The heart is exposed muscle. Give it a broad, uneven base, a heavy ventricle tapering to an off-center tip and
an arch of thick vessels above it. Smaller veins fork across the wet surface. The great vessels continue into
the tendrils, so the heart looks grown into the infestation. Keep the muscle nearly black, with sparse plum
reflections where it stretches. Avoid a central slit, paired folds, hard facets and metal plating.

The live globe reads the earned level from the heart's own tile. All hearts follow
[the same progression](../../backend/docs/void.md#heart-levels). The stages are recognisable in silhouette.

| Level | Anatomy | New ability |
| --- | --- | --- |
| 1 | Narrow ventricle with a single twisted arch | Growth and defence |
| 2 | Buds along the left atrium | Local births |
| 3 | Long swept feelers on one side | Sea crossings |
| 4 | Forked blue-violet arteries on both sides | Stronger aid |
| 5 | A high crown of hooked spines | Distant seeding |

The [local tissue count](../src/app/viewer/voidTendrils.ts) modulates each silhouette's size.
A cut can shrink it. Energy controls how full and wet the muscle looks. Neither changes its level.
A new heart starts at level 1 even when a distant founding gives it a full-sized energy reservoir.
Replays from before levels use the two original capacity bands to select a fallback shape.

The [five reliefs](../src/app/viewer/voidAnatomy.ts) share one texture. The globe draws all hearts in a
single batch of screen-facing quads because a close-up can exceed a phone GPU's maximum point size.
The tissue still uses points. Exposed hearts fit their own tile at every stage, and the armour slashes
of adjacent targets draw over the roots. No part of the drawing changes which tile a tap hits.

Repairs and reconnections draw on the energy that keeps the heart alive. Let players see that cost before they cut an artery.
The upper chambers tighten first. The ventricle then squeezes and twists, pulling the tip upward. The outgoing
vessels swell and a wave runs down the tendrils. As the reserve drains, the muscle fills less between beats
and the wave dies out closer to the heart. Keep the beat steady through a cut so a player can time the next
strike. The prototype uses one beat every 1.5 seconds.

Keep the occupied outline intact as the heart tires. A player should be able to judge the heart's condition and
the width of the surviving artery independently. Check whether two hearts with the same footprint and different
reserves are distinguishable on a phone, with motion paused and the numbers hidden.

## Seeding new hearts

On the world map, a parent pulses violet for 18 seconds before sending a spore along a great circle
for nine seconds. A broken line and a small hollow bud mark the destination during preparation. The parent and its
territory stay in place after landing. A direct hit on the parent or either of its two inner rings
interrupts the flight. The new heart and its protection appear together.

A [group transfer](../../backend/docs/void.md#group-transfers) follows the same route.
Five strands carry one pulse each for five hearts or two each for ten. Each traveller
gets one lobe on the destination marker. The departure heart can be an adult of any level.
Its tip shows arrival time and the group size, five hearts with 95 tiles or ten with 190.
Energy stays in the heading because no birth needs funding. Other hearts keep their own
objectives. The server confirms the move on landing. Until then all travelling
hearts remain at the source, where players can still attack them.

An [outpost reinforcement](../../backend/docs/void.md#reinforcing-a-colony) moves a single
adult in one update. The globe draws one short pulse along the route from the vacated
centre to the new heart. The destination is already in play. The pulse fades after
1.5 seconds and never plays on a full map read or with reduced motion.

Inside a colony a hollow three-lobed mark shows the next nursery. Its centre fills with the paid
gestation progress. On exposed tiles the hit marks take priority. The mark shares their draw pass
and works without animation. Tapping the parent shows its energy and the [path of any incoming
support](#supply-between-hearts).
No new screen elements appear during ordinary play.

The leaderboard's **Void** button frames both ends of a planned flight and then cycles through surviving
fronts. Seeding never moves the camera by itself. With motion reduced, the route appears in full.
A spore cannot be clicked and creates no bridge. The
[seeding rules](../../backend/docs/void.md#heart-migration) apply on full worlds only.

## Selective healing

Under pressure the heart can direct repairs to vital arteries and suspend care elsewhere. Show the pulse
continuing down the supplied path at a fork. The other branch stays attached and black, with its remaining
shields intact. Damage there persists until care resumes. Switching priorities alone never severs a branch,
kills tissue or releases land. Reconnection attempts begin only when the last physical path is cut.

## Maritime filaments

Anchor the cord to the actual edge cells. Gloss moves along its black skin, with fine feelers on the
approaching tip. The issuing cell remains clickable throughout. Drawing a tip over a distant flag never
makes it clickable early. Hover an anchor to highlight its route and the matching end. The missing
strand vanishes on the authoritative cut even if its other endpoint is still occupied.

## Supply between hearts

When the selected heart receives energy, follow the pulse back to the paying heart. Connected
hearts use a vein along a shortest living path, including established bridges. A transfer across
separate bodies uses a tentacle along the surface of the globe. This visual link carries no tiles
and grants no supply path. If an endpoint disappears or a route is missing, hide the line. The tip
shows the current balance. It never needs a list of transfers.

The map uses the server's donor and connection for the latest pulse. Only the selected recipient
draws the link. Turning on reduced motion leaves the donor and route visible without animation.

## Ideas to test

Try a moment of stillness before distant tendrils all tighten on the same beat. Let the player recognize one
organism through that shared gesture. Give the embryo a smooth, taut surface so players can tell it apart from
the branching vessels of a mature heart in a still frame, including when the [globe is idle](render-on-demand.md).

On a phone, check that a player can find the exposed edge, judge the remaining armor and spot a forming embryo.
Put precise hit counts where the player is aiming so the rest of the mass can stay black.

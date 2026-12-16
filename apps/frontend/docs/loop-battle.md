# The loop battle (`src/app/minigames/loop/`)

**A paper.io-like match, for testers only: a bot round played in the browser alone, and a server match.** It is the lab `apps/battle-lab-loop` (round
5.1) moved into `/play`, with its numbers unchanged. How it is entered and what it shares with the page:
[Minigames](minigames.md#the-loop-battle-testers-only-browser-only).

## The battle has its own tiles

- **Battle tiles are not world tiles** (the owner's call, 2026-12-12: no rule binds them). The battle lays its own hex
  grid over the province (`province.ts`), `density` small hexes across one world tile. The grid follows the
  world lattice's angle. Each battle tile takes the land or sea, and the province, of the world tile under its centre, read with ClickPlanet's
  own lattice lookup (`cellOf`, `tileAt` in `packages/globe`): the province keeps its real shape and coast. "Tile" in
  this doc means a battle tile.
- **The density follows the players, not the province** (`provinceFor`): each player gets about 1,600 battle tiles
  (gear: tiles per player), so density = √(players × 1,600 / the province's world tiles), corrected once after the
  build. The camera (tiles across the screen) and the speed (tiles a second) are fixed in tiles, so the screen speed,
  and the time a loop of a given share of one's land takes, are the same on every map. Round 3 fixed the density at 4:
  Ohio and Iowa had 1.8 and 2.5 times the small map's tiles a player, and the owner: "as soon as you reach medium it starts being bad, it becomes too long
  before you meet your neighbours". A faster plane on big maps was the other idea: it changes the feel from map to map.
  The density may go under 1 (tiles bigger than world tiles) on a big province with few players.
- Homes, their radius and every rival distance are in battle tiles too (round 3's in world tiles grew with density).
- **The board is the page's own `earth-2`** (`boardOf("earth-2")`), whatever board the globe plays, read with the
  package's loaders (`world.ts`). The map is flat (gnomonic, centred on the province), in battle tile units,
  z up; only the province's largest piece is played. Two tiles touch when they are lattice neighbours.
- **The province's outer edge is a wall** the head slides along, drawn as a light band on each hex side the battle
  cannot fly past. A loop's fill floods from the outer edge (tiles next to ground the grid's rim reaches without crossing
  the province); a lake's shore is a wall but not an edge, so a loop round a lake still takes its shore.

## The ground is the background, the actors the foreground

Round 3's loudest thing on screen was the ground: full-colour flags as a mosaic of small hexes, France and Italy's
whites blending (the owner: "impossible to see where each territory starts and finishes"). Round 4:

- **Each player has one colour of their own**, far apart in hue (`IDENTITY` in `view.ts`, `packages/ui` tokens): blue
  for the player, then yellow, green, magenta, red, cyan. It marks their border, trail, plane, ground ring, small-map
  land, score bar and arrows. Flag colours could not do it: two flags often share a colour (white, red).
- **A territory shows its holder's flag big and muted**: one flag, sampled at each pixel over the box of its land and
  at least 30 tiles wide (more than the close view's 18), so it reads as one flag, never as a pattern; half the
  saturation and contrast, then 32% of the holder's colour over it: two whites stay apart far from any border.
- **A line in the holder's colour along each territory's edge**, 3.5 CSS pixels, inked where it meets the outside. Each
  tile's state sits in a texture laid out as the lattice, so a pixel near a side reads its neighbour's.
- **Neutral land is plain**: the terrain colours, less saturated, a step into the haze, a faint hex edge left so the
  ground still runs past.
- **The trail is solid paint, raised**: the holder's colour, a lit top, a darker side to the south and an inked edge
  (round 3: stripes, hard to see on a flag).
- **The planes pop**: the body in the holder's colour with a dark outline (its shape pushed out, drawn from the back,
  2 CSS pixels at any zoom), and a ring on the ground under it, white for the player's own.
- The gear's "player colours" off brings back round 3's look, to compare.

## The battle draws its tiles itself, with the game's look

- ClickPlanet's territory shader finds each pixel's tile along the camera's axis: it needs an orthographic camera, and
  with no perspective the ground never rushes past (the owner's "uncanny"). So the battle no longer draws with the
  globe: `ground.ts` draws every tile, the province and 60 tiles of ground round it, as one instanced
  hexagon: one draw call.
- The look is the game's: its terrain colours, each flag laid whole over the box of its holder's ground (the game's
  painted map). Ground outside the province is a step further into the haze. The far ground fades into a light haze:
  the depth of the view.
- The trail is sprayed in drops from the plane's tail, and blinks white when a rival is near.
- The 3D objects are round 2's, from three.js primitives (`stage.ts`): the planes with the game's flag
  atlas on the wings, their outlines, shadows and rings, the hex prisms that pop up in a fill's wave, the debris of a
  cut, capture rings. 14 to 31 draw calls.

## The camera

- **Perspective, 50° field of view** (vertical), tilted from the south 50° from straight down (gear: 35° to 65°), north
  up, never turned with the plane. 18 tiles across the screen's shorter side at the plane (gear: zoom): about 3 times
  closer than round 2's 14 world tiles (56 battle tiles). The near ground at the bottom moves faster than the far
  ground at the top.
- **It leads**: the plane sits a third of the way across the screen from the side it flies away from, so two thirds
  show the ground ahead. The plane itself is never late on screen. No shake, no punch on a capture.
- **It shows the whole trail** (the owner's call: "the track always fully visible on the screen", as slither.io zooms
  out as the snake grows): the trail, from where it left the land to the plane, stays 28 px inside the screen (104 px
  from the top, clear of the score). Cap: 2.5 close views (gear). The screen's width takes about 1.7 s to cross at the
  close view, 3.9 to 4.3 s at the cap (round 5, at 9 tiles a second: 2 s and 4.5 to 5 s).
- **During a trip it only pulls back, never in** (the owner, round 4: "lots of zooms in and out ... we should only zoom
  outwards for a given trail ... zooming back in only happens when you finish your path"). Round 4 fitted the trail
  anew each frame: the zoom followed every turn. Now a trip keeps the widest pull it has needed so far, and asks 12%
  more than the fit, with the head where it will be 0.4 to 1.2 s later, so it pulls back a little before the trail
  reaches the edge. Back home or cut, one move back to the close view.
- **Every move is a spring** (critically damped, `Spring` in `view.ts`): the zoom (4.2), the lead (3.2) and the trail's
  middle (2.5) each ease their speed, so no move starts or stops at once. The framing slides from the lead to the
  trail's middle as the pull grows past 1.5 close views, never back during a trip: no switch between two framings.
- Measured with the scripted human-like player, two real-time rounds at 60 fps: round 4 zoomed in 99 to 104 times
  during 55 to 62 trips, changed zoom direction 2.4 to 2.7 times a trip, at up to 5 close views a second; round 5: no
  zoom-in during a trip, no change of direction, at most 2.3 close views a second. The trail's end leaves the screen in
  4.6% of trip frames (round 4: 10 to 14%), for a moment, on a sharp turn far out. Round 5.1's faster plane, four
  rounds: still no zoom-in during a trip, and 3.2% of trip frames (the fit looks ahead in seconds, so it scales).
- **The gear's "flat camera"** swaps in an orthographic camera with the same framing and tilt, so the owner can feel
  the difference.
- **A small map** of the whole province sits under the score, as slither.io's (`minimap.ts`): each player's
  land and trail in their colour, each plane a dot (the player's ringed white), and the ground the camera shows. The arrows on the
  screen's edge stay, and keep off the small map.

## Low, and fast on screen

- The planes fly about one plane length over the tiles, like crop dusters (gear: plane height, 0.3 to 3 lengths); the
  shadow falls from nearly overhead, so it lies almost under them.
- **10.5 tiles a second** (round 5.1; the owner on round 5's 9: "movement is too slow, slightly"): the screen's width
  crosses in about 1.7 s at the close view (round 2: 4.7 s). The rivals fly their level's share of it: 7.6, 9 and 10.5
  tiles a second. Their plans are in seconds of flight, so they play the same at any speed.
- Turning scales with speed (2.33 radians a second for each tile a second; rivals 1.56), so the turning circle is the
  same share of the screen as round 2's. A tight turn may cross the last 3 trail tiles without a cut.

## The cut rule

- **A cut costs all land outside home**, as paper.io's death costs all land (the owner, round 4: "You just go back from
  base? That's all?"). The plane bursts, the trail goes, then from the cut back toward home the lost land falls grey in a
  wave (a capture's wave in reverse, at least 12 tiles a second, 1.3 s for the farthest), with a falling chirp, and the
  score bar falls with it. "−X%" shows at the cut (red for the player) or over a rival's lost land (white).
- **Home is the disk the player started on** (5.6 tiles), not what it holds now. 2 s after the cut the plane comes
  back there and takes the whole disk back, even tiles a rival took meanwhile (not a trail on it). A disk is small:
  about 100 tiles, 1.5% of a small map's land.
- Rivals lose land the same way and show it the same way when on screen or cut by the player.
- Round 1 took 30% of the land on every death: the owner could not see why. Round 4's cut cost only the trail and 2 s:
  the owner could not lose. The gear's "a cut costs" (land / trail) brings back round 4's rule.
- A head that enters a rival's trail cuts the rival; its own trail (the last 3 tiles excepted) cuts itself. A rival
  whose head or trail is inside a closed loop is cut.

## The rivals

- **Three levels** (gear's first row: easy, normal, hard; applied at once, mid-round). Each sets how late a rival sees,
  how much it wobbles, how far it hunts, how careful it is, how fast it flies, how greedy it is and its pace (`SKILLS`
  in `sim.ts`):

  | Level | Sees late | Wobble | Hunt reach | Margin | Buffer | Speed | Greed | Care | Pace |
  | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
  | Easy | 0.9 s | 0.5 | 0.3 s | 0.5 | 0 s | 72% | −0.6 | 0.5 | 25 s |
  | Normal | 0.55 s | 0.32 | 2 s | 0.9 | 0.45 s | 86% | −0.25 | 0.75 | 22 s |
  | Hard | 0.25 s | 0.15 | 3.6 s | 1.3 | 0.9 s | 100% | +0.1 | 1 | 22 s |

- **A rival hunts a trail it can reach before its owner is home** (slither.io's cut-off, paper.io's rule): its time to
  the nearest trail point (distance over speed, plus 0.12 s for each radian of turn) must be under its reach and under
  the owner's way home (its route back, in seconds) times the margin. It sees heads where they were "sees late" ago and
  ignores the newest trail it has not seen yet. It goes for the best of all players' trails, whoever's they are.
- **It comes back to cut a trail over its own land**, as splix.io's defender: reach and margin 1.6 and 1.5 times larger.
- **It flees home** when a head it sees can reach its trail before it gets home, plus its buffer (less when greedy). Easy
  rivals have none: they flee late and are often cut.
- **Imperfect**: its heading wobbles (a random drift, larger at easy), it sees late, and it checks its own trail only
  "care" times 0.4 s ahead before turning: easy rivals cut themselves about once a round each, hard ones every other
  round.
- **Behind, it goes greedy**, as paper.io's: after 15 s, a rival with less land than the leader grows greedier and
  makes longer trips.
- Rivals' ways out value free ground first (another's land counts 0.4), and their way home goes round others' land (each
  tile of it counts 2), aiming at the farthest point of the route they can fly to straight without crossing their own
  trail. Homes are 12 to 20 tiles inside the edge.
- The threat shows before it hits: the player's trail blinks and a heart beats when a rival's head is within 0.9 s of
  flight of it; an arrow on the screen's edge points to a rival off screen.
- **The rivals keep a pace** (`keepPace` in `sim.ts`): an encounter is a rival's head within 8 tiles of the player's head
  or trail. A pressure (0.25 to 2.5) falls after an encounter sooner than the level's pace and rises while the player has
  met no one for longer. It scales the hunt reach (0.4 to 1.5 times) and the way out: low, it leans away from the player
  and the rival grows greedier; high, it leans toward the player. So the meetings come at the same pace on every map and
  with any number of rivals, and a bigger map is not easier (same tiles a player was not enough: on round 4's tiles,
  compact maps met every 10 to 15 s, one rival every 11 s, five every 25 s). An encounter is in tiles, so a faster plane
  meets sooner: at 10.5 tiles a second hard's pace of 20 s met every 14.4 s on the big map, and it went to 22 s.
- **Homes** sit as far apart as a honeycomb of each player's tiles would put them. The player's is the one with the most
  room round it (round 4: the southernmost, which on the small map was its narrow tip).

## The defaults and how they were measured

- **1,600 tiles a player, 3 rivals, normal level, a cut costs land, greed 50%, hunting reach 100%, 10.5 tiles/s, 2-minute
  rounds.** The density's reference is the menu's small map at round 3's defaults, which the owner found fine: 1,598
  tiles a player, a rival met every 21.7 s.
- Two scripted players, run without drawing, at 10.5 tiles a second, 3 rivals, on the small, medium and big maps: the
  human-like 576 rounds a map (1,152 at hard), the careful 96. The scripts' distances are in tiles, as what a player
  sees on screen:
  - **human-like**: sees 0.4 s late, wanders, heeds a threat half the time and 0.2 to
    0.7 s late, makes one trip in five 2.2 times longer, attacks a near trail one time in three.
  - **careful**: short loops toward free ground, home at once when a rival nears its trail.

  | Player, level | Wins (small, medium, big) | Player cut a round | Rivals cut by the player | Land at the end |
  | --- | --- | --- | --- | --- |
  | Human-like, easy | 60% (55, 57, 68) | 2.1, 1.8, 1.7 | 2.0, 2.4, 2.6 | 15, 19, 21% |
  | Human-like, normal | 34% (34, 34, 35) | 3.7, 3.8, 3.7 | 1.3, 1.7, 1.6 | 9, 10, 10% |
  | Human-like, hard | 18% (22, 15, 16) | 5.6, 6.1, 6.2 | 0.5, 0.7, 0.7 | 7, 7, 7% |
  | Careful, easy | 76% (77, 74, 78) | 0.9, 0.7, 0.8 | 0.5, 0.7, 0.5 | 19, 23, 25% |
  | Careful, normal | 59% (60, 58, 58) | 1.6, 1.5, 1.4 | 0.3, 0.4, 0.5 | 14, 18, 18% |
  | Careful, hard | 38% (42, 32, 41) | 3.5, 3.6, 4.2 | 0.4, 0.4, 0.4 | 12, 11, 12% |
  | Round 5 (9 tiles/s), human-like | 59, 35, 19% (easy, normal, hard) | | | |
  | Round 4, human-like | 65% (43, 80, 72) | 3.8, 4.2, 4.5 | 1.0, 1.7, 1.6 | 21, 30, 28% |
  | Round 4, careful | 72% (53, 83, 81) | 2.0, 2.0, 2.2 | | 23, 30, 29% |

  Rivals met the player every 17 to 21 s at easy and normal, 15 to 18 s at hard (big to small). One run of 48 rounds
  a map swings a win share by 5 to 10 points: compare many.
- The target was 75%, 40% and 20% for the human-like. Easy stays under it: even with no hunting, the human-like is cut
  about 1.4 times a round (crossing a rival by chance, a loop closing over it, its own trail), and a late cut loses the
  round.
- In the gear, kept in localStorage (`battle-lab-loop:knobs-5`: round 5's hunting knob means something else and a cut
  costs land), applied at the next round unless said: rivals' level (at once), speed, a cut costs, rivals, greed,
  hunting reach, round length, tilt, zoom, the zoom-out cap, plane height, tiles per player, flat camera, player
  colours, the player's flag (only when the page knows none). Round 5 saved its default speed with the rest: once
  (`battle-lab-loop:speed-5.1`), a saved 9 gives way to 10.5, so the owner's phone gets the new speed. The round count
  is kept too (`battle-lab-loop:round`): the owner's test is whether "Play again" gets pressed.
- A capture's "+%" joins the one still on screen (never two stacked) and never shows "+0.0%"; "Drag to steer" sits low,
  away from the small map.

## A server match

The server plays the loop too (the backend's [Minigames](../../backend/docs/minigames.md)); the page draws it with the
lab's view (`BattleView.startLive`) and decides no rule of it.

- **Its tiles are the server's, not a battle grid.** The server plays on the plane's offset-row hex grid: tile `i`, row
  `j` sits at `x0 + i + ½(j & 1)`, `y0 + j·√3/2`. That is the lab's lattice at angle 0 with its origin at `(x0, y0)`, so
  `provinceOfGrid` builds the same `Province` from it. Tiles are numbered in the order of the grid's `cells`, as the
  server numbers them (`rank`): the wire's tile numbers index them directly.
- **Only the own pilot plays ahead.** `Mirror` replays unacknowledged commands on a clone of the server world at
  30 Hz, including cuts, captures and respawns. Between commands the view draws the fraction of the next move
  reached on each animation frame. A rebuild over 0.3 tile counts as a correction and still eases into view.
- **Rivals share one drawing clock.** Its target delay is the last 60 ticks' p90 lateness plus one tick, bounded
  to 50–300 ms. A change of 100 ms moves every pilot a whole tile. So the delay grows by at most 500 ms per second
  and shrinks by at most 50 ms per second, as in Dogfight. The drawing clock also eases changes to the estimated
  server time by at most 50 ms per second. A burst of ticks cannot spend that allowance more than once a frame.
- **When the next tick is late**, a rival keeps its heading for up to 250 ms. `move` in `motion.ts` takes the same
  0.1-tile substeps and wall slides as `Mirror`, without visiting tiles for game rules. On receipt, `Track` samples
  the updated path at the last frame's time. The difference from the drawn position and heading decays with a
  120 ms time constant for every pilot. Catch-up is capped at 1.5 times flight speed, 1.1 at a wall where a
  correction can otherwise bounce between hex edges. A death, respawn or teleport breaks the path.
- **A held rival still moves on screen.** A tick with the same command number and position as the last one
  during flight means the server is waiting for input. The view moves the pilot at half speed during the hold.
  Even the full 15-tick hold then fits inside the 250 ms projection limit. Each moving tick takes half a tick
  off that lead, so two steps on the server look like one and a half on screen. A gap in the stream and a hold
  share the same limit. Neither changes the commands or the server's trail.
- **Rival trails and fills use that same clock.** Each snapshot remembers how much of the trail existed then.
  The view joins its end to the drawn head, even during a gap. A server capture changes the simulation at once,
  but the view keeps the old colours until the head reaches that tick, then starts the wave at the drawn head.
  The temporary trail never reaches the collision or ownership arrays used for prediction.
- **The page starts flying before the server's time 0, by the measured round trip** (`heardBack`, `LEAD_MARGIN`).
  The server holds a pilot until its first command comes (at most 0.5 s), so a page that starts at the server's time 0
  stands still for a round trip while its rivals fly, and past 0.5 s it is stepped with its last heading: a
  0.35-tile correction a tick. So during the intro the page times empty
  `SendLoopInputs` calls (the fastest of at least 3, at most 0.5 s: one slow first call, while the page compiles its
  shaders, would start it seconds early) and starts its own pilot, and its "go", when the
  server's time it last heard is that round trip plus 2 ticks before 0: its first commands wait in the server's queue
  at time 0. A longer queue costs nothing: the server plays each command on its own step. Fewer than 3 answers before
  time 0 (a page that loads late; a failed call is tried again): it starts at time 0. A pilot silent past the hold flies on.
- **Every unacknowledged command is replayed as a tick** (`rebuild`), as the server plays each on its own step (the
  backend's [Minigames](../../backend/docs/minigames.md#inputs-one-buffer-per-pilot-inputs)). Only past the server's
  queue of 60 (a gap over 2 s) does the page step just the newest 60 and the ones a half round trip holds in flight,
  and set the older ones' heading only: the server drops them. Replaying fewer, as when the server played the backlog in
  one tick, left the prediction short of the server by the commands in flight.
- **After a gap the own pilot comes back in one step** (`STALE`). After a 5 s outage the page rebuilt on each held
  tick as it came: the pilot ran seconds ahead and back, in jumps of up to 25 tiles and over 100 corrections. So a
  tick over 0.33 s later than the earliest ones updates the server's world without moving the prediction, unless the
  ticks have come that late for 1 s. Past 2 s the server has dropped commands the page cannot name, so one or two small
  corrections follow the big one.
- **A tab that does not fly the pilot predicts nothing** (`land`, `fly`): another tab of the account flies it, so the
  own pilot is drawn from the server's ticks as a rival's (see [Minigames](minigames.md#one-sender-per-account)).
- **A head at a wall remembers the way it first turned** (`slide`, the server's rule: the backend's
  [Minigames](../../backend/docs/minigames.md)). That memory is the pilot's state too: a rebuild from the server's state
  without it would turn the other way at the wall and correct, so every tick carries it (`side`).
- **A tick at or before the world's time is dropped, and a trail tile is never laid twice.** The stream subscribes
  before it sends the snapshot, so a tick from that gap can arrive after `LoopMatch` and repeat tiles already in it.
- **A stream that comes back keeps the own pilot's prediction** (`resync`). The `LoopMatch` it sends carries no
  pilot's position, and the server still holds the commands sent during the gap: dropping them, or rebuilding from
  the last tick before the gap, put the pilot back where it was then (10 tiles after a 1 s gap) and forward again at
  the next tick. The next tick corrects the prediction as any tick does. The own captures predicted after the
  snapshot's time stay painted and still match the server's capture to come; those before it were in the gap, their
  events lost, and are forgotten, or they would hide a later capture the page did not predict.
- **Captures, cuts and comebacks are drawn from the server's events**, the own captures from the prediction at once
  (the server's then matched, never drawn twice). The server sends no trail line and no wave timings: the trail is
  rebuilt from the trail tiles' centres, and the waves take the lab's numbers (fill 0.45 s at 14 tiles a second or
  more; loss after 0.25 s, over 1.3 s, at 12 tiles a second or more).
- **The view's player 1 is always the own pilot** (for a watcher, the first followed one, so colours never change):
  the page maps the server's pilots and teams to view numbers, and not the other way round. "Mine" in the view (a
  capture's "+%", the red "−%", the flash, the sounds) is `battle.human`: the followed pilot when watching.
- **Tests play recorded Go runs** (`live.test.ts`, `goRun.json`, 600 ticks with captures, cuts and comebacks; and
  `corners.test.ts`, `goCorners.json`, a head aimed into each corner): the same captured tiles, the same wall side,
  positions within 0.01 tile. A change of the Go sim's rules needs new recordings.
- **`lag.test.ts` runs the browser sim as a 30 Hz server** and samples `LiveBattle` at 60 Hz. The seeded links
  have 40, 150 and 250 ms round trips, ±30 ms jitter, an extra 150 ms on every hundredth tick and a 300 ms stall
  every ten seconds. The stream delivers the held ticks together. Separately, one rival misses nine input ticks
  and then plays two commands per tick for nine ticks. A jump is the distance beyond normal travel in one frame,
  in tiles. The test also checks each frame's change in delay and counts still frames during flight.
- **The end card follows the server's ranking, never the lands shown**: its 1st reads "Victory" (the clash pays only
  the 1st), every other "Defeat", and its sound follows. The ranking is strict (land, then cuts made, then fewer cuts
  taken, then the seed), so on equal land a line under the upper row says what decided it, as the plane's card does.
- **Under `?loopTest=1` the running match is on `window.__loopLive`** (its stats: corrections, turns drawn on the next
  frame), for the live checks on a phone.

## What the game gave it

- The board and its loaders, the lattice lookup, the terrain colours and the shade hash; the look: `packages/ui`'s
  tokens, base CSS, `CountryFlag` and icons; the flag atlas; `flagColors.ts` for each flag's colour.
- The sound: `packages/globe`'s sound player and synth parts. A cut is the mine's recipe, a click and one dry thump;
  cutting a rival adds the game's glass crack. Land falling is ten short falling chirps over the wave's length and a low
  thump at its end.

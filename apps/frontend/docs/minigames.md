# Minigames (`src/app/minigames/`)

A minigame opens inside `/play`, over the globe. Online the server runs the simulation. The page sends
steering and draws the match. The [backend guide](../../backend/docs/minigames.md) covers the streams,
ranking and booking. The Loop and Flag Chase test switches also offer local matches against bots.

## Testers only, and out of the main bundle

- **Practice switches** are `?planeTest=1`, `?loopTest=1` and `?flagTest=1`. Each game has its own room.
  `rooms` in the store uses `Practice.game` as its key. A pilot can hold a seat in one room at a time.
- **The clashes use the same layer** ([Clashes](clashes.md)): once the server opens the clashes the layer mounts only while
  the player sits in a clash, and `practice={false}` hides the practice room's entry.
- **Everything of it loads lazily**: `main.tsx` imports the backend with `import()`, and `PlayScreen` loads
  `MinigameLayer` with `lazy()` (as the backoffice loads its pages). The layer loads the loop's match (`LoopLive`)
  and Flag Chase (`FlagScreen`) on demand. The main bundle carries only that stub, the
  `minigames` field of `Backends`, and the globe's `sleep` and `flyToPoint`.
- **One cost is not lazy: Three.js is one module**, so the bundler keeps it in one chunk, the one `/play` loads first.
  A Three.js class that only the match uses lands there too, so `plane/shapes.ts` builds the match's cylinders,
  cones, domes, rings, flat shapes and merges from `BufferGeometry` alone, vertex for vertex as Three.js's own
  geometries do (its tests compare them). Four classes stay, about 2 KB gzipped on `/play`: `DirectionalLight` and
  `HemisphereLight` (0.7 and 0.2 KB), `MeshLambertMaterial` (0.4 KB) and `InstancedMesh` (0.7 KB). A new Three.js
  class in `plane/` grows `/play`, not the match's chunk.

## One page: the globe sleeps under the match

- **The match starts with the globe's own flight to the province** (`flyToPoint`, the globe's own camera flight).
  The main UI fades out and `#root` turns inert at the same time, so no tap reaches it.
- **When the flight lands the globe sleeps** (`sleep(true)`: the frame loop stops, the controls turn off; see
  [Render on demand](render-on-demand.md)). The match fades in as a portal on `body`, above `#root`.
- **The hidden world goes quiet.** `useWorldSleep` stops map audio (including an anthem in transition),
  planet updates and reads, quizzes, boxes, both chat rooms, the roster, standings, turn and mission feeds.
  Solo practice also stops the simulated world timers. The match transport, Clash result and account session
  remain live. A new stream opening on return reconciles missed map updates without replaying old effects.
- **The result takes over the screen.** All three games use `MatchFinish` with a winged country medal for victory,
  a red broken shield and rank for defeat, and a neutral finish for spectators and cancellations. The score
  order comes from the game. Reduced motion keeps the final layout without the entrance sequence.
- **At the end the match fades out and the globe wakes where it slept**, on the province; the main UI comes back.

## The round clock and controls

Dogfight, Loop and Flag Chase use `MatchLoading` while the board opens and `MatchHeader` during play.
The speaker toggles the page's sound setting. A game can omit the header's `clock` prop entirely.
For timed rounds, pass a `MatchClock` from `@clickplanet/ui/matchClock.ts` with `duration` and `elapsed` in
seconds. Use the same values for `matchSounds.countdown`. Online games read match time, independent of
the delay used to draw rivals. Practice rounds follow their simulation, including pauses.

- **Negative elapsed time** shows a gold start count over the field. The clock holds the full round length
  until play starts, then rounds up so the last second stays visible until time runs out.
- **At ten seconds** the shared `Countdown` switches to a segmented dial. Each second pulses the screen edge
  and raises the pitch of a drumbeat. At three, the dial turns red, gains gold wings and gets a double beat.
  Reduced motion keeps the colours and segments without the pulse or number animation. Keep the header
  outside transformed elements so the edge effect spans the viewport.
- **Sound follows a single round.** Use `matchPlayer` for the game's own effects and `matchSounds` for the
  clock and result. A join, resync or return from mute establishes a fresh baseline. Call `finish` once for a
  player's win or loss, skip it for neutral results, and dispose the sounds when leaving the game.
- **The steering stick** follows the drag without catching any taps. Flag Chase and Loop share `bindSteering`
  with each game's original sensitivity. Dogfight uses `showStick` with its own steering and tap gestures.

## Dogfight predicts only the player's plane

- **`plane/` is the lab's drawing and netcode** (`apps/battle-lab-plane` on its branch), moved here. Its `Dogfight`
  class is a mirror: it predicts the player's own flight, shots and bombs at once, and draws every other thing from the
  server's ticks. Every other plane is drawn from interpolated ticks, a p90 jitter behind.
- **A match holds every pilot and every team, from a 1v1 to 5v5 and from 2 to 4 countries**, as the server's
  `NewDogfight(ground, teams, factions)` models them: one faction per team, faction 0 is no one's land. The page numbers
  them its own way: plane 0 and faction 1 are the player and its team, the other teams follow in the server's order
  (`NetPlay.seats`, `NetPlay.factions`), so each country has its own flag, colour, land, planes, bar segment and
  minimap colour. A teammate is never "the rival": with one rival seat, a 2v2 painted the other side's land in the
  player's own flag. So a teammate's bullets wear its team's colour, only enemies get a health bar, and a teammate's
  bomb sends no enemy pulse. The colours are `draw.ts`'s `IDENTITY`, four of them: the page draws four countries at most,
  and a match of more throws rather than give two countries one colour.
- **Down or S presses Loop, once per key press**, as the Loop button does: a steer never loops (see the backend's
  [minigames](../../backend/docs/minigames.md)), so a key held to turn back would only spin the plane.
- **All three games send inputs every 66 ms** through `InputSender`, with up to 8 calls in flight so a long round
  trip does not starve the server's input buffer. Each call carries the newest 16 unconfirmed commands, oldest
  first, and a successful reply confirms the commands that call carried. If a call fails or arrives late, the next
  call can deliver its commands because the server skips sequence numbers it has already received.
- **The ping chip shows the round trip of these input calls** (`ping.ts`, `PingChip`) in the tab that controls a
  server match. In Loop battle and Flag Chase, a visible pilot with no call for 1 s sends one empty call to keep
  the reading fresh. Both games ignore empty input on the server. Dogfight skips these calls because its server stamps the
  seat's `heardAt` on any call, empty or not, and the hold rule reads it. The plane sends a command every tick of
  play, so its number is fresh anyway, and the chip shows from the first answer. A call that waits longer than the
  number, or a call lost to the network until the next answer, is shown as it grows, so a frozen or dead link reads
  as one. That growth and the empty calls are the chip's own: the game's round trip (`rtt()`) never sees them.
- **The round starts on the server's clock, not the page's** (`NetPlay.serverNow`, from the ticks). The page reaches
  the match after the globe's flight and the fade, so a countdown of its own starts late: the server then flies the
  plane with no command, and each such tick corrects it. A command carries at most 8 steers, the server's limit: one
  more and the server refuses the whole call.
- **The shooter's view wins, and the page shows it.** The server judges a shot against another plane as the shooter's
  page drew it. Another pilot's bullet that the server says hit you turns toward your plane as drawn and lives until it lands
  there, because your plane is drawn ahead of the server's. The killing bullets land on the wreck: the kill arrives
  before them, since the other pilots' bullets are drawn in the past.
- **A bullet on a shielded plane is drawn as the server plays it**: the bullet stops on the plane, the shield's bubble
  flashes, and nothing of a hit shows (no flash of the plane, no sound). The server spends such a bullet and deals no
  damage in the shield's 2 s after a spawn. This holds for every plane; for your own plane the page takes the shield's
  end in the server's time, because the other pilots' bullets fly at the server's time.
- **The match's board must be the board the page draws.** A match on another board does not load and says so: its
  ground is read from the page's own terrain and lattice.

- **A loop match predicts the same way** (`loop/live.ts`, `LiveBattle`): see [The loop battle](loop-battle.md#a-server-match).

## The plane under lag: nothing jumps on screen

Players come from everywhere, so the page plans for round trips of 40 to 250 ms, jitter, ticks that arrive in
bursts, and stalls of 300 ms. The rules below are in `plane/play.ts` and `plane/smooth.ts`; the game rules and the hit
judgment (the shooter's view wins) do not change.

- **A correction moves the plane's state at once, never the plane on screen.** The page keeps the corrected state and
  draws the difference as an error that settles (`settle`): exponential over 150 ms, but no faster than 40% of the
  plane's speed plus 1.5 times the error each second. The cap is the point: under a stall the server flies ticks with
  no command and the page gets several corrections of 0.4 to 6 tiles in one burst; an uncapped decay drew that as a
  lurch at up to twice the plane's speed. Only an error over 8 tiles (`TELEPORT`), or a death or spawn, snaps.
- **Boost deadlines travel as float32 seconds.** Compare them with a 10 µs tolerance.
  Otherwise successive snapshots can disagree on whether the same substep still gets the boost.
- **The own plane is drawn at display rate**: from the last tick's prediction plus the time owed since (`partial`), so a
  120 Hz screen gets 120 positions a second, not 30.
- **Other planes play from a buffer that survives bursts.** Its depth follows the p90 lateness of the ticks, but the
  page keeps the highest depth of the last 5 s (`PeakHold`), so a burst every few seconds does not pull it up and down.
  The depth changes the playback speed by at most 15% growing and 5% shrinking: at 50% (before) rivals visibly slowed
  after each burst.
- **Past the newest tick a rival is extrapolated on a soft cap** (`softAhead`): plain time for 0.1 s, then bending
  toward 0.25 s. A hard cap froze the plane, then jumped it when the burst came.
- **Every seam in a rival's path is smoothed**, not only the ones over 0.25 tiles: the page expects each rival to keep
  its last drawn velocity, takes anything off that path over 0.05 tiles as an error, and settles it at most 60% of the
  plane's speed. `NetLog.jumps` still counts seams over 0.25 tiles.
- **`plane/lagsim.ts` measures it without a browser**: it runs `NetPlay` against a copy of the server's input buffer
  (`inputs/buffer.go`: one command a tick, a hold of up to 15 ticks then one catch-up step a tick,
  a depth of 0 to 5, a gap of up to 3 lost commands filled) through a link with delay, ±30 ms jitter,
  1% loss as a retransmit, a 300 ms stall every 10 s and tick bursts. `lagsim.test.ts` holds every setting (40, 150 and
  250 ms, at 60 and 120 Hz) to no own-plane jump, no rival move over 0.2 tiles in a frame and at most one freeze a
  minute. It shares the page's simulation, so it does not show the corrections that come from the Go server alone.

## A lost connection is not a lost match

- **A pilot who drops keeps the seat until the round ends**: there is no forfeit. When the stream comes back,
  `JoinPractice` hands the page the same match; the page numbers its next command after the match's `heard`, so the
  server does not drop what it sends after a reload.
- **During a network drop the server keeps flying the plane with its last steer.** A long drop can cost commands
  that fall outside the 16-command window. If the socket survives, or the browser closes it, the page steers again
  within 0.5 s. A socket that dies silently holds every call until Chrome's HTTP/2 ping fails (about 20 s).
  Reopening the stream does not help, because the new stream takes the same dead connection.
- **The match frees its GPU objects when it ends**: the stage disposes its geometries, materials and textures, and
  the field disposes its renderer and loses its WebGL context, so five matches in a row leave the heap where one did.
- **No three.js object lives at module level in `plane/`.** A renderer hangs a `dispose` listener on each geometry,
  material and texture it draws; a shared one is never disposed, so it keeps every past match's WebGL context and
  canvas alive. Each `Stage` builds its own.

## A restart ends the match, and the page says so

- **A backend restart loses the match** (it lives in memory). The store remembers a pilot's match
  in `sessionStorage`, including across a reload. The pilot stream opens with a heartbeat, then the
  rooms, then any current match. A cut can split that snapshot. Only the next heartbeat on the same
  connection confirms that the rooms came without a match. Silence proves nothing.
- **A match the server calls off (`MatchCalledOff`) ends at once**. Its clash was cancelled, or the
  server stopped it. The page shows no result because the match counts for nothing.
- **A match stops under its card, cut short or over** (`Game.halt`, the loop's `BattleView.halt`): its clock, its
  commands and its frames, one last frame kept. The timer ran on behind "Called off", and a finished loop round drew
  every frame behind its card.
- **These rules hold for the loop's server match as for the plane's**: the seat kept on a drop, the next command
  numbered after `heard`, a restart and `MatchCalledOff` told, one tab flies (`claimMatch`, `InputSender`), the GPU
  freed, no three.js object at module level in `loop/`.

## One sender per account

- **One tab of a browser flies a match: the last to claim it** (`oneTab.ts`, a `BroadcastChannel` as the moments use).
  The other tabs stop sending and say the match is open in another tab, with "Play here" to claim it back. Two tabs
  sent twice the commands, the server refused many, and the plane froze with no word.
- **Only a tab on screen claims**: when it opens the match visible, and each time it is shown again. Every tab of the
  account opens the match when it starts, and a hidden one opens it late (its timers are slowed), so when every tab
  claimed at its opening, the clash screen left in a background tab took the pilot from the tab the player flew with:
  its commands were dropped and the pilot flew straight. A tab hidden at its opening starts as a tab that lost the
  claim. The view pauses in a hidden tab anyway, so it could never fly.
- **A loop tab that does not fly draws its own pilot from the server, as a rival** (`LiveBattle.land`): it predicted
  on with a want no one sent, about 15 corrections a second under its card. When it flies again (`fly`), it numbers
  its commands 300 above the last the server played, above any the other tab still has in flight: the server drops a
  number at or below the last it took, and the tab's own count had stopped. A tick that acks more than the tab ever
  numbered means the same (a second window opened while the first flew): the tab numbers above it. A capture it
  predicted stays matched for 1 s after it lands, so the server's is not drawn twice.
- **A plane tab that takes the match back numbers its commands the same way** (`Game.takeOver`, and on a tick that
  acks more than it numbered): a tab hidden while another flew stopped its count, and the server dropped all it sent
  until the count caught up. A plane tab that does not fly still predicts its own plane under its card.
- **Another device is known only by the server's refusals**: the server takes 20 calls of commands a second per
  account, with a burst of 10, and a tab sends at most 15, so three refused calls within 3 s mean another sender. That
  tab stops sending, as a tab that lost the claim does, and says the plane is flown from another device too, with "Play
  here". A tab that went on sending would keep both devices refused, and "Play here" would never hold. Both devices
  stop when each hears of its refusals before the other stops; the plane then waits for a tap.
- **"Play here" claims the plane for 3 s** (`CLAIM_MS`): the tab counts none of its refusals, so the other device,
  which still counts them, stops and shows its card. The last tap flies. The claiming tab's calls go 45 ms apart
  meanwhile (`CLAIM_CALLS_APART_MS`): at one pace, the server can refuse only the calls that come just after the other
  tab's, and if those are the claiming tab's, the other never stops. Alone, 22 calls a second take 4.5 s to drain the
  burst of 10, so a claim loses no command.

## Watching a match

- **A watcher runs the pilots' screen with no plane of its own** (`PlaneMatch.watching`, `NetPlay.watching`): no
  prediction and no reconciling, every plane drawn from the snapshots as another pilot's is (`drawOther`), and no input,
  bomb, loop or sender. The camera follows one pilot, at first one of the country with the most land (`leaderOf`); a
  tap on a plane or on a country in the bar follows another (`Game.follow`). Following rebuilds the netcode on the same
  match and keeps its clock, samples and snapshots (`NetPlay.adopt`), so the view does not jump.
- **A watcher's colours and bar order are set when the watch opens** (`Game.colourSeat`): following another pilot moves
  only the camera. A pilot's own country is first and blue; for a watcher that place stays the first followed pilot's
  country, so no country changes colour, place or minimap colour mid-watch. The bar marks the followed country.
- **A watcher's stream is its own** (`MinigamesBackend.watch`, `WatchMatch`): the layer does not open the pilots'
  stream, and the store keeps no word of a watched match in `sessionStorage`, so a reload never says a match was lost.
  The stream reopens as the others do; a refusal stops it and the layer shows one line: over, full, too many on the
  server or on the player's network, watched on another screen (a newer watch of the account ended this one), or a
  pilot of the match. The stream closes on the match's end, so the refusal its reopen gets after the end is ignored.
  A clash says it plays a moment before its match is seated (the minigames book it, then read its ground), so a match
  not found before any word of it is asked again twice before the page says it is over.
- **The pilots see how many watch** (`PlaneTick.watchers`), small in the top bar, and nothing when nobody watches.
- **A watcher's end card has the ranking and the clash's land with no row of its own**, then "Back to the map". Its
  top row (the timer, "Watching" and the close button) is part of the HUD, which hides while the end card shows, as
  the pilots' timer and controls do.

## The Dogfight: one zoom for every screen, with a cap

- **Every screen gets the phone's zoom** (`screenArea.ts`): the Dogfight was tuned on a 390x844 phone held upright,
  so a screen shows as many CSS pixels per world unit as that phone (390/18). A camera fitted to the screen's width
  showed a 1440x900 laptop each unit almost 4 times larger than the phone ("really, really zoomed in ... unplayable").
- **A phone never sees less than it was tuned for**: a screen narrower than 390 px zooms out to keep 18 units across.
  390x844 and 360x780 are unchanged.
- **The cap**: at the phone's zoom a big screen would see the whole field. When the ground it sees is over
  `AREA_CAP` (2.5) times the phone's, the camera zooms in until it sees exactly that much. The owner chose a slight
  advantage for big screens over a zoomed-in view, and the cap bounds the advantage. It caps the area, not the width,
  so an ultra-wide screen gets a wide, short view and is not zoomed in much. At 1440x900: 27 px a unit, 53x33 units.
  At 3440x1440: 53 px a unit, 65x27 units. `AREA_CAP` is the owner's knob.
- **Only the camera changes**: speeds, ranges and the rules stay in world units. The fight camera's widths and when it
  engages follow the screen's width, so it frames a fight the same way on every screen. How loud and close an event
  feels (`nearness`) stays on the tuned 18 units: it is a distance in the world, the same for every player.
- **The Loop battle and Flag Chase do not follow this rule yet**: they fit their tuned width to the screen's shorter
  side, so a laptop sees each unit about twice as large as a phone.

## Colours and sound

- **All finish bars share one scale.** The widest score sets the last column for the entire table.
  Otherwise the champion's larger lettering shrinks its track and can make a lower score look longer.

- **The match's canvas and 3D files are outside the design system**, as the globe is (`DESIGN.md`); the test that
  hunts hex colours skips `app/minigames/plane/*.ts`. The HUD over them is DOM and uses the tokens.
- **A 2D shape drawn from ground points is skipped when one point is behind the camera** (`ringOnScreen` for the
  respawn ring): that point's projection flips, and the stroke crossed the whole screen as a long blue line with a
  dark twin.
- **Enemy fire is red whoever shoots** (`LOSS` in `stage.ts`), never the shooter's colour: red is the threat cue, and
  a bullet in a teammate's or a rival's colour reads as harmless.
- **An end card that comes up under a thumb on the bomb or the loop takes no tap until the taps stop for 1 s**
  (`BACK_ARM_MS`, as `OutModal`'s confirm): each tap before then starts the wait again. Back also sits above the bomb
  and the loop on a phone; before, a player still tapping the bomb closed the card the moment a plain 1 s wait ended. The card scrolls from its title
  when it is taller than the screen.
- **Its sounds follow the page's sound setting**, and the phone buzzes only where `navigator.vibrate` exists.

## The loop battle: testers only, browser only

- **`?loopTest=1` shows a "Loop battle" button under the top bar**, as `?planeTest=1` shows the plane's. Without it,
  `PlayScreen` renders nothing of it and loads no code of it: `LoopLayer` is a `lazy()` chunk, and a test
  (`loop/lazy.test.ts`) refuses any other import of `loop/`.
- **The "Loop battle" round plays in the browser alone, against bots.** No RPC, no stream, no record, no tile, no chat
  line: nobody else sees it, and the server knows nothing of it. Its rules and numbers are the lab's:
  [The loop battle](loop-battle.md). The server's loop match (the online room, a clash, a watch) is another thing:
  it opens in the minigame layer as the plane's does, with the flight to the province.
- **The globe sleeps under it**, as under the plane match: the main UI fades, `#root` turns inert, the globe's loop
  stops, and "Back to the map" (or the close button) wakes it where it was. There is no flight to a province: the
  match's provinces are `earth-2`'s, whatever board the globe plays.
- **The player flies the page's flag** when it is a country's two-letter code (the atlas the match draws holds only
  those); otherwise France, the lab's. The tuning panel's flag picker shows only then.
- **Its sounds and buzz follow the page's sound setting**; the speaker button flips that same setting.
- **The renderer is freed when the layer closes** (`releaseGlobe`): its WebGL context is lost and the board reloaded
  on the next visit. Rounds in one visit share one renderer, as in the lab.
- **The tuning panel stays as in the lab, in English**: the owner's tool, behind the slider icon. Its knobs and the
  round count are kept in `localStorage` under the lab's keys.

## Flag Chase

### Try it

In `apps/frontend`, run `VITE_FAKE_BACKEND=1 npm run dev` and open `/play?flagTest=1`. Choose **Flag Chase**,
a province, two to four countries and one to five players per country. The default is two against two.
The local round needs no second browser, stake or account. It uses the earth-2 board, the current flag
and seeded bots. Choose Easy, Normal (default) or Hard. This changes every bot's reaction time,
steering accuracy and anticipation. All pilots use the same flight physics. Close the setup panel
to wake the globe.

The default is one flag for every eight pilots, rounding up. A 12-pilot round has two races and a
20-pilot round has three. In local practice, set **Players per flag** from 4 to 8. The flag counter
shows the resulting number of races. Online the server assigns the races and reports each ring
in the initial snapshot. Pilots from each country start spread across the sites.

With a real backend, the same switch also offers online practice. For a wager use the regular Clash
picker behind the server.s gates. The Clash player needs no test switch.
A spectator follows the carrier by default. Select a country to follow its pilots in turn, or return to
the carrier with the follow button.

### Fly and defend

Drag anywhere on the field to steer, or use the arrow keys or WASD. Releasing the stick hides it
and keeps the current course. A new primary touch takes over if a native gesture interrupted a drag.
Fly through the gold ring to take the flag. Everyone has the same base speed. During the first 1.5 s
after pickup, the holder is protected. A rival can then take the ring just behind the plane.
The carrier turns 25% faster and can knock out an opponent with the hull. Aim for the open ring
behind it. A clean hook grab wins over touching the hull. Other aircraft fly 35% faster on the cloth.

Rivals can collide anywhere from the start. Teammates pass through each other. A hit spins a pilot
for 0.6 s, followed by 1.2 s of translucent recovery. If opponents still overlap when both become
solid, they collide again immediately. Two carriers can pass through each other. A crew member
who knocks out a rival earns a defensive interception. A neutral pickup resolves before contact,
an escort's block before a steal.

### Stock and use bonuses

Fly through a pickup to store a charge. Tap its inventory button with a second thumb or use the
number row or keypad. The three counters show the stock and capacity. A bar below each active
button shows how long it has left.

* **1 · Turquoise lightning** holds two charges. Each flag spawns lightning ahead of its carrier.
  A burst makes you 55% faster for 1.2 s and supersedes the ribbon speed bonus.
* **2 · Violet shields** hold five charges. They absorb one collision or shot within six seconds. On the carrier, a shield denies
  one otherwise valid steal and protects the ring for another 0.6 s.
* **3 · Orange auto-fire** holds three charges. Each one lasts five seconds. Point the plane at a rival to fire automatically. A hit
  causes the same knockout as a collision. Allies, the carrier and recovering pilots are immune.
  The carrier can also fire, including in a duel. A defensive knockout earns one interception.

The shared side pickups appear in waves near successive carriers. Every other wave offers
auto-fire in place of one shield. Anyone flying can collect any bonus, including a carrier.
A full slot leaves the pickup for someone else. A pilot in a spin cannot collect or activate
a bonus. Different effects can run together. Another charge of the same kind becomes available
once its effect expires or breaks. Charges survive knockouts and steals.

### Find a race

The minimap shows every hook, the direction of each carrier and all the ribbons. The arrow
guides the pilot towards a nearby flag or an available lightning pickup when carrying.
Only one flag can be attached to a pilot at a time. Each country can hold several. The scoreboard
highlights every team in possession and shows a multiplier for simultaneous carriers.

Bots spread across objectives, with a bias towards staying on their current route. In each pack
one pursuer follows the wake while others try to cut across an upcoming turn. Carriers compare
curved escapes over 1.6 seconds, favour open areas and steer clear of other packs. Bots save
shields for threats, bursts for an escape or a catch, and shots for a clear approach.

Each held flag earns a second per second for its team. The highest total wins the two-minute round. A tie goes to the longest
continuous hold, then the most defensive interceptions, then the match draw. A longer flag makes the
chase easier to catch and gives wingmates more space to defend. Only the local carrier hears the
rising notes. Each capture starts low. Pitch follows that uninterrupted hold and climbs more slowly
on long runs, so it never loops. Losing the flag ends the climb with a single tear. Spectators hear
a handoff only on the flag they follow. The final seconds use the [shared round clock](#the-round-clock-and-controls).

### Keep the record

The camera follows the local pilot. The minimap, edge arrow and colour of the ring show where to go.
The aircraft, scores and minimap use distinct colours from the teams' flags. Running
`npm run flagFit` after changing the atlas regenerates the dominant colours and stripe axes.
Horizontal bands follow the cloth and vertical bands rotate by a quarter turn. Other flags
repeat at their natural proportions between the two hems, including on the share card.

The HUD, final result and shared image show the current cloth length in kilometres. The game projects
every point of the visible trail back onto the globe using the province's grid spacing, sums the arcs
between consecutive points, and uses an Earth radius of 6,371 km. This includes bends and speed bursts.
The cloth keeps growing throughout a possession. On the result screen, select a country with a possession
to save its longest flight as a 1080 × 1350 PNG. The image uses the actual ribbon path, the province and
the country's flag. Its heading uses the same translated name as the game picker.
Compatible phones offer the share sheet. A computer downloads the image.

Online the server supplies the winning paths once, with the final standings. In solo play `round.ts`
saves a record for each ribbon at a handover or the final tick. `flight.ts` rebuilds the live path
from a snapshot and successive hooks. Drawing never changes that record.

### Draw every pilot at the player's predicted time

A steal depends on body contact. Showing the player ahead of the server and a carrier behind it
can put their planes together on screen even when they miss each other by several tiles.
The client replays up to 60 unacknowledged commands from the newest tick. This matches the
server queue because even a late command gets its own step after a stall. The client flies
the other pilots toward that same moment using their last steering and the same turns, boosts
and wall slides. Their forecast eases to a stop at a quarter second because their next turns are unknown.
Shots advance with them.

The replay moves the hook along the carrier's recent path, widens the cloth and drops old
points on each whole tick. Crossing that strip changes speed on the **next** step. A static
strip misses the leading edge and gives a boost at an expired tail. A pilot finishing a spin
on the cloth can use the boost on the first step out of it. Near an unprotected hook the
replay uses the nearest eligible pilot to estimate the next ribbon and turn radius. It keeps
these estimates private. The drawing keeps the confirmed carrier, and a player carrying a
flag keeps its turn radius until the server confirms a steal. The server alone resolves
the opening race, hits, ownership and scores.

At each display frame, `flight.ts` compares the last drawing with the corrected prediction for
that instant. A burst of ticks produces one correction. The drawing sheds position and heading
error over about 100 ms for the player and 120 ms for other pilots. A large displacement snaps.
A new or extended spin starts immediately. The pilot travels straight from the last drawing
to the hit position in 100 ms. Further ticks during the throw keep its original landing time.
The hook follows the drawn carrier and the correction tapers into the ribbon. The next replay
always starts from the server state. If smoothing or interpolation puts a pilot or hook outside
a bend in the wall, the drawing stops at the last point inside it.

The [input buffer](../../backend/docs/minigames.md#inputs-one-buffer-per-pilot-inputs) can hold a
pilot still and then play two steps a tick. Identical positions outside a spin tell the drawing
to limit corrections along that pilot's heading during catch-up. That keeps a correction from
pulling the plane backwards or sending it racing ahead. The lower speed bound falls away when
the forecast runs out, so a lost stream cannot carry the pilot across the map.

The server advances the match clock once even when it plays zero or two commands. When a
spin or gust ends within the pending commands, `replay.ts` uses the acknowledgements to
estimate one catch-up step or hold. Two steps in a tick share the same deadline checks.
After 15 holds, a step without an acknowledgement uses the previous steering. Replay
subtracts these steps from the lead and restores it gradually when inputs resume. During
a two-way outage the last known lead estimates how many commands were in flight and how
long the reply will take. The next outgoing batch reveals any commands that never left
the page. The server fills holes of up to three with plain steering and skips longer holes.

Spectators have no steering to predict. `playback.ts` interpolates the whole match, including
handoffs, behind the server. It allows one tick plus the 90th percentile of recent arrival jitter,
bounded to 50–300 ms. The clock eases toward that delay so a late batch cannot skip the chase.

### Replay a four-pilot match

From the repository root, record a deterministic Go match and play its protobuf ticks
through four copies of the page's predictor at 60 Hz. The trace also records the commands
the server actually played. The test checks movement, deadlines, ribbon lengths and boosts
against those steps before measuring the predictions. It groups errors by events in the
same update, including ribbon crossings between frames. A wall slide can coincide with
a crossing. The table counts all four pilots together.

```sh
(
  set -e
  FLAG_CHASE_TRACE=$(mktemp)
  export FLAG_CHASE_TRACE
  trap 'rm -f "$FLAG_CHASE_TRACE"' EXIT
  (cd apps/backend && nice -n 15 go test -tags testing -p 3 -count=1 \
    -run '^TestFourPilotChase$' ./internal/minigames/internal/flagmatches)
  (cd apps/frontend && nice -n 15 ./node_modules/.bin/vitest run --maxWorkers=3 --minWorkers=1 \
    src/app/minigames/flag/chase.test.ts)
)
```

## Match lag

Dogfight, Loop battle and Flag Chase measure each clash the player flies. Spectators,
practice and solo games send nothing. A reconnect keeps the same totals. At the end or
on leaving, the controlling page sends `ReportMatchStats` once with its held session.
There is no wait or retry. A closed tab can lose the report.

`netStats.ts` feeds four fixed histograms and counters, independent of the debug panel.
Each histogram counts single units up to 512, then uses 64 bins per doubling. Units are
milliseconds, thousandths of a tile or frames per second. Maxima are tracked separately.
The report covers input RTT p50/p95, tick arrival gaps p50/p95/max and counts over
100/250 ms, correction count and p50/p95/max tiles, FPS p50/p5 and frames over 50 ms.
Flag Chase counts each server tick that starts or extends the player's spin as a knock,
even when several ticks arrive together. A knock is excluded from correction sizes and
counts. The 0.002-tile threshold applies to the change in prediction before smoothing.
Each rival frame counts once per mode present, extrapolated or frozen. Shares run from
0 to 1. It also reports touch or mouse and elapsed seconds including hidden seconds.
Hidden samples, gaps across a hidden interval and input calls spanning it are skipped.

Compare these lines by match ID with the server's own tick lateness to tell a slow link
from a slow server or low frame rate.

```sh
journalctl CONTAINER_TAG=cp-backend -o cat | grep -E 'a minigame (pilot reported|ended)'
```

## `?net=1`: the net stats panel

- `?net=1` shows a debug panel over a live match in all three games. It updates once a
  second over the last 10 s. "Copy" copies the numbers as plain text. Without the parameter
  the panel and its rolling window stay off (`netStats.on`).
- **What it shows** (`netStats.ts`, `NetPanel.tsx`): the input calls' round trip (p50, p90, max) and the time between
  them as sent (p50, p95, max), from `InputSender`; the gaps between server ticks as they arrive (p50, p95, max, and
  how many are over 100 ms and 250 ms: a stall and the burst after it), from the store; the own pilot's corrections
  (per second, size p50, p95 and max in tiles) and knock count, where each game reconciles with a tick; how far in the past the other
  pilots are drawn and the share of frames they were extrapolated or frozen at the end of their buffer or
  forecast. Loop also counts the projection during an input hold, and reports its most delayed rival. Flag Chase subtracts the rival forecast from the newest tick's age, with a floor of zero.
  The panel also reports frame rate (FPS p50 and p5) and frames over 50 ms.

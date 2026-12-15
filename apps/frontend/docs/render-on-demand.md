# Drawing only when something changed

**The loop draws a frame only when the picture on screen is no longer right.** It used to draw every frame the
browser offered, and almost all were the same picture: at rest, the screen did not change by one byte across a second
while 262k tiles were drawn 60 times. Players reported the game as a battery eater. The rule is `drawsFrame` in
`@clickplanet/globe/frameRules.ts`, kept out of the loop so it is under test. Country Clicker's globe uses it too.

## What asks for a frame

- **The camera moved.** Read from OrbitControls' `change` event, not only from the loop's own `controls.update()`: a
  wheel zoom moves the camera inside the wheel handler, and the loop's later `update()` returns `false`. The flag is
  cleared on the frame that draws it, so a frame held back by a cap does not lose the move.
- **An effect is still moving.** Each animated `update` returns a boolean. **It returns `true` on the tick it ends as
  well**: that frame takes the flash or the highlight off the screen.
- **Something outside the loop touched the scene**: `invalidate()`, called for every claim, batch, rollback, resize and
  `capture()`. Only code outside the loop sets it, so clearing it on a tick that skips its frame cannot lose one.
- **A glint or a pulse plays**, at a capped pace (below).

## The caps

- **The idle spin is capped at 60 frames a second** (`IDLE_FRAME_MS`). At one turn in 30 s the surface moves about 100
  px a second; at 30 frames a second the step was visible. The cap lifts while the globe is handled and for a second
  after, and never holds back a frame that something changed.
- **A cap takes the display's nearest frame, with half a frame of slack.** Waiting for the first frame strictly past
  16 ms on a 16.7 ms display gave 60, then 40, then 60 frames a second. That unevenness is visible.
- **The spin turns by the clock, not by the frame** (`spinStep`, 2 turns a minute). OrbitControls alone turns a fixed
  angle per call, so a 120 Hz screen spun twice as fast. One step is capped (`MAX_SPIN_STEP_MS`), or a tab hidden for a
  while jumps in one step.
- **A glint on a page in use is drawn at the spin's pace, 60 a second.** A drag and its glide still draw every frame
  the display offers. 30 a second cut more but was not shipped: the step was not checked on a phone.

## A minute after the last input

**The idle spin and the pulses stop a minute after the last input** (`watched`, `WATCHED_FOR_MS`). An input is a
pointer, wheel, key or touch event read on `window` in the capture phase, so a panel that stops an event still counts.
The page load counts as an input. The same minute puts `data-unwatched` on `<html>`, which pauses the endless CSS
animations (see [Endless animations](styling.md#endless-animations)).

- **Why.** The spin's cost is its frame rate, not its scene: a page drawing one triangle every frame costs as much. A
  page left open zoomed out drew 60 frames a second for as long as it stayed open, and most players are on phones.
  Measured: 17% of a core before, 4.4% after.
- **The loop sets `controls.autoRotate` on every tick.** Set in the `change` listener, it could not stop a spin (a still
  camera sends no `change`), and it missed the load (the first `change` is sent before `globe.ts` listens).
- **The pulses stop at their faintest.** They beat on their own clock, `pulseTime`, since the blasts read `time` and it
  must keep running. After the minute the clock runs on to the next trough of the beat and holds there, so the last
  frame is the calmest one. `TROUGH_SLACK` keeps a held clock from creeping on by rounding.
- **No rule on focus or blur.** A page in an iframe has no focus until the first click, so a blur rule would stop the
  spin on load.
- **On a page nobody watches, a glint is drawn at 20 frames a second** (`AMBIENT_FRAME_MS`). A busy world kept a still
  page at 33 to 55 frames a second; paced, it is 8 to 18. Rejected: no glint at all (the glints are the only sign the
  world is alive at the landing view); 10 frames a second (the fade shows in steps).
- **A clip or a player video takes no part**: its director aims the camera and its clock can run past a minute, so its
  pulses always beat.

## The loop sleeps

**With nothing to draw, the loop does not ask for the next display frame** (`FrameLoop`). It ticks again
`IDLE_TICK_MS` (200 ms) later. Each display frame the page asks for wakes the main thread, drawn or not: a still globe
cost most of what drawing 60 empty frames a second does. `invalidate()`, every input on the window and the controls'
`start` and `change` wake it at once.

- **The idle tick still reads what no event tells it**: a box offered, a rest on a tile, the ghosts' march, the camera
  settling for the flag slots, the minute after the last input. Each is at most 200 ms late, and only while nothing on
  the globe moves.
- **The frame pace is not fed the sleep.** The loop calls `Sharpness.pause()` as it sleeps, or 200 ms would read as
  the display's own pace (see [Slow frames lower the ratio](pixel-ratio.md#slow-frames-lower-the-ratio)).
- **The click bank's meter asks for frames only while the bank fills** (`refilling`); a full bank sets a timer for its
  next change.

## Under the chat's sheet

**On a phone held upright the globe draws nothing while the chat's sheet is open** (`cover`, set by the play screen).
The sheet hides all of the globe but a thin strip under the status bar, and a player reads and types there for minutes:
each touch and key counted as input, so the globe went on spinning and drawing 30 to 40 frames a second under it, with
the chat's own work on the same main thread (see [Live chat](chat.md#drawing-the-log)).

- **A covered tick runs the globe's clock and draws nothing**: no spin and no frame. The step before a frame still runs,
  since game time lives in it: a bomb lands and clangs, a ghost goes back one by one (all at once as the sheet closed, a
  newcomer saw them for what they are). What changed meanwhile is drawn on the first tick after the sheet closes.
- **Under the sheet the clock runs at the idle tick's pace, even while a blast moves.** Each display frame asked for
  wakes the main thread, drawn or not, and the chat shares that thread. A clang is then up to 200 ms late, and two of one
  wave can sound as one. Measured with the chat open on an emulated phone: 180 ms of main thread a second, against 211
  at the display's pace and 149 with no clock.
- **A frame something waits for is still drawn**: a capture, a flag's preview, the first frame of the whole map.
- **Not sideways**: there the sheet is a drawer and the globe stays in view beside it. **Not the other sheets**, for
  now: the chat is the one a player keeps open.
- **Apart from the minigame's `sleep`**, which stops the loop: each is undone on its own, so a sheet closed during a
  match does not wake the globe under it. A globe built again under the sheet starts covered.

## Traps

- **Only a drawn frame culls the tiles** (`TileField.cull` runs after `drawsFrame` said yes, with the camera as it is
  drawn).
- **The uniforms the tile pass reads are written before the render, not after.** Written for the next frame, a size for
  a frame that is then skipped never arrives, and the tiles stay drawn for a zoom the outline has left.
- **`preserveDrawingBuffer` stays off.** A skipped frame draws nothing, so the last frame stays on screen; a drawn frame
  clears and redraws everything. `capture()` must read the buffer in the same tick as the render (see [Sharing the
  globe](sharing.md)).
- **An endless animation on the globe would keep the loop drawing for days.** A mark that stays (a mine, a trap) is
  drawn still.

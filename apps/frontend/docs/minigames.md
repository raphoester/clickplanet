# Minigames (`src/app/minigames/`)

**A minigame opens inside `/play`, over the globe, and the page decides no rule of it.** The server plays the battle;
the page sends what the player pressed and draws what it hears. The backend's side: the backend's
[Minigames](../../backend/docs/minigames.md).

## Testers only, and out of the main bundle

- **The entry is behind `?battleTest=1`**, as `?shekelsDemo=1` is, and the server's practice switch is off in
  production. Without the switch the page builds no minigames backend and opens no stream: a normal player holds the
  same streams as before.
- **The organised battles use the same layer** ([Lobbies](lobbies.md)): with `?battles=1` the layer mounts only while
  the player sits in a lobby, and `practice={false}` hides the practice room's entry.
- **Everything of it loads lazily**: `main.tsx` imports the backend with `import()`, and `PlayScreen` loads
  `MinigameLayer` with `lazy()` (as the backoffice loads its pages). The main bundle carries only that stub, the
  `minigames` field of `Backends`, and the globe's `sleep` and `flyToPoint`.
- **One cost is not lazy: Three.js is one module**, so the bundler keeps it in one chunk, the one `/play` loads first.
  The Three.js classes that only the battle uses (cone, cylinder, ring, shape and sphere geometries) land there too:
  about 11 KB gzipped on `/play`. A new Three.js class in `plane/` grows `/play`, not the battle's chunk.

## One page: the globe sleeps under the battle

- **The battle starts with the globe's own flight to the province** (`flyToPoint`, the globe's own camera flight).
  The main UI fades out and `#root` turns inert at the same time, so no tap reaches it.
- **When the flight lands the globe sleeps** (`sleep(true)`: the frame loop stops, the controls turn off; see
  [Render on demand](render-on-demand.md)). The battle fades in as a portal on `body`, above `#root`.
- **Nothing of the main page unmounts**: its streams stay open and its stores keep listening, so the map, the chat and
  the counts are current when the battle ends.
- **At the end the battle fades out and the globe wakes where it slept**, on the province; the main UI comes back.

## The page predicts only its own plane

- **`plane/` is the lab's drawing and netcode** (`apps/battle-lab-plane` on its branch), moved here. Its `Battle`
  class is a mirror: it predicts the player's own flight, shots and bombs at once, and draws every other thing from the
  server's ticks. The rival is drawn from interpolated ticks, a p90 jitter behind.
- **Inputs go up in batches** (`InputSender`): one `SendInputs` call in flight, the commands queued since in the next
  one, at most 16, and calls at least 66 ms apart (`CALLS_APART_MS`): on a fast link the page would otherwise send one
  call per frame, and no interceptor limits these calls. Its round trip is the latency the prediction corrects with.
- **The match's board must be the board the page draws.** A battle on another board does not load and says so: its
  ground is read from the page's own terrain and lattice.

## A restart ends the battle, and the page says so

- **A backend restart loses the match** (it lives in memory). The store keeps the match played in `sessionStorage`; a
  stream that comes back with no match within 1.5 s means the match is gone, and the layer tells the player the server
  restarted. This also holds after a reload.

## Colours and sound

- **The battle's canvas and 3D files are outside the design system**, as the globe is (`DESIGN.md`); the test that
  hunts hex colours skips `app/minigames/plane/*.ts`. The HUD over them is DOM and uses the tokens.
- **Its sounds follow the page's sound setting**, and the phone buzzes only where `navigator.vibrate` exists.

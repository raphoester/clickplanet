# The opening

**Every load of `/play` opens like a console game.** The camera starts far out in space, the globe a dot, and flies
in to the player's country in 1.25 s (`OPENING_SECONDS`). As it arrives the flag lands with a thump, and then the
screen's zones slide in from their own sides in 250 ms (`HUD_IN_MS`). Before, the page appeared with the screen
already there and the globe still at its start view.

- **Where it lands** (`createGlobe`, `opening.begin`): a first visit on its country's front shot (see [The front, for
  a first visit](front-guide.md)); a Discord ping's `?lat=&lon=&zoom=` on the attack; any other page on the whole globe
  at the resting zoom, turned so the flag's own country (its biggest landmass) faces the player. A flag with no land on
  the board lands on the start view. The resting zoom keeps the idle spin as it was (see [Drawing only when something
  changed](render-on-demand.md)): it turns from where the opening landed.
- **The path** (`domain/opening.ts`, `openingShotAt`): from a tenth of the landing's zoom (`FAR`) and 1.1 rad west of
  it (`SWING_RADIANS`), eased at both ends, the zoom by ratio, so the globe grows at one pace from a dot to the screen.
- **It waits for nothing.** It starts on the first tick the globe draws, while the tiles still load: the clock starts
  on that tick (`next`), not when the globe was built, so a slow first frame does not eat the flight. The loading card
  shows over it as before.
- **The thump** is `land` in `synths.ts` (a low sine falling from 130 to 50 Hz and a short muffled pat of noise, under
  a quarter of a second), under the click's switch. It plays only when the camera comes down on its own. Audio is
  locked until a gesture (see [Sound](sound.md)), so on a fresh load it is usually silent: by design of the browser.
- **The zones** (`app/play/opening.ts`, `openingHud.css`): `data-opening` on `<html>`. `out` while the camera flies:
  the status bar, the season chip, the dock, the tab bar, the desktop menu, the chat and a phone's chat balloon are
  off the screen, transparent and take no pointer. `in` once the camera is down and the zones are drawn (`ready`): a
  250 ms animation from their side, set before the paint so a zone drawn then never shows in place for a frame. The
  zones come only once the globe is ready, as before: when the camera lands first, they slide in when they come. The
  CSS moves `translate` and `opacity` only; `translate` adds to a zone's own transform (the season chip's centring).
  Once slid in, a globe built again (HD graphics) draws them in place.

## Never in the way of the first click

**Any `pointerdown`, `wheel`, `keydown` or `touchstart` cuts it short at once**, read on the window in the capture
phase (`listenForSkips`), so a panel that stops an event still counts it. A mouse moving over the page does not.

- **The screen shows at once**, with no slide.
- **On the globe, the camera stays where the player grabbed it** (`Opening.grab`, from OrbitControls' `start`, as any
  flight is let go). Grabbed far out, it stays far out: OrbitControls' `minZoom` starts at the opening's first zoom and
  follows the camera back up to `MIN_ZOOM`, so it is never snapped in. The globe takes clicks during the flight as at
  any time: far out, a click flies down to a territory (see [A territory, from orbit](territory-card.md)).
- **Anywhere else** (a key, the loading card), **the camera is set down where it was going** on the next tick
  (`Opening.skip`). The window hears a press on the globe before OrbitControls does, so `grab` after `skip` cancels the
  jump.
- **With `prefers-reduced-motion`**, nothing plays: the camera starts on the landing and the screen is there.
- **Once a page load.** `opening` is one object for the page: a globe built again later starts on its landing.

## The front guide comes after it

The guide's flight to the front waits for the opening (`Opening.whenDown`): it flies on the tick after the camera comes
down, or after a skip sets it down. When the player took the globe during the opening, the guide does not fly, as when
the player takes it before the guide's own flight (`Pilot.cancel`). The tap hand hides while the opening flies, as it
does in any flight.

## What it costs

The opening is a camera flight: one shot a tick, as a click's flight to a territory. No frame is drawn that a flight
would not draw, and after the landing the loop settles as before. Not measured on a real phone; the far frames draw a
small globe, fewer pixels than the landing's.

## Checked

`opening.test.ts` (the path, the clock, a skip, a grab, reduced motion, the guide's order) and
`app/play/opening.test.ts` (the inputs that cut it short, the zones' stages). Looked at in headless Chrome on the fake
at 1440×900 and 390×844, a first visit and a returning player, a click and a key during the flight, reduced motion,
and `?fakeBoard=earth-2`. Not heard on a real iPhone.

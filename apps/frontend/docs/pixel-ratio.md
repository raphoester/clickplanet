# HD graphics and the pixel ratio

The pixel ratio is how many drawing-buffer pixels (the pixels the GPU actually draws) stand for one CSS pixel. A retina
screen has 2 or 3.

## The HD graphics setting

**"HD graphics" in Settings turns on three things** (`graphicsOf` in `graphics.ts`):
the screen's pixel ratio capped at 2 at rest, the earth's own shader with the sea's glint, and the tiles' compact layout (see
[What a tile costs on the GPU](tile-layout.md)). Off, the ratio is 1. Changing it rebuilds the globe: `rendering` is in
`useGlobe`'s dependencies.

- **Why HD can be turned off.** The pixel ratio and an older per-shader light once turned the globe almost white and
  flickering for players on Windows Chrome with an Intel GPU (ANGLE on Direct3D 11). It could not be reproduced on a
  Mac, on SwiftShader, or on a Windows laptop with the same GPU. A player who sees a broken globe turns HD off.
- **HD is on by default.** The owner chose it for everyone and took the risk of the white globe. The old saved value
  `"plain"` reads as the default, since every page saved it on its first load whether the player chose it or not; off
  now saves `"soft"`.
- **Off is the old code, not the new code times zero.** The plain earth is the same shader without the glint; the plain
  tiles are 32-bit floats alone. So a player with the bug gets back exactly what worked.
- **Ratio capped at 2.** At 1 the browser stretches each frame and the globe is soft. Past 2 is more than twice the
  work again for a difference nobody sees at arm's length.
- **No player gets antialiasing** (smoothing of edges by drawing each pixel several times). It cost about 60 MB of GPU
  memory per million pixels: 167 MB on a 1440 × 900 screen at ratio 2. The shaders' own one-pixel feathers already
  soften the edges.

## `?gfx=`: finding the white-globe bug

**The URL wins over the setting, part by part.** With `gfx` in the query only the parts it names are on, so `?gfx=`
alone is the plain globe. Words add up: `ratio`, `adaptive`, `earth`, `compact`, `all` (what HD turns on), `aa`
(antialiasing, which no player gets).

To find which part breaks a player's globe:

1. Send `https://clickplanet.lol/play?gfx=all`. It must show the bug.
2. Send `?gfx=ratio`, `?gfx=earth`, `?gfx=compact`, one at a time, and ask which come out white.
3. Ask for `chrome://gpu`: it names the driver.

**Not done yet:** once the culprit is fixed, remove the URL switches. The setting stays.

## Touch gestures

On ClickPlanet, a touch drag or pinch that moves the camera temporarily caps HD at 1.5 (`GestureRatio`).
At a starting ratio of 2 the GPU draws 56.25% as many pixels. The board, input coordinates, zoom thresholds
and HTML keep their usual sizes. A tap never starts the cap. The first frame at least 200 ms after the last
drag restores the current resting ratio, including any screen or adaptive change during the gesture.
The image slots keep their HD allocation. Flag uploads and the next ranking wait for the full-size view
so the smaller canvas never counts as a zoom or changes which flags get a sharper image.

An explicit `?gfx=` setting or a director bypasses this behaviour. A capture or flag preview restores the
resting ratio immediately. The temporary frames are excluded from the optional visit-wide measurement below.
To compare on a phone, drag and pinch on the ordinary page and on `?gfx=all` at the same zoom. Check that
the canvas returns to the same size, including after rotating the phone or leaving the page mid-gesture.

## Slow frames lower the ratio

**Behind a build flag, `VITE_ADAPTIVE_RATIO=on`, off in production.** With it, HD graphics lowers the ratio from 2 to
1.5 to 1 when the globe's frames come slow (`Sharpness`; the rule is `FramePace` in
`@clickplanet/globe/domain/framePace.ts`). Most players are on phones and never open Settings, and the territory layer
runs on every pixel at every zoom, so ratio 1 draws a quarter of the pixels of ratio 2. The flag is a build variable of
the `clickplanet` worker in Cloudflare, so the rule can be switched alone, with no other change. `?gfx=adaptive` turns
it on in one browser. Turning the flag on is the owner's call.

- **Why it is off.** On an iPhone the rule drew the globe at ratio 1, pixelated. iOS caps a page at 30 frames a second
  in Low Power Mode (and maybe when hot). The rule had read the display's pace at load (16.7 ms) and not again, so a cap
  that came mid-visit made a fast phone read as slow. A lower ratio does not lift the cap, so it went to 1 and the old
  rule kept that in storage for every next visit.
- **A step must pay, or it is undone.** After a step and a new window of 60 frames, the median frame must be at least
  15% shorter. If not, the pixels were not the cost: the ratio goes back and nothing more is lowered in that visit.
  15% means the pixels were at least about a third of the frame. A browser cap gives the same median at every ratio,
  and is undone.
- **For the visit only.** The lowered ratio is held in memory, never in storage, so no browser stays stuck low. The cost:
  a phone that is slow every visit pays its slow frames again (about 5 s) each time. The globe removes the old
  `clickplanet-pixel-ratio` key once.
- **Slow is a median over 60 frames above 1.75 times the display's own interval**, and never less than a sixtieth of a
  second, so a 120 Hz phone at 60 frames is not slow. 2 times was rejected: display frames come in steps (16.7, 25,
  33.3 ms), and 2 × 16.7 is a step itself, so a frame a hair early or late would flip the answer. 1.75 × 16.7 = 29 ms
  sits between the steps of every common screen.
- **A frame is measured only between two ticks that both drew.** Rendering is on demand (see [Drawing only when
  something changed](render-on-demand.md)). The tick after one that drew nothing is the display's own pace; the last 5
  are kept, including those read while the board loads.
- **Left out of the median**: the 3 s after the tiles are read (shaders compile, tiles upload), the 3 s after a change of
  ratio, a gap of more than 1 s (a hidden or frozen tab), and the tick after the loop slept.
- **Not lowered** with HD off, with `?gfx=` (unless it names `adaptive`), or in a clip or player video, whose director
  draws every frame.
- **ClickPlanet applies a ratio change before drawing.** Resizing clears the canvas, so the loop draws that frame
  even when the camera is still. The per-frame uniforms and outlines use the new drawing-buffer dimensions.

## Sizes

- **Every size in pixels on the globe is a CSS pixel**, multiplied by the ratio on its way to the GPU: a tile's size,
  the outline's width, the least size of a mark or a debris. So are the zoom thresholds (`coarseHandover`,
  `flagPaint`), or a sharper screen would hand over at half the zoom. What is measured against `gl_PointSize` stays in
  drawing-buffer pixels: `pixelsPerRadian`, the one-pixel feathers.
- **Read the ratio back from the renderer, never from `window.devicePixelRatio`.** A ratio that changes with no
  `resize` (a browser zoom, a step down) then leaves the frame no sharper, but every size still agrees with every other.

# A finger iOS took for its swipe back

**On an iPhone, a swipe from the left edge is Safari's "back".** When the swipe starts on the globe and iOS takes it
and lets it go, the page gets the finger's `pointerdown` and never its `pointerup` or `pointercancel`
([WebKit bug 239014](https://bugs.webkit.org/show_bug.cgi?id=239014)). No page can turn the gesture off:
`touch-action` and `overscroll-behavior` do not reach it.

**OrbitControls then follows a finger that is gone.** Every gesture after reads as a pinch against it: a drag zooms,
the globe slides, a tap moves it before the click lands, until a reload. Three.js has no fix of its own.

- **`endStrayFingers` (`@clickplanet/globe/strayFingers.ts`) ends such a finger with the `pointercancel` iOS owed**,
  dispatched on the canvas, so OrbitControls and the globe's press trackers let go of it.
- **It trusts the touch events' count of fingers, which iOS keeps right.** On a `touchstart`, a pointer kept past
  `targetTouches.length` is stray, the oldest first; a finger's `pointerdown` comes before its `touchstart`, so the
  first drag after the swipe already turns the globe. On a lift, only a count of zero is trusted, because the lift's
  `pointerup` and `touchend` come in either order. A hidden page keeps no finger down.
- **The canvas's `releasePointerCapture` releases only what it holds.** OrbitControls releases the capture of the last
  finger it let go of, and releasing a pointer the browser already ended throws `NotFoundError`.

`strayFingers.test.ts` runs the real OrbitControls in jsdom through the swipe and the drag after it.

# The click's juice

**A take gets a puff of the flag's colours at its tile, a streak count, a rising pitch and, on a phone, a buzz.** One
click paints one tile of a million, and the colour change alone is hard to see. It lives in `packages/globe`
(`clickJuice.ts`, `clickBuzz.ts`, `domain/clickStreak.ts`), and Country Clicker plays it too.

- **The puff has no number and no "+1"**: it says where the click landed.
- **The streak is the bare count, with no "×"**: it multiplies nothing, and "×" is the game's sign for a real factor (a
  battle's "Points ×3"). It shows from the second take in a row. **A pause of 1.5 s or a refused click breaks it.**
- **The streak sits directly over flags.** ClickPlanet gives the gold digits a solid dark outline and a short
  shadow to keep the count legible over light tiles, dark tiles and borders.
- **The pitch rises a semitone a take, up to 12, and drops when the streak breaks.** The random detune is smaller in a
  streak, so each step is heard.
- **What counts is a take as the page counts it**, at the click, painted before the server answers (see [Rolling back a
  refused click](click-rollback.md)). A hit on a shield counts too: breaking shields is the hardest clicking there is.
  Its puff is steel, not the flag's colours: the tile was struck, not taken. The hit on a tile's last shield breaks it,
  with a crack; the page knows the shield count, so it knows which hit is the last. A click on the flag's own tile and
  the bonuses' taps do not count.
- **The puff and the streak stay on their tile**: they are placed again each frame as the globe turns, and hidden behind
  it.
- **It draws no frame of the globe.** It is DOM over the canvas, moving only `transform` and `opacity`, which the
  compositor plays alone, so the globe's loop stays asleep (see [Drawing only when something
  changed](render-on-demand.md)). At most 4 puffs at once.
- **Reduced motion**: no particles and no bump; the streak still shows and fades.

## Worn capture effects

ClickPlanet supplies an optional `takeEffect` to the shared puff. The globe reads the account's current
`worn.effect` on a visible take. A missing or unknown piece leaves the ordinary puff in place. A shield
always keeps its steel, including when its hit lands on the third step of a streak. The existing streak
alone sets the cadence. Every third step that takes a tile shows the eagle, curling wave or beating Void heart.
The Void's tendrils pull back into the tile as the heart contracts. This plays independently of the world event.

The [effects](../src/app/cosmetics/effects/) clone two local SVG templates per design on demand. The puff owns
position, visibility, the four-puff limit and the 500 ms lifetime. The shop shows a take followed by
the crest. Tray thumbnails use the still crest. Reduced motion shows the still and hides replay.
The [holder card](tile-holder.md) offers the same replay on request, inside the card. This is the
holder's **current** appearance from the batched public cache. The ledger records no cosmetic history,
and individual clicks never trigger an appearance request.

## The buzz

- **Only a take or a hit buzzes**, and the break of a last shield buzzes longer. No bomb, no refusal.
- **Touch only**: the click's `pointerType` is `touch` or `pen`, or, with none, `(pointer: coarse)`. A mouse never buzzes.
- **A least gap per buzz**, so a fast thumb is not one long buzz. Nothing in a hidden page.
- **iOS Safari has no `navigator.vibrate`**: nothing buzzes there, and nothing fails.

## The switch

**"Click effects" in Settings, on by default, turns off the puff, the streak, the pitch and the buzz**, so they can be
measured against the plain click. `globe.ts` reads it at each click, so a toggle needs no new globe.

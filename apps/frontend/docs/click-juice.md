# The click's juice

**A take feels alive.** One click paints one tile of a million, and the colour change alone is hard to see. So a
take the page counts gets two things, and nothing more:

- **A puff at the tile**: ten round particles in the flag's colours, outlined in ink, fly off the tile and fade in
  0.4 s. No number and no "+1": it says where the click landed.
- **The streak above the tile**: "2", "3", …, the bare count in Luckiest Guy and gold, above the last tile taken, from the
  second take in a row. Each take bumps it and makes it a little bigger, up to 12 (`STREAK_PEAK`); the count goes on
  past it. A pause of 1.5 s (`STREAK_BREAK_MS`) or a refused click breaks it: it fades and counts from 1 again.
- **The tile click's pitch rises with the streak**, a semitone a take up to 12, and drops back when it breaks: the
  Peggle trick. Its random detune is smaller in a streak, so each step is heard (`click` in `synths.ts`).

**Both stay on their tile**: `update`, called each frame with the rally's flags, places them again as the globe
turns, and hides them while their tile is behind it. A drag never leaves them floating where the screen was.

The streak is the one number on screen; the tile gets only the particles. **It has no "×"**: it multiplies nothing,
and a "×" is the game's sign for a real factor (a battle's "Points ×3"). Inside a rally the tile's "−0.5" still rises
beside the puff: the price, as [Rally](rally.md) says.

## What counts

**A take, at the moment the page counts it**: the click handler in `globe.ts` paints the tile first and plays the click
(see [Rolling back a refused click](click-rollback.md)), and the juice is drawn there, with the click's sound. **A click on a
shield (a hit) counts as a take does**: breaking shields is the hardest clicking there is. Its puff is in steel
(`--shield`, `--shield-light`), not the flag's colours: it says the tile was struck, not taken. **The hit on a tile's last
shield breaks it**: more pieces, square and bigger, flying farther, and a crack (`shatter`, under the click's switch). The
page knows the count at the click, so it knows which hit is the last. A click on the flag's own tile is no take: it plays
the plain click and leaves the streak as it is. A refused
click breaks it: the bank empty, a frozen budget, a tile out of reach, or the server's refusal that rolls the click back.
The bonuses' own taps (a mine, a trap, a virus, a shield, a rally) do not count.

## The buzz

**A phone buzzes with the click**, through `navigator.vibrate`: a tick of 9 ms for a take or a hit, and a short
shake (`[20, 30, 20]`) for the hit that breaks a tile's last shield. Nothing else buzzes: no bomb, no refused click,
no click on the flag's own tile. It fires at the same place as the puff, in `globe.ts`'s click handler.

- **Touch only.** The click's `pointerType` says it: `touch` or `pen`. A click with none asks `(pointer: coarse)`. A
  mouse never buzzes.
- **A gap per buzz** (`MIN_GAP_MS`, 50 ms for the tick), as the sounds have: a fast thumb is not one long buzz.
- **Nothing in a hidden page, nothing with "Click effects" off.**
- **iOS Safari has no `navigator.vibrate`**: nothing buzzes there, and nothing fails. Android Chrome has it.

## Where it lives

Since 2026-12-09 it is in the shared package `packages/globe` ([Shared packages](../../../docs/packages.md)), and
Country Clicker plays the same juice.

- `@clickplanet/globe/domain/clickStreak.ts` — `ClickStreak` counts the takes on an injected clock, and `streakPitch`, `streakGrowth` and
  `shownStreak` say what a count sounds and looks like. Tested with a fake clock.
- `@clickplanet/globe/clickJuice.ts` (with `clickJuice.css`) — `createClickJuice`: the puff and the streak, as DOM over
  the canvas, as the rally's "−0.5" (`rallyPops.ts`). At most 4 puffs at once, the oldest dropped. The app hands it
  what is its own: the flag's colours, the number's format, and whether motion is reduced. Here the colours are the
  flag's picture's first three (`flagPictureColours`, the clips' arrows' reading), read once per flag; gold until they
  are read. Its jsdom test is `src/globe/clickJuice.test.ts`.
- `@clickplanet/globe/clickBuzz.ts` — `createClickBuzz`: the buzz, its patterns and gaps, on an injected `vibrate` and clock;
  `isTouch` reads the click. Tested with a fake `vibrate`.

## The switch

**"Click effects" in Settings** (`DisplaySettings.clickEffects`, on by default, kept in this browser beside HD
graphics) turns the puff, the streak, the rising pitch and the buzz off, so they can be measured against the plain click.
`globe.ts` reads it at each click, so a toggle needs no new globe.

## Cost

**The puff draws no frame of the globe.** It is DOM, and its particles move only `transform` and `opacity`, which the
compositor plays on its own: the globe stays asleep (see [Drawing only when something
changed](render-on-demand.md)). The streak's bump is a Web Animation on `transform`, its fade a transition on
`opacity`. Each puff is 11 elements, gone after 0.5 s.

**Reduced motion**: no particles and no bump. The streak still shows, at its size, and fades.

# Bombs

A bonus box can hold a bomb (`BonusReward` kind `bomb`), kept until it is dropped
anywhere on the planet. It clears every tile within `radius` of where it lands —
the server's call, not this client's. A hand holds as many bombs as the rules say (`BonusRules.bombs`, one in
production for now), `Charges.bombs`, counted on the slot once they stack (see [Charges](charges.md#the-inventory)): a
drop spends one and puts the bomb away, and the next is aimed again.

**A bomb is aimed or put away.** It is kept until it is dropped, so it cannot stay
aimed: while aimed, a click claims no tile. It is never aimed on its own, not
even when it is caught: the inventory's bomb slot aims it and puts it away
(`Globe.setArmed`), and Escape puts it away. The radius comes from the rules, so a bomb still in hand
after a reload can be aimed. The pieces:
`backends/backend.ts` declares `Bomber` and `BombDrop`, `@clickplanet/globe/domain/blast.ts` the
timeline every screen agrees on, `@clickplanet/globe/domain/holdToDrop.ts` the gesture,
`@clickplanet/globe/blasts.ts` the drawing, and `news/BombNews.tsx` the line at the top.

**No bomb while the rules hold `bombsOff`** (`GetChargeRules.bombs_off`, the backend's `charges.bomb.off`): the
inventory shows no bomb slot, held or not, an aimed bomb is put away as the rules arrive, and `arm` does nothing. A
drop the server refuses then (a page and the server racing) answers a `BombRefusal`, read as `BombRefusedError`: the
bomb is given back, and nothing is said. A bomb held comes back with the slot once a set plays bombs again. A drop of an account with no
flag is refused with the allegiance detail, read as `AllegianceLockedError` (`asBombError`): the bomb is given back.
A drop from a page that holds a stale flag is the held flag's (see [The flag played for](flag.md)).

**It drops on a press held still for 0.7s, never on a click.** A bomb is precious
and a click is also what ends every drag of the globe — releasing a drag over the
planet used to drop it. `HoldToDrop` is the whole rule: a press that moves more
than 6px is a drag, a press let go early is a change of mind, and only a press
held to the end drops. The aiming ring fills in clockwise while it is held. Mouse
and touch go through the same pointer events, so there is one flow and no
two-tap variant for phones. While armed, a click claims no tile, and the
`viewer-canvas--armed` class blocks the long-press callout on iOS.

**The client sends where it aimed, not a tile.** The sea has no tiles, and whether
an aim is land is decided by the server: past one tile spacing from the nearest
tile it is the sea. There the bomb raises a wave (below), or splashes: the bomb is
spent and everyone sees a splash (`BombDrop.tile` undefined, nothing cleared). The aiming ring follows the sphere under the cursor
(a ray against the unit sphere), not the tile picker, which finds nothing over water
and made a ring that followed it blink.

**Rings are meshes, not tiles.** The aiming ring and the closing "incoming" ring
are a flat quad laid on the globe with a per-pixel ring shader
(`@clickplanet/globe/shaders/ring/`). Drawn out of tile discs they broke up over the sea and crawled
as they moved.

**The ground effects are in the tile shader.** The shock wave that throws tiles
outward, the flash and the scorch are computed per vertex from a few uniforms per
blast (`blasts`, `blastRadii`, up to `MAX_BLASTS` at once), so a blast costs a
uniform write per frame and nothing per tile. Each blast slot also owns a flash
sprite and 140 GPU-animated debris points, allocated once and reused.

**The effects are ready before the first bomb.** Built and first drawn when the first bomb a tab saw landed, they
froze the page for about 0.8 s, even on a fast laptop (measured 2026-11-01, after players said the Final Battle
lagged). The globe compiles the whole scene at load (`renderer.compileAsync`), then `Blasts.prime` draws every
flash, debris and ring once at zero opacity, so the graphics driver also finishes its part at load. The first bomb
now draws like any other.

**The clear waits for the explosion.** `BombDrop.cleared` arrives in one event,
and the globe holds it for `IMPACT_DELAY` so the ground goes when the bomb hits,
not when the message lands. Two things keep that honest:

- A tile update that arrives while a clear is waiting **wins its tile**: it came
  after the blast on the wire, so the tile is taken out of the waiting clear and
  the rest of the crater still goes on impact. (Flushing the whole clear early
  instead is what made craters appear before the explosion on a busy map.)
- `PlanetBackend` batches tile updates every 100ms but delivers a blast at once,
  so it **flushes the pending batch first** — otherwise a tile taken just before
  the blast would be applied after it and repaint the crater.

A hidden tab draws no frames, so there the clear is applied immediately.

The dropper's own screen shakes on impact; nobody else's does. Under
`prefers-reduced-motion` nothing moves — no shake, no debris, no displaced tiles —
and the colours stay. A blast off screen gets a red edge pointer with a drawn burst on it
(`blastMark.ts`) — the same component as the bonus box's, which carries a drawn
question mark (`questionMark.ts`). Neither is a character: a glyph is a
different picture on every platform.

## A bomb at sea raises a wave

The backend's rule is in its [bomb doc](../../backend/docs/bomb.md#a-bomb-at-sea-raises-a-wave): the water fills the sea
within its reach and floods the coasts it touches, shields its dams, 2 bombs' work at most. The page draws it; it decides
nothing.

- **The aim.** Over the sea the ring is the wave's: `GetChargeRules.wave_reach`, cyan, with a faint circle between each two
  of its `wave_depth` bands (`blasts.setAim` with `bands`, the ring shader's `bands`). Over land, or while `waves_off`, it
  is the bomb's red ring. Sea or land is the server's call made again on the page (`aimedAtSea` in `@clickplanet/globe/domain/blast.ts`): the
  aim's cell and 24 points around it, half a spacing and one spacing away, give the tiles near it, and a tile within one
  spacing makes it land. The exact tiles while aiming come later.
- **The water.** `BombDrop.wave` holds the reach, the depth and every tile the water reached with `afterMs`. A wave rides
  its bomb's blast slot (`waveReaches`, beside `blasts`): after the fall, a crest of foam runs over the sea at
  `WAVE_SPEED` (9) tile spacings a second out to the reach, the water behind it lighter for a moment (`seaWave.glsl`).
  It is drawn on the sea alone, in the territory layer's coast bands and on the earth's open sea, so the land hides it.
  Under `prefers-reduced-motion` no crest runs: the sea in the reach lights at once and fades.
- **Each tile at its own arrival.** `landingsOf` splits the clear by `afterMs`: each part waits for `IMPACT_DELAY` plus
  its time, where a bomb on land waits `IMPACT_DELAY` alone. A tile update that comes first still wins its tile.
- **Dams.** A tile whose shields the water struck loses them at its arrival, as a click's strike shows (`playHit`), with a
  clang.
- **Sound.** The fall's whistle, then a low rumble and the wash (`wave`), and a clang where the water strikes shields
  (`clang`), both under the bomb's switch.
- **News and chat.** "France's bomb raised a tsunami on Spain and Morocco": the news line names the grounds of the tiles
  the water reached (`groundsHit`, most tiles first), the chat's line the grounds its announcement keeps
  (`BombLanded.grounds`), the first three of each: since 2026-12-01 on a `tsunami` line of its own, after the bomb's
  line, which names the dropper and the fish its blast fried (see [Live chat](chat.md)). The news line is unchanged.
- **Off screen**, the pointer to the newest wave carries a drawn wave (`waveMark.ts`) on the bomb's red.
- **The fake** raises a wave too, guessed with no lattice: along each bearing from the point the nearest tile is the coast,
  and the tiles behind it flood as deep as the water's power there.

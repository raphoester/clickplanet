# Collectible art

Import the four components from [art/index.ts](../src/app/cosmetics/art/index.ts). The caller supplies the real
flag, name, earned title, localized description and any interactive control. The illustration is hidden from assistive
technology and ignores pointers. A pin or reaction needs a label on its host. No lettering is drawn into the SVGs.

| Component | Designs | Placement |
| --- | --- | --- |
| `NameplateArt` | `nameplate.solar`, `nameplate.aurora`, `nameplate.tidal`, `nameplate.pl` | Wrap the identity. Use `size="showcase"` in a width-constrained preview or `size="tag"` directly inside the map pill. |
| `ProfileArt` | `frame.orbit`, `frame.pl`, `frame.<season>` | Wrap the identity row. The frame grows with its contents and inherits their type size. |
| `SupporterPin` | `season` such as `season-2`, `2` or `demo` | A postage stamp, paired with the season's localized name or date. |
| `EmoteArt` | `emotes.rivals`, `emotes.pl` | The reaction indices in order are 0 celebration, 1 defeat, 2 diplomacy and 3 betrayal. |

A numbered season selects the same enamel on the frame and pin even after another season starts. The local demo
catalogue uses `frame.demo` and `badge.demo`. A new season naming scheme needs a matching entry in `edition`.
Unknown designs leave the identity intact. A missing pin or unsupported reaction renders nothing.

## Layout and cost

- [Map tags](player-tags.md) get one absolute decoration behind the existing flex items. The positioned
  `.click-plate` provides the stacking context and clips the ends. Their width is the pill's existing inline padding.
  Keeping the name a direct child preserves the same available width, ellipsis, overlap and tap bounds. Do not wrap
  the flag, worn title and name in a new flex item. A standalone tag preview needs the same positioned pill.
- Give the showcase a definite available width. Its wings follow the width of the preview up to 600px. Its center
  grows vertically as the live name wraps. Leave height automatic and use `bdi` around a player name. Without
  container units the identity falls back to a plain enamel plate.
- All pieces are legible at rest. The showcase adds a moving reflection and glints when motion is allowed.
  The compact pill catches a glint on its two 2px rails when pointed at, in the owner's dock and in an actual-size
  preview. Other players' idle tags create no animation layer. Both effects use transform and opacity, respect
  reduced motion and honor the globe's idle pause. Each illustration owns its paint servers and
  mirrored shapes through React `useId`. Multiple copies can coexist and unmount independently.
- The supporter stamp has no ribbons, laurels, scroll or crown. Keep earned titles and official roles separate.
  Resolve ownership, the worn design and any season date before rendering the art.

## Local review

From `apps/frontend`, run the following to write an offline sheet with the actual components and styles.

```sh
./node_modules/.bin/vite-node src/app/cosmetics/art/fixture.tsx > /tmp/clickplanet-cosmetic-art.html
```

Open the file locally. Compare each plain map tag with its decorated twin. Check the narrowest preview with a long
name and an RTL name, then enable reduced motion. The sheet uses sample identities and installed fonts. It is
outside the app's entry points. Run the focused suite with `npm test -- src/app/cosmetics/art`.

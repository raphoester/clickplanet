# Collectible art

Import the identity art from [art/index.ts](../src/app/cosmetics/art/index.ts) and capture previews from
[effects/index.ts](../src/app/cosmetics/effects/index.ts). The caller supplies the real
flag, name, earned title, localized description and any interactive control. The illustration is hidden from assistive
technology and ignores pointers. A pin or reaction needs a label on its host. No lettering is drawn into the SVGs.

| Component | Designs | Placement |
| --- | --- | --- |
| `NameplateArt` | `nameplate.solar`, `nameplate.aurora`, `nameplate.tidal`, `frame.pl`, `frame.pw`, `frame.void`, `frame.orbit`, `frame.<season>` | Wrap the identity once. Use `size="showcase"` in a width-constrained profile or preview and `size="tag"` directly inside a positioned `.click-plate.player-tag`. |
| `SupporterPin` | `season` such as `season-2`, `2` or `demo` | A postage stamp, paired with the season's localized name or date. |
| `EmoteArt` | `emotes.rivals`, `emotes.pl`, `emotes.pw`, `emotes.void` | The reaction indices in order are 0 celebration, 1 defeat, 2 diplomacy and 3 betrayal. |
| `CaptureEffectPreview` | `effect.pl`, `effect.pw`, `effect.void` | Use the same illustrations as on the globe. A thumbnail holds the crest at rest. |

Pass the same frame ID to both sizes. Sunwing, Polar ice and Tidal keep their published `nameplate.*` IDs
in the `frame` slot. [canonicalFrameId](../src/domain/cosmetics.ts) maps the historical
`nameplate.pl` alias to `frame.pl` so older appearances use the same eagle crest and feathered wings.

A numbered season selects the same enamel on the frame and pin even after another season starts. The local demo
catalogue uses `frame.demo` and `badge.demo`. A new season naming scheme needs a matching entry in
[edition](../src/app/cosmetics/art/edition.ts).
Unknown designs leave the identity intact. A missing pin or unsupported reaction renders nothing.

## Layout and cost

- [Map tags](player-tags.md) keep the flag, worn title and name as direct flex items. A single absolute layer
  behind them paints the whole frame. The map measures and hits only the original pill, so equipping an item
  preserves name truncation and the tiles a player can tap. The shop and dock reserve room for the entire frame.
- [TagTrim](../src/app/cosmetics/art/TagTrim.tsx) redraws the showcase silhouettes with fewer facets at map size.
  At least 36px on each side leaves 8px between the 28px ornaments and the identity. The enamel bed grows with the
  name. Only its rails clip the reflection. Keep the 108 × 44px minimum and any overflow in
  [PlayerTag.css](../src/app/tags/PlayerTag.css) in sync with [playerTags.ts](../src/app/viewer/playerTags.ts).
  When there is too little space between tags or at the map edge, the finish's `--trim-rim` colors the original pill.
- Give the showcase a definite available width. Its wings follow the width of the preview up to 600px. Its center
  grows vertically as the live name wraps. Orbit's streaks can run behind the center, but the planet and comet
  each scale to the space left beside it so a long name keeps both in view. Leave height automatic and use
  `bdi` around a player name. Without container units the identity falls back to a plain enamel plate.
- All pieces are legible at rest. The showcase adds a moving reflection and glints when motion is allowed.
  The tag catches a glint on its two 2px rails when pointed at, in the owner's dock and in an actual-size
  preview. Other players' idle tags create no animation layer. Both effects use transform and opacity, respect
  reduced motion and honor the globe's idle pause. Tags use static paths without IDs. Larger illustrations own
  their paint servers and mirrored shapes through React `useId`. Multiple copies can coexist and unmount independently.
- The supporter stamp has no ribbons, laurels, scroll or crown. Keep earned titles and official roles separate.
  Resolve ownership, the worn design and any season date before rendering the art.

## Adding a set

Poland (`pack.pl`) and Palau (`pack.pw`) each have a shared map and profile frame, four chat reactions
that equip together and a capture effect. Each slot is independent. A winner's set uses a curated country code
so the art stays available to owners across seasons, including when a set leaves the catalog. Only a supporter
edition uses the numbered season to choose its enamel.

The [Void](void-art.md) set uses the event's black tendrils and wet plum highlights. The heart on the
showcase beats every 1.5 seconds. The map trim and thumbnails stay still. The set works between events.

1. Pick a stable code. Use a two-letter lowercase country code for a winner or a distinct theme like `void`
   for a set without a country. Use `pack.<code>` for the product, `frame.<code>` for the
   shared frame, `emotes.<code>` for the reactions and `effect.<code>` for the capture effect. Keep published
   IDs stable. The old `nameplate.pl` alias applies only to Poland.
   The [server catalog](../../backend/docs/cosmetics.md) uses `emote_pack` for the
   client’s `emotes` slot. Use a unique test price reference. For a local sample follow
   [fakeCosmetics.ts](../src/backends/fakeCosmetics.ts), where amounts are in minor units.
2. Register the product and pieces in [cosmeticSets.ts](../src/app/cosmetics/cosmeticSets.ts). Supply the country
   or `undefined`, name keys, finish, frame sides and crest, and reaction face. The collection, equipped look and chat picker share this
   entry. Localize the names in every language. Only the server can put a product on sale or grant it.
3. Give each set a distinctive combination of motifs. For a new motif, extend the relevant helper in
   [art](../src/app/cosmetics/art) and the typed options. Reuse the material, pose and motion helpers.
   Draw the compact version in [TagTrim](../src/app/cosmetics/art/TagTrim.tsx). Register the effect ID and
   renderer for both poses in the [capture effect map](../src/app/cosmetics/effects/captureEffect.ts).
   Check the showcase against the worn profile.
   In the widest bed a long name leaves just 81 units on each side of the 600-unit canvas. Keep identifying
   details in that space or scale them as Orbit does. Allow for the entire ink stroke at every tip.
4. Provide four unique, stable plain-text fallback lines on the same entry in victory, defeat, truce and
   betrayal order. Register the same lines in the [chat server's emote catalog](../../backend/internal/chat/internal/messages/emotes.go).
   Keep the text readable in moderation, quotes and older clients. Localize accessible labels
   separately. Test the mapping in [cosmeticSets.test.tsx](../src/app/cosmetics/cosmeticSets.test.tsx).
5. Add the product to `ShopProduct`, `journeyProduct`, the server’s
   [product allowlist](../../backend/internal/shop/internal/journeys/journeys.go) and the
   [backoffice filter](../../backoffice/src/shop/ShopFunnel.tsx). Report the set id for a purchase.
   Register wallet goods in [the client](../src/domain/wallet.ts), [the fake](../src/backends/fakeWallet.ts)
   and [the server](../../backend/internal/shop/internal/wallet/catalog.go).
6. The offline sheet includes each registered frame and chat pack. Review the capture effect in the game too.
   Run the art, collection, worn identity, chat, journey and server catalog tests. Verify all four emotes become
   available in chat on delivery and remain visible in past messages after a refund removes the pack.

## Local review

From `apps/frontend`, run the following to write an offline sheet with the actual components and styles.

```sh
./node_modules/.bin/vite-node src/app/cosmetics/art/fixture.tsx > /tmp/clickplanet-cosmetic-art.html
```

Open the file locally. Compare each plain map tag with its decorated twin. Check the narrowest preview with a long
name and an RTL name, then enable reduced motion. The sheet uses sample identities and installed fonts. It is
outside the app's entry points. Run the focused suite with
`npm test -- src/app/cosmetics/art src/app/cosmetics/cosmeticSets.test.tsx src/app/cosmetics/renderArt.test.tsx`.

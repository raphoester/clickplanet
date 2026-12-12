# Player tags

A small pill on the globe shows who clicked: the flag they clicked for, their worn title and their name, at the tile
of their last click.
Country Clicker shows a seat's name the same way: both games draw it with `createClickPlates` in
[`packages/globe`](../../../packages/globe/CLAUDE.md), which knows no game; the caller fills each plate.

- **One tag per player**, at their last click. A new click moves it and starts its clock again.
- **The flag is the click's, not the player's**: the country the click painted, from the same stream update. A next
  click for another flag changes it on the same tag. So the flag needs no read and is there with the name.
- **The fade is the answer to a crowd, with no cap on the count**: 8 s whole, then 2 s of fade. 50 named players
  clicking 25 times a second in one region, 56 plates, kept 60 frames a second on a phone-sized page with the CPU
  slowed 4 times.
- **No name covers another** (`shownPlates`): a tag that would cover an older one waits hidden until there is room. A
  tag behind the globe is hidden.
- **A fade only changes opacity.** Both games reuse the projected boxes for hit testing and overlap until the camera,
  canvas, tag positions or measured sizes change, or a tag expires. An expired tag frees its space immediately.
- **Only clicks since the page loaded**: nothing is read back at load.
- **Never the page's own click**, nor a tile update that names the page's own account (another tab).
- **A bonus that changes many tiles is one click at its origin**: a spread or an enclosure tags the tile clicked, a
  bomb its point of impact, a virus the tile it was used on. A virus's later ticks show none.
- **No tag for a change no player clicked**: a strike on a shield alone, a mine that explodes, a trap, a revert, an
  operator's write, a board switch, a season's wipe.
- **The stream carries the account id alone** (`by_account_id` on a clicked `TileUpdate`, `BombDropped` and a virus's
  use: 38 bytes more on a clicked update). The name and the title come from the [nameplates](nameplates.md) and
  [badges](badges.md) stores, which batch and keep, so a player who clicks 100 times is read once. The pill stays hidden
  until the name is read.
- **Each plate is a React root.** `PlayerTag` reads the [worn nameplate](cosmetic-art.md) by account from the
  public cosmetics store. The flag, earned title and name stay direct children. The wings and crest extend beyond
  the measured pill and take no taps. Equipping preserves the name's available width and every player's hit box.
- **Names take priority over decorations.** After choosing which names fit, the globe checks the room around
  each visible pill for the full illustration. At the canvas edge or where two illustrations could overlap, the
  pill keeps only its colored rim. Checking the same clearance for every name allows equipment to arrive later
  without another layout. A fade alone never repeats the check.
- **A whole tag needs no frame**: it is placed when the globe draws or on the idle tick. Only a fading tag asks for
  ticks, for its 2 s (see [Drawing only when something changed](render-on-demand.md)).
- **"Player names on the map" in Settings**, on by default.

## A click on a tag

**A click on a tag opens its player's card**, the card a name in the chat opens, on the flag the tag wears, as the
holder card shows its take's flag. It takes no tile: a tag covers the tiles under it for a tap, a hold and a hover.

- **The tag still takes no pointer: the globe asks the plates which tag a tap fell on** (`at`), as it asks the bonus
  box. A tag that took the pointer, as a rally's pin does, would stop every drag that starts on it, and the tags stand
  where players click. So a drag that starts on a tag turns the globe, and a drag that ends on one opens nothing
  (`ClickOrDrag`).
- **While something is aimed, every tap aims**: a bomb, a virus, a mine, a trap, a rally or a pin. No tag is lit and
  no card opens.
- **A mouse on a tag lights it**: the name underlined, as every name that opens a card, the plate a little brighter,
  and the hand on the globe's box. The tile under it gets no hover light and no holder card. A finger has no hover.
- **The cost: a tag hides the tiles under it from a tap.** Tags stand where players fight, so a tap meant for one of
  those tiles opens a card. A hidden tag (behind the globe, or held back by an older one) covers nothing.

## Trying on a piece

The card remembers which clicks came from a tag so the collection knows where the player found the piece.
A tag still opens the card first. A separate press on the card previews the chosen piece on the viewer.
The card refreshes the public worn slots on opening. The earned title, official crown and streak keep their own sources.
A season supporter pin keeps its original season even after that offer ends.

The same look appears in You on desktop and phone. The dock uses the rim on small laptops to leave space
for XP and coins. A matching country nameplate can be tried in You, and a
current season pin in the season details. The collection decides which pieces can be opened. If an offer disappears
before the press, the current panel stays open.

## The fake

With `VITE_FAKE_BACKEND=1`, six named players walk and click, with a long name, an Arabic name and guests. In the
console, `crowd(50)` makes 50 named players click around the last tile clicked.

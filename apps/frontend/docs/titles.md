# Titles

**The server decides the titles and keeps them; the page draws what it sends, in its order** (see the backend's
[Progression](../../backend/docs/progression.md)). Only the highest rank of each track is ever sent, shown or worn, so
the client never filters, and one take that jumps two ranks is one unlock.

- **A title this build does not know still shows**: an unknown track with its steps as bare numbers, and an id with no
  picture as its name's first letter on a blank silver medal. So a new title shows before its art ships.
- **Medals use external images** in `src/app/titles/art/<title id>.svg`. A busy chat can show hundreds of medals,
  so the page keeps each one to an image instead of inserting all of its paths in the DOM.
- **Rank determines the metal.** Bronze, silver and gold have different silhouettes. Platinum has white wings and a
  glow. Only the last title in each progression track has a full-colour illustration. A lock marks an unearned medal
  without hiding its metal. The worn title also shows stars and a localized rank line.
- **At 24 px and below** use `art/small/<title id>.svg` when available, otherwise use the same picture as the card.
  Chat and the roster need the symbol to identify the worn title because several tracks share a rank and metal.
  The tooltip and accessible description give the rank and track.
- **A season's title is read from its id** (`season_<n>_<kind>`), and one picture serves every season: only the number on
  its banner is written by the page, so a season to come needs no build.
- **The Void track counts direct hits across invasions.** Its progress comes from the title dashboard.
  The [world event](../../backend/docs/void.md#binding-the-world-adapter) can show damage from other players
  and bonuses, so map changes cannot tell the page how many hits to credit.
- **The unlock comes live on progression's stream, opened only for a signed-in account, and only with a token the page
  holds, never a mint.** The server reads the token as the stream opens, so the page checks it every second and opens
  the stream again when it changes. `Unauthenticated` stops the stream until a new token comes.
- **Nothing closes the unlock before it landed, and a click beside it never does**: a player spamming the globe would
  dismiss it unseen. A title earned while no tab is open is never announced: it is simply there.
- **The worn title is a badge**, kept by account in the badges store, and updated at once for the player's own account
  (see [Badges](badges.md)).
- **The player card shows one title bubble at a time.** Tapping or hovering another medal replaces the explanation
  immediately, so quick taps cannot stack bubbles over the grid. Tapping the same medal again dismisses it.
- **"Fought for" and "Fought against" open closed**: open, a player of 30 countries had two lists longer than the
  screen.
- **A track shows three whole medals, a third of the card each, and scrolls by whole columns**: a title's name is
  the reward, so the card's edge never cuts one. A name wraps to two lines; when one still does not fit, every
  track's names step down one size, so the cards keep one size. The fit is measured once the fonts have loaded.
- **UI copy is not documentation**: the card and the tab say nothing of the rules ("one per track"). What is drawn is
  the rule.

## The moment's frame

**The unlock is a [moment](moments.md) on the shared frame.** "Wear it" is gold (wearing a title), and Close is the
navy second choice beside it, as wide and in the same size of type.

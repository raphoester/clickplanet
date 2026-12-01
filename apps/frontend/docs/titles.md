# Titles

A linked account earns titles; the server's progression module decides which and keeps them
(`progression.v1.ProgressionService`, see the backend's [Progression](../../backend/docs/progression.md#titles)). `app/titles/` draws them and `app/account/ProgressTab.tsx`
is the player's own view.

- **Most titles are ranks on a track** (`TitleRank`: the track, the rank's
  number, how many ranks). Conquest counts tiles taken, Devotion the streak,
  Chatter messages, Defense fortified tiles, Bombs bombs dropped, Loot boxes
  caught, Quiz right answers, Missions the missions done and Fish the fish the player's bombs fried at sea (Fisherman,
  Fish Killer, Fish Terminator and Sushi Boss: a fish, a dead fish with crosses for eyes, a fish's bones and a nigiri,
  in deep sea and salmon); OG stands alone, and so do each season's titles
  (Season N Gold, Silver and Bronze, a trophy with the place number in their metal, Gold crowned, Season N Top 1, 2
  and 3, a star and the place, Season N Battle Top 1, 2 and 3, "#1", "#2" and "#3", both in the same metals, and Season N Veteran, a star over crossed swords in
  platinum), and Halloween 2026, a lit jack-o'-lantern in a look of its own: the ribbed pumpkin metal, a
  night-green center and a green ribbon (`STANDALONE_LOOKS` in `titleArt.ts`). A track this build does
  not know is drawn in Conquest's colors, and its steps as bare numbers. **Only the highest rank of each track is ever shown or worn**, so
  the client never filters: it draws what the server sends, in its order.
- **Every title is a medal** (`TitleEmblem`): an SVG per id, drawn by the
  medal rules of [`DESIGN.md`](../DESIGN.md), in the metal `titleArt.ts` gives it
  (`TITLE_METALS`, bronze up to prism) and the colors of its track (`enamelOf`,
  `ribbonOf`). An id this build has no picture for gets the first letter of its
  name in silver, so a new title shows before its art ships. A season's title (`season_<n>_<kind>`, read by `SEASON_TITLE` in `titleArt.ts`: `seasonOf` is the season's
  number, `seasonKindOf` the kind, whose metal is `SEASON_METALS`'s and whose picture `seasonIcon`'s, for any season, so a
  season to come needs no build) has a frame of its own, so it stands out from every track: a smaller disc in a laurel wreath of
  its metal, a crimson center and ribbon (`--season`), and a scroll across the bottom that reads "S0", "S1" and so on. The zero is
  drawn narrower than the S, so Luckiest Guy's round 0 does not read as "SO". `locked` greys it
  with a padlock, for a rank not held. Each medal names its masks with `useId`:
  two on one page cannot share one. Its colors are tokens set through `style`,
  since an SVG presentation attribute does not resolve `var()`.
- **The public card** wears the worn title: a banner (`TitleBanner`, the rank line
  and the name), and a ring of its metal inside the card's ink border
  (`title-frame-<metal>` on the `Modal`). The worn title is the player's badge (see [Badges](badges.md)), read
  again as the card opens; the medals under it are `GetProgress`'s. Under it, one medal per title shown, with its name. A hover or a press on a
  medal says in a `Bubble` how it was earned (`feat`, the server's words: "Took 1,000 tiles"), as the streak flame
  does. A title the server sends no feat for is not a button.
  OG is also a stamp beside the name (`OgStamp`).
- **The Progress tab** (the phone's; the desktop's profile lays the same out wide, see [The screen](screen.md)) is the worn title (a compact banner) and the stats, then
  three folds (`components/Fold.tsx`, a bar that opens what is under it). Titles
  is open first and holds "Wear a title" (a
  `radiogroup` of the titles that can be worn; a press sends `WearTitle` and reads
  the titles again), and one `TrackPath` per track: every rank, its threshold
  (`stepLabel`), a bar filled up to the progress (`filledOf`), and in its header
  what is left to the next rank (`leftLabel`). Fish counts in billions, so its numbers are in words, Intl's compact form
  ("100 billion fish", "86 billion fish to Fish Killer", `inWords` in `TRACK_LINES`), as the chat's bomb line says
  them; the other tracks write the digits. The path scrolls sideways and opens
  centred on the next rank. `useTitles` reads `GetTitles` (`AccountStore.titles`, the click token, as
  `GetProfile`) each time the panel opens and after a run of clicks, at the pace
  of `useMySeason`; a failed read says so. Then **"Fought for" and "Fought
  against"** (`TakesByCountryFolds`), closed first: each bar shows its top 3 flags and how
  many countries, and opens on every one of them. Open, a player on 30 countries
  had two lists longer than the screen under the titles. `useTakesByCountry`
  reads `GetTakesByCountry` (`AccountStore.takesByCountry`) at the same moments, and a failed read
  shows nothing. What is open stays open through these reads, and closes when
  the tab is left. The stats are the player's own card, read by the
  `accountId` the `AccountStore` keeps (`OwnStats`), and shown once the account
  has a username. Tiles taken counts each take at once
  (`useOwnTakes`): `GetPlayer` and `GetProgress` are cached 10s (`public, max-age=10`), so the card is read only once.
- **The unlock moment is live.** Progression's stream (`ListenForEvents`,
  `ProgressionListener.listenForProgression`) carries `titleEarned` to the account of the token it was
  opened with, and the level reached on the same stream (see [The level](level.md)). `useProgressionEvents`, which
  `PlayScreen` calls, opens it only for a signed-in account,
  since a guest earns no title, and only while the page holds a token (`heldIdentity()`, never
  a mint). The server reads the token when the stream opens, so the hook checks it every
  second (`useHeldIdentity`, `TOKEN_CHECK_MS`, which the antibot's warning stream shares) and opens the stream again
  when it changes. A token refused
  (`Unauthenticated`) stops the stream for good (`stopsOn`): only a new token opens it
  again. The hook hands each title to `PlayScreen`, which announces it (the announcements queue, in [Battles](battle.md#the-announcements-queue)), and reads its own badge
  again, since the title worn may follow the one earned ([Badges](badges.md));
  `Moments` shows `TitleUnlocked` over the game, one full-screen moment at a time. It is not a
  `Modal` but the whole screen: it goes dark, "New title!" slams in, the medal
  spins in and lands with a flash, a shockwave and confetti, then the name and the
  rank line. The `title` sound is a drum roll that lands on the same beat; both
  read `TITLE_REVEAL` (`domain/titleReveal.ts`). **Nothing closes it before
  `TITLE_REVEAL.ready`**, and a click beside it never does: a player spamming the
  globe would otherwise dismiss it unseen. Then "Close" and "Wear it"
  (`AccountStore.wearTitle`) appear, and
  Escape works. The server sends only the highest
  rank per track of what one take earned, so a jump of two ranks is one overlay.
  A title earned while no tab is open is never announced; it is simply there next
  time. Closed in one tab, it closes in the others ([the announcements queue](battle.md#the-announcements-queue)).
- **The worn title follows the name** in the chat, the roster, the season
  board, a tile's holder, the Hall of Fame's and the debrief's players, as a small medal, and on the player card's
  banner: it is a badge, kept by account in the badges store, which `WearTitle`, `GetTitles` and a title earned
  update at once for the player's own account (see [Badges](badges.md)).
- **UI copy is not documentation.** The card and the tab say nothing about the
  rules ("one per track", "others see the title you wear"): what is drawn is the rule.

# The flag played for

**The server holds each account to one flag for an hour after a change** (the
backend's [Allegiance](../../backend/docs/allegiance.md)). **Only `PledgeAllegiance` sets or changes it.** **Every play
is for the flag held, whatever flag the page sends** (since 2026-12-08): the `country_id` of a click, a shield, a bomb,
a virus, a mine, a trap or a rally counts only for an account that pledged none, which is refused.

- `AllegianceSource` (`backends/backend.ts`) is the flag held, `Allegiance` in
  `domain/allegiance.ts`: the country, `changeableAt`, undefined for a flag
  never changed, and `locked`, set while the rules in force lock the flags (a battle's set does).
  `lockOf` is what holds it now: `rules`, with no time, or the `wait` until `changeableAt`.
- **The lock is planet's, not the battle's**: the client reads it from `GetAllegiance`
  and never guesses it from the turn. `PlanetBackend` reads the flag again on
  `rules_changed`, so a lock comes and goes with no reload.
- **`pledgeAllegiance(country)` changes it** when the player picks a country:
  `PledgeAllegiance` with the identity token, then `GetAllegiance`, since the pledge
  answers nothing. A refusal is `AllegianceLockedError`. A visitor with no account
  pledges nothing: its first click will.
- **The client pledges before the first click of an account with no flag**
  (`ensureFlag` in `PlanetBackend`): once per click token, it reads the flag held
  for that token, and pledges the flag clicked for when there is none. A new guest
  gets its account from the mint of its first click, so it has none at load; a
  sign-in or a sign-out changes the account the same way. Clicks sent at once share
  one read. A pledge that failed sends no click, and the next click tries again. A
  token whose flag was read at load needs no read.
- **The client pledges before a Discord trip too** (`PlanetBackend.claimFlag`, called by `AccountStore.leaveFor`
  for Discord alone): the flag the clicks are priced for (`priceFor`), when the account holds none. Discord's sign-in
  joins the server with the role of the flag pledged, and a guest that has not clicked yet holds none. A first flag
  starts no wait, so this costs the player nothing. A pledge that failed still leaves for Discord: the first click
  pledges, and the role follows.
- **`PlanetBackend` reads `GetAllegiance`** at load with the identity token, and
  again when a click goes out under a new token (`followSession`). A refusal carries
  the flag held in its detail, which `PlanetBackend` keeps (`allegianceDetailOf`).
  `refreshAllegiance()` reads it again on demand: the chat asks when the flag's room
  refuses the player (see [Rooms](chat.md#rooms)), and the stream's `allegianceChanged` asks too, so a tab left on the
  flag before a change follows the one pledged on another page, or moved to, with no reload.
- **The picked flag is always the held one**, locked or not: `PlayScreen` sets the
  country back to it (local storage, a share link, another device). `PlayScreen`'s
  `pickCountry` pledges first and sets the country only once the server took it.
- **The picker says the rule over the list** (`CHANGE_RULE`, "You can change
  country once an hour."), and while the flag is held, when the next change is,
  with no list. Under the rules' lock it says `LOCKED_LINE` ("You can't change country right now.") alone, with no
  list. **There is no confirm step**: a tap on a country switches, since
  the rule is right above it. The knock-out's out window has one, since it opens under a player still clicking
  (see [The capitals](capitals.md)). A pick that failed for another reason says so, and
  the picker stays open.
- **The picker lists the flags a player may play for** (`playableCodes`, see [The list of flags](flag-catalog.md)): no
  closed flag, and an opened one by its English name. **The held flag the server tells is set as it is**, even one the
  page does not know yet.
- **A held flag that closes holds the account to nothing**: `GetAllegiance` answers `closed`, no lock holds it, and a
  window asks for another flag at once (see [The list of flags](flag-catalog.md#a-held-flag-closed)).
- **The picker's search ignores case and accents** (`foldForSearch`, `@clickplanet/ui/visibleOptions.ts`): "nep" finds
  "Népal", "cote d'iv" finds "Côte d’Ivoire", and the letters NFD leaves whole fold too (ł, ø, ı, æ, œ, ß…). It
  matches a part of the name in the page's language, and keeps the selected flag in the list.
- **While the knock-out plays the picker lists only the flags still in** (`useStanding`, see [The capitals](capitals.md)),
  with no flag selected when the one played is out, and `lockOf(allegiance, now, standing)` locks nothing for a flag held that
  does not stand: the server lets it change at once. The same goes for the Change button and the out window. That
  change starts no wait, so once the battle ends the Change button is open and the player changes back once.
- **The Change button shows the lock**: a padlock and the minutes left
  (`minutesLeftOf`), named with the time of the next change; under the rules' lock, a padlock and "Locked".
- **A click from a tab that did not know the flag changed elsewhere is the held flag's**: the tab paints it for the
  flag it holds, and the stream puts the tile right. A refused click is rolled back, plays the refusal, and says why
  in a bubble over the clicks meter (`heldLine`, `app/heldLine.ts`).
- `FakeBackend` holds the flag the same way: every play is for the flag held, and it takes a first flag on the first
  click or a Discord trip (`claimFlag`), as the client's pledge would. `lockFlags()` and `openFlags()` on the console lock and open the flags, as a
  battle's set does (see [Commands](commands.md)).

# The flag played for

The server holds each account to one flag, changed once an hour at most (the backend's
[Allegiance](../../backend/docs/allegiance.md)).

- **A country pledge and a successful territory move set the flag.** Ordinary clicks use the flag held.
  An account that pledged none is refused.
- A live invasion may offer [temporary support](../../backend/docs/void.md#supporting-the-void).
  The leaderboard and picker share a confirmation. While supporting, the locator replaces the
  normal flag row on the board. Leave opens a compact confirmation directly from that row,
  the folded flag or another tab. The country picker returns with the permanent flag.
  The active flag appears in the HUD, chat and
  online list. Supporters see the Void room, a budget in placements and a shortcut to the front.
  Their country stays private for the return. The temporary flag never replaces the saved country.
  The [flag policy](../../backend/docs/allegiance.md#rules-per-flag) controls availability of
  bonuses, missions and stakes. Changing flags closes the previous room and clears stale controls.
  When support ends the client reads the active country, budget, missions and defences again.
  Shared pictures use the event emblem and occupied area. A referral credits the recruiter
  without pledging a temporary flag for the recipient.
- **The lock is planet's, not the battle's.** The page reads it from `GetAllegiance` and never guesses it from the
  turn. It reads the flag again on `rules_changed`, so a lock comes and goes with no reload.
- **The page pledges before the first click of an account with no flag**, once per click token. A new guest gets its
  account from the mint of its first click, so it holds no flag at load. A pledge that failed sends no click.
- **The page pledges before a Discord sign-in too.** Discord's sign-in gives the role of the flag pledged, and a guest
  that has not clicked holds none. A first flag starts no wait, so this costs the player nothing.
- **The picked flag is always the held one.** The page sets the country back to it (local storage, a share link,
  another device), and changes it only once the server took the pledge.
- **Normal picks take one tap.** The [seasonal move](move-offer.md) is opt-in and asks for confirmation before
  switching. The knock-out window also confirms since it opens under a player still clicking.
- **A held flag that closes holds the account to nothing**: a window asks for another flag at once (see
  [The list of flags](flag-catalog.md#a-held-flag-closed)).
- **While the knock-out plays, a flag that is out locks nothing.** That change starts no wait, so after the battle the
  player changes back once.
- **A click from a tab that missed a change elsewhere is the held flag's.** The stream puts the tile right.

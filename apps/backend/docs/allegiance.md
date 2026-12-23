# Allegiance: one change of flag an hour

- **An account plays for one flag, and may change it once an hour** (`allegiances.Allegiance`). Before this, a player
  could paint for one country and defend another, click to click. The first flag and the next change are free; the
  change starts the wait.
- **A country pledge and a successful territory move set the flag.** The server uses the held flag for a
  click, a shield, a bomb, a virus, a mine, a trap and a rally. The server reads the play's `country_id` only for an
  account that holds no flag yet. A tab left open on the old flag plays for the new one, and its stream tells it to
  follow (`allegiance_changed`). Before, such a tab was refused at every click, and a bomb, which checked nothing, was
  announced under the page's stale flag.
- An active world occupation can offer [temporary support](#temporary-support-for-an-occupation).
- **A rule set may lock the flags** (`allegianceLocked`): a battle's set does, so no player switches sides in the middle
  of a fight. Planet never hears of a battle: the lock is a rule of the set in force, like a freeze. A first flag and the
  same flag still go, so a newcomer joins mid-battle. The hour's wait is not touched by the lock. A play is never
  refused for the lock.
- **While the knock-out plays, only a flag that still stands may be picked**, a newcomer's too. **An account whose flag
  does not stand changes at once, past the lock and the hour, and the change starts no wait.** Once the knock-out ends,
  it changes back once, at once, and that change starts the hour. Before, the forced change started the hour, and after
  a Capital Siege the operator released each player by hand.
- **A closed flag does not stand either**, so its accounts change at once. Under a battle's lock, a closed flag stays
  playable until the lock lifts.
- **A [seasonal move](move-offer.md) requires the full wait to have elapsed and starts a fresh hour.** Dismissing an
  acquisition prompt leaves the wait unchanged.
- **A move cannot split a play from its flag read.** After session verification, Planet counts active plays by
  account through the last ledger write, including a spread or enclosure. A move's repaint waits for the plays of its
  account begun before the runner first read the move, checked under the map lock: a play that read the old flag lands
  first, and its tile moves too. Holding the stage read lock across a play would deadlock when recording takes it again
  behind a waiting map swap.
- **A pledge is one transaction under an advisory lock on the account**, so two tabs pledging two flags at once cannot
  both change it.
- **A flag that cannot be read refuses nothing.** Postgres down lets an account play the flag its page names, rather
  than stop every click. A shield still needs postgres to be spent.
- **The click reads the flag after the refusal and before the throttle**, so a refused caller is told its refusal
  first, and a click of an account with no flag spends no token. Each charge's gate reads it before anything is spent.
- **The web client pledges before the first click of an account that holds no flag**: a new guest gets its account from
  the mint of that click, so it has none at load.
- **The operator may lift the wait** (`ReleaseAllegiance`): the next change is free, as a first one. A lock still holds.
- **No memory copy: every play reads postgres** (`planet.allegiances`).
- **A row is never deleted, not even with its account.** Without the row the next flag is a first flag again, which
  would hand out a free change.
- **Guests are held per account**, like the bank: a private tab is a new guest and a new first flag.

## Temporary support for an occupation

`PledgeAllegiance.occupation` names the opening version and the desired side. A player with an
existing flag can join once the flag wait has elapsed. The flag lock and a frozen world prevent
a switch. The server serializes the choice with country changes and refuses it while the same
account has a play in progress. Repeating the same request leaves the deadline unchanged.

Joining starts a one-hour wait. Returning to the original flag starts the same wait before rejoining.
An operator pause permits an early return. The end of the occupation clears both the choice and
its deadline. The world saves them with its surface. Each tab reads its own choice and deadline
from `GetAllegiance` after the existing private allegiance notification.

The permanent country row stays unchanged. Both `GetAllegiance` and `GetAllegianceOf` return
the **active flag**. Chat uses it for the player's room and new messages. The roster reflects
the change without another announcement. A switch revokes access to the previous room, including
on other tabs. Expiry revokes the temporary room too. Temporary changes leave Discord roles alone.

## Rules per flag

The [flag registry](../internal/shared/cpflags/play.go) lists exceptions. An unlisted flag has
the usual refill, bonuses, missions and stakes. The server applies the rules of the flag the
account plays for and sends its policy with the allegiance. A client cannot set these rules.

- A flag can disable bonuses, including spread, enclosures, rally discounts and private defences.
- A flag can disable missions. Existing assignments stay in storage and resume on return if still current.
- A flag can prohibit staking territory. This disables [clashes](clashes.md) for its players.
- A [refill multiplier](rate-limiting.md#supporting-an-occupation) changes the account's own pace.

A temporary flag can have a room and an emblem without owning territory. Its players cannot
switch countries, move territory, strike the occupation or send a normal country click.
The [occupation rules](void.md#supporting-the-void) determine the price and available land.

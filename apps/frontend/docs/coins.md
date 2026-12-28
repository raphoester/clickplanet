# Coins

The page's side of the coins (`coins.v1.CoinService`): the balance chip, each mission's coins, and the shop paid in
coins. The rules are the backend's [Coins](../../backend/docs/coins.md).

- **The page computes no balance**: it draws what `GetBalance` answers, and adds a mission's coins or takes a price off
  only until the server's number comes.
- **Coins are never bought with money**: no "get more coins" door, and no line says what a coin is worth, how a price
  is set, or anything of euros or days of play.
- **"Coins" is a name the owner may change**: the word is one line, `coin.count`, and the picture one component,
  `CoinIcon`.
- **A guest can browse offers** without a balance. The server keeps their coins. The page reads no balance or rates
  and disables spending until a signed-in account has a balance.
- **The chip is a sibling of `LevelLine`, not inside it**: `XpHelp`'s button covers the whole level line.
- **No stream of its own**: a page holds many, and HTTP/1.1 allows six. The feed adds a mission's coins when the
  missions store hears it paid, and reads `GetBalance` 3 s later for the server's number.
- **A balance read sent before coins were earned or spent on the page keeps its rates but not its balance**: it would
  undo them.

## The shop page

The [storefront](storefront.md) keeps the coin chip as the entrance to Bonuses. Your flag shows earned
credits alongside the current purchase method. Shekels buy flag time, cosmetics or a streak
freeze. Players cannot buy Coins or turn a paid purchase into bonus charges.

- Coin availability and the days-played requirement do not determine the wallet price.
- **A kind shows locked by the ladder alone, not by the bonus gates**: the server's shop refuses what the account has
  not unlocked, gates on or off.
- **The shelf hides disabled kinds** as soon as the current charge rules change, even while the shop is open.
- **Permanent storage folds above the consumable packs.** It starts collapsed when more than two kinds
  have upgrades alongside packs, unless a purchase is pending. All bonuses except Rally support upgrades.
  Each row compares the current level and limit to the next available upgrade. The shop uses the totals from planet's
  [active rules](charges.md), including in battles. A full inventory can still gain space. Each level starts empty.
  The regular player level requirement applies. An upgrade is unavailable if the kind is disabled or unlimited,
  or if the next level gives no extra room. When a battle suspends the extra slots for a playable bonus, the
  row shows the purchased level, the shared limit and a paused status. The last active level displays as owned.
- **Only the account's inventory confirms ownership.** After a debit the level stays pending through tab changes
  until the grant arrives. If the inventory still lacks it when the balance refreshes, the page reads the
  inventory again to recover a missed grant or allow another try after a refund. The server prevents a second
  debit even if the player opened another tab.
- **The server decides freeze capacity.** Progression returns the current limit with the number held.
  The page can use this to avoid an unnecessary purchase. A concurrent grant can still fill the last
  place, so a refused purchase returns the same currency the player spent.
- **One purchase at a time, a new request id per press of Buy**; the adapter's retries send the same id, so the server
  spends the coins once.
- **A refusal uses one code for several causes.** The page puts the price back and reads the offers and balance
  to check for a price change or a shortfall. For an upgrade it also checks ownership before showing a lock.

## The fake

`signIn()`, take a tile, `finishMissions()`, then a take pays them: the coins show on the card and the chip.
`giveCoins(200)` adds coins, read when the page comes back in view. The fake holds 1 freeze, so a second bought is kept
and a third paid back; it has played 10 days (`playDays(n)` changes it).

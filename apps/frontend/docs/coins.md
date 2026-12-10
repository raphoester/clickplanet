# Coins

The page's side of the coins (`coins.v1.CoinService`): the balance chip, each mission's coins, and the shop paid in
coins. The rules are the backend's [Coins](../../backend/docs/coins.md).

- **The page computes no balance**: it draws what `GetBalance` answers, and adds a mission's coins or takes a price off
  only until the server's number comes.
- **Coins are never bought with money**: no "get more coins" door, and no line says what a coin is worth, how a price
  is set, or anything of euros or days of play.
- **"Coins" is a name the owner may change**: the word is one line, `coin.count`, and the picture one component,
  `CoinIcon`.
- **Nothing for a guest**: the server keeps a guest's coins, but the page reads no balance and no rates for it, as it
  shows no XP.
- **The chip is a sibling of `LevelLine`, not inside it**: `XpHelp`'s button covers the whole level line.
- **No stream of its own**: a page holds many, and HTTP/1.1 allows six. The feed adds a mission's coins when the
  missions store hears it paid, and reads `GetBalance` 3 s later for the server's number.
- **A balance read sent before coins were earned or spent on the page keeps its rates but not its balance**: it would
  undo them.

## The shop page

**One shop, a tab for each kind of thing it sells: Bonuses and Flag time.** The owner wants one shop, where the money
will come from, so this panel and the euro shop are to merge: an offer is an item and a price, and a price names its
currency.

- **A red button always means coins, and a blue one euros.** A length that only euros sell shows only its blue button.
  The euro button needs no days played and no coins.
- **The window keeps one size on every tab**: a window that followed its tab jumped at each switch.
- **A kind shows locked by the ladder alone, not by the bonus gates**: the server's shop refuses what the account has
  not unlocked, gates on or off.
- **A streak freeze at the cap is not turned off**: the page does not know the cap (`streak.freezesHeld` is in
  progression's admin rules alone). A freeze bought past it is paid back a moment later.
- **One purchase at a time, a new request id per press of Buy**; the adapter's retries send the same id, so the server
  spends the coins once.
- **A refusal is one code for three causes.** The page puts the price back and reads the offers and the balance again to
  say which: the price changed, too few coins, else not unlocked.

## The fake

`signIn()`, take a tile, `finishMissions()`, then a take pays them: the coins show on the card and the chip.
`giveCoins(200)` adds coins, read when the page comes back in view. The fake holds 1 freeze, so a second bought is kept
and a third paid back; it has played 10 days (`playDays(n)` changes it).

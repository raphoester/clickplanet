# Coins

The game's money, from the backend's `coins` module (`coins.v1.CoinService`). V1 only earns them: each mission paid
pays its coins beside its XP, and nothing spends them yet. **The page computes no balance**: it draws what `GetBalance`
answers, and adds a mission's coins for the moment the server takes to credit them.

"Coins" is a name the owner may change. The word is in one line, `coin.count` ("12 coins"), and the picture is one
component, `CoinIcon` (`app/coins/Coins.tsx`), a flat gold disc on the ink outline: a rename changes one line in each
language.

## Where it shows

- **The dock**: `CoinBalance`, a chip with the balance and the coin, at the end of the level's line (the dock's
  `footer`, after `LevelLine`, see [The level](level.md)), on the phone and the desktop alike. The player's own
  status lives there, so it is seen at each take, and the line still holds two things: the level and the coins. It is
  a sibling of `LevelLine`, not inside it: `XpHelp`'s button covers the whole level line.
- **Each mission's row** in the Missions place, and **the "Mission done" card**: `MissionCoins`, "+16" and the coin
  in the mission's gold, after its "+80 XP" (one `mission-rewards` span: the reward is one thing on the line).
- **Nothing for a guest**, as it sees no XP: the server keeps a guest's coins and carries them at the sign-in, but the
  page reads no balance and no rates for it. Nothing either for a kind whose rate pays 0 coins (it pays XP alone), a
  goal too small to pay one, or rates not read yet.
- The screen reader hears the amount in words, "16 coins" (`CoinAmount`'s `aria-label`); the number is Intl's, signed
  for a reward (`signDisplay: "always"`).

## The numbers

- **`coinsOf(goal, rate)`** (`domain/coins.ts`): the goal times the kind's rate, `coins` for every `per`, floored, the
  server's integer math. Undefined with no rate and when it pays 0. `coinsPaid` sums it over the missions paid.
- **`useCoins`** (`app/coins/coinsStore.ts`) holds the balance and the rates by kind (`rates`). **`useCoinsFeed`**, which
  `PlayScreen` calls, reads `GetBalance` while signed in: at load, on a change of account, and when the page comes back
  in view (`usePageVisible`). It forgets both when the player signs out or the account changes.
- **No stream of its own**: a page already holds many and HTTP/1.1 six. The feed follows the missions store instead:
  when a day it hears pays missions it read unpaid (`newlyPaid`, the signal of the "Mission done" card), their coins
  are added to the balance at once (`earn`), and `GetBalance` is read again `COINS_READ_AGAIN_MS` (3 s) after the last
  for the server's number: missions tell coins a mission is done over Redis, about a second later.
- **A read sent before coins were earned on the page keeps its rates but not its balance**: it would take them back
  off. The count of earnings is bookkeeping in the store's module, not state.

## The backend

`backends/coins.ts` is the contract, `CoinsReader.readBalance` (`CoinsRead`: the balance and `missionRates`).
`ConnectCoinsBackend` (`coinsBackend.ts`) reads it with the token held, as `readLevel` does, and nothing with none, so it
never makes a session; a kind it does not know, or a rate with no `per`, is left out. The mission kinds are read by
`orderKindOf` (`missionKind.ts`), shared with progression's rates. `Backends.coins` is the one reader the page gets.

## The fake

`FakeCoinsBackend` follows the fake missions and credits each mission paid once, at the default rule set's rates
(`FAKE_COIN_RATES`: a take for the flag 1 per 10, from a rival 1 per 5, in a country 0, a rival in a country 3 per 5,
a box 10, a quiz 15, a shield 20, a fortify 1, a bomb 25). `signIn()`, take a tile, then `finishMissions()` and a take
pays them: the coins show on the card and the chip.

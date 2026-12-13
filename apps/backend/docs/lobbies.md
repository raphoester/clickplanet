# Lobbies (`internal/lobbies/`)

**A lobby is a battle players organise over a region, each betting its own tiles; a [minigame](minigames.md) plays it
and the first country takes every bet.** The lobbies module holds the whole feature: who may organise, the seats, the
bets, the locks, the split and the switch. Planet only freezes and moves tiles ([Tile locks](tile-locks.md)); the
minigame only plays a match. The page's side: the frontend's [Lobbies](../../frontend/docs/lobbies.md).

## The owner's rules

- **The organiser is a player of level 12 or more** (from progression's internal `GetLevel`), over an admin-1 province
  of the board with at least 200 tiles, of which it holds more than half. Its bet's epicentre is the region's centre.
- **Each country seats the same number of players**, set by the organiser; at least two countries. A player plays for
  its own allegiance.
- **A bet is an epicentre and 0 to 1,000 tiles**: the player's tiles nearest the epicentre. A bet of 0 needs none.
- **Any join or bet change clears every ready mark**, and the stream says which bet changed. A kicked player never
  comes back into that lobby. A player waits in one open lobby at a time.
- **The organiser locks once all are ready**; then no one joins or leaves. The battle starts 5 s after the lock.
- **The ranking is strict; the first country takes all.** Winners keep their own bets. The losers' tiles go to the
  winners by bet size with largest remainders, or equally when the winners bet 0 in all, each winner taking the tiles
  nearest its own epicentre. The split is copied from the stakes settlement of commit `60a2446b1`.
- **A dropped player may come back; there is no forfeit in the lobby.** The plane battle still forfeits a country
  silent for 10 s: that rule is the minigame's.
- **A cancel gives everything back**: every lock freed, no tile moved, and the battle not counted in the day.
- **Each game day (to 21:00 UTC), 3 organised and 10 joined battles are free**; past that the call is refused. A
  battle counts once locked, unless cancelled.
- **The knobs are one rules document** (`lobbies.v1.AdminService/SaveRules`), as the flag missions'. The switch is
  `lobbies.enabled`, off on the droplet.

## State in postgres, one reconciler

- **No lobby state lives in memory.** A lobby is a row and its players, kicks, bet locks, awards and gifts
  (`postgres_lobby_store`), read `FOR UPDATE` and written whole in one transaction. A restart loses nothing.
- **A player is in one waiting lobby by a unique index** (`players_one_lobby`, on the account while the lobby is not
  over), and a seat change serializes the account with an advisory lock, as Country Clicker's rooms move a player.
- **Every call to planet or the minigame is made by one goroutine, the reconciler** (`advance_lobbies_usecase`, a
  copy of the gamemaster's runner, every second). The player's calls only change rows. So an unlock never races ahead
  of its lock, and a step cut by a crash is taken again from the rows.
- **Each step is idempotent on the other side**: a lock's id is kept before planet is asked, a transfer's id is the
  lobby's, a match's id is the lobby's. Asked again after a crash, each answers as the first time.
- **The phases**: open → locking → locked → playing → settling → finished; a short bet goes locking → reopening →
  open; a cancel goes through cancelling while locks are freed, then cancelled.

## What cancels a battle

- **The minigame lost the match** (`GetMatch` answers `NotFound`): a restart ends every running match, so a restart
  during play cancels. A match refused at start, or a ranking that is not a permutation of the countries, too.
- **Planet refused a lock or the transfer for good** (`FailedPrecondition`, `InvalidArgument`), or answers another
  board: a season reset freed the locks, or the world switched board.
- **The organiser left** an open lobby, or **the operator** called `CancelLobby`.

A short bet does not cancel: the module unlocks what it locked, marks the bet short, clears every ready mark and opens
the lobby again.

## Talking to the others

- **Planet**: `GetProvinceHolders` and `GetProvinceGround` for the region, `GetAllegianceOf` for the country,
  `GetHeldTilesOf` (internal, added for this module) for a bet's tiles, `LockTiles`, `UnlockTiles`, `TransferTiles`,
  and `GetTiles` for the points the split reads. `GetHeldTilesOf` is the public `GetHeldTiles` for a named holder:
  the reconciler acts for every player, not as the caller.
- **The minigame**: `PlayMatch` books a match with its teams; `GetMatch` reads whether it ended and its ranking
  (`minigames.v1.InternalService`). The booked matches run as the practice's do, in memory.
- **The chat**: `LobbyCreated` and `BattleEnded` go out through the module's outbox; the
  [announcements](announcements.md) turn them into a `lobby` and a `lobby_battle` line.

## The wire

- **One stream (`ListenForEvents`) of the lobbies' facts**, each with the lobby's version, plus heartbeats. It is
  told after the commit, from the process's own feed (a copy of the minigames' live hub), so a fact never precedes its
  row.
- **`GetLobbyRules` is public**, as the list and the stream are: the page reads who may organise and the most bet
  before it shows a door, and a refusal (the switch off) shows none.
- **Every change needs a signed-in player** and passes a rate limit per account and per address (copied from the
  flags' upload limit; `lobbies.calls`, cpratelimit's defaults when empty).
- **Admin**: `ListBattles` (by ended time, a window of 7 days at most), `CancelLobby`, `GetRules`, `SaveRules`.

## Known gaps

- **An open lobby is not cancelled at a season reset**; its region and bets are read again at lock.
- **The region is checked at create only.** An organiser who loses the region after it still plays.

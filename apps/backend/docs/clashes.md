# Clashes (`internal/clashes/`)

**A clash is a fight players organise over a region, each betting its own tiles; a [minigame](minigames.md) plays it
and the first country takes every bet.** The clashes module holds the whole feature: who may organise, the seats, the
bets, the locks, the split and the switch. Planet only freezes and moves tiles ([Tile locks](tile-locks.md)); the
minigame only plays a match. The [frontend](../../frontend/docs/clashes.md) shows the offer and the stakes.

A [flag without stake rights](allegiance.md#rules-per-flag) cannot play a clash. The server
checks the flag on entry, lobby actions and locking. Leaving a lobby and reading results stay
available. Planet serializes a temporary pledge with tile locks. If a stake is already locked,
the player must wait for its release. If the pledge wins, the player's tiles cannot be locked.

## The owner's rules

- **The organiser is a player of level 12 or more** (from progression's internal `GetLevel`), over an admin-1 province
  of the board with at least 200 tiles, of which it holds more than half (exactly half is refused). Its bet's
  epicentre is the region's centre. These numbers are the rules document's: the migration seeds it, and
  `GetClashRules` answers it.
- **The organiser picks the game, team size and betting mode when opening a clash.** In Custom the organiser
  can change the game and team size while the clash is open (`ChangeClash`). Players
  ask for a change in the clash's chat, and the organiser decides. The checks are the open's: the rules' `games`
  lists what an organiser may pick, and a pick outside it is refused (`GAME_NOT_OFFERED`), so the owner can take a
  game out of new clashes and changes without touching the clashes already open; the team size is 1 to the rules'
  most. A team size smaller than the seats a country already holds is refused (`SEATS_TAKEN`): the organiser kicks
  first, since the module never picks who leaves. The game is a `clash_game` enum column.
- **The seed offers Dogfight, Loop battle and Flag Chase, in that order.** The migration adds Flag Chase only to the
  original two-game list, so it keeps any game the owner took out or any order the owner changed. Clashes opened
  before the pick play Dogfight.
- **The region never changes**: the organiser's bet epicentre is the region's centre, and every joiner's bet was
  placed against that region. To move, the organiser cancels (which gives everything back) and opens again.
- **Each country seats the same number of players**, set by the organiser; two to four countries, since the page
  draws four at most (`SaveRules` refuses more). A player plays for its own allegiance.
- **Simple fixes the buy-in, game and team size at opening.** Joining accepts these terms, so the organiser and
  each new player are ready immediately. Everyone stakes exactly the opening count of their own free tiles
  nearest the region centre. The server refuses to open or join if there are too few (`SHORT_BET`). If the rules
  lower the maximum below the buy-in, new players cannot join at a discount. A join, leave or kick preserves
  everyone else's readiness. Only the organiser starts the clash, once at least two countries have full teams.
- **Custom starts new players with the organiser’s opening bet.** The server picks their own free tiles nearest the region’s
  centre, up to the opening count and the current bet limit. Players can change the amount or epicentre. Changing
  the organiser’s bet later leaves the default unchanged, and retrying a join preserves the player’s choice.
- **A bet is an epicentre and 0 to 1,000 tiles.** Only tiles held by the player under the seat's flag count, anywhere on the board.
  The organiser's region share uses the same flag. Planet filters before sorting by proximity and checks the flag again
  under the write lock so a change between selection and locking cannot slip through. A bet of 0 needs none. The
  epicentre must be a tile of the clash's board (read from planet's `GetTiles` at each bet change), or the call is
  `InvalidArgument`: a tile planet does not know would void the clash at the end. The organiser's is the region's
  centre, from planet.
- **In Custom, any join, leave, kick, bet change or change of the game or team size clears every ready mark**, and the stream
  says what changed (`ClashChanged` carries the old and the new game and team size): a yes is for the clash as it
  was, so nobody plays a fight it did not accept, and a clash of three that becomes a duel needs a new one. A change to
  the same game and size changes nothing and tells nothing. A kicked player never comes back
  into that clash. A player waits in one open clash at a time.
- **One seat per network in a clash.** A join is refused when a seated player of the clash, the organiser included, has the caller's scope (the rate limits' `cpipscope`), so an alt cannot lose on purpose to its main. The seat keeps a SHA-256 of the scope, cleared once the clash is over.
- **A player short of its bet cannot be ready.** `MarkReady` checks the player's free tiles again and saves the
  new stake and readiness together. Even a failed check (`SHORT_BET`) saves the reduced stake for the room.
  Checking a stake leaves the other players' ready marks alone.
- **The organiser locks once all are ready**; then no one joins or leaves. The clash starts 5 s after the lock.
- **Each allegiance is read again while the bets lock.** A player who pledged another flag since it sat leaves, with a
  `left` event that gives the reason. The clash reopens and only Custom clears everyone's ready marks. The organiser
  leaving cancels it. Once every bet is locked, a seat's country is fixed for the clash and the award.
- **The ranking is strict; the first country takes all.** Winners keep their own bets. The losers' tiles go to the
  winners by bet size with largest remainders, or equally when the winners bet 0 in all, each winner taking the tiles
  nearest its own epicentre. The split is copied from the stakes settlement of commit `60a2446b1`.
- **A dropped player may come back; there is no forfeit.** The clash plays its whole round.
- **A cancel gives everything back**: its match stopped, every lock freed, no tile moved, and the clash not counted in
  the day.
- **Each game day (to 21:00 UTC), 3 organised and 10 joined clashes are free**; past that the call is refused. A
  clash counts once locked, unless cancelled.
- **The knobs are one rules document** (`clashes.v1.AdminService/SaveRules`), as the flag missions'.
  Production serves clashes to every player with `clashes.enabled: true`.

## State in postgres, one reconciler

- **No clash state lives in memory.** A clash is a row and its players, kicks, bet locks, awards and gifts
  (`postgres_clash_store`), read `FOR UPDATE` and written whole in one transaction. A restart loses nothing.
- **A player is in one waiting clash by a unique index** (`players_one_clash`, on the account while the clash is not
  over), and a seat change serializes the account with an advisory lock, as Country Clicker's rooms move a player.
- **Every call to planet or the minigame is made by the reconciler** (`advance_clashes_usecase`, a copy of the
  gamemaster's runner, every second), **one step at a time per clash**. The player's calls only change rows. So an
  unlock never races ahead of its lock, and a step cut by a crash is taken again from the rows.
- **Each step is idempotent on the other side**: a lock's id is kept before planet is asked, a transfer's id is the
  clash's, a match's id is the clash's. Asked again after a crash or a cut, each answers as the first time.
- **Each clash's step has 30 s** (`stepTimeout`), and so has each call of the drain. The loopback client has no
  timeout: a call that hangs on a stalled postgres or Redis would wait forever, in silence. Cut, the step fails, and
  the next try asks again with the same ids.
- **Each clash steps in its own goroutine**, and a tick waits for them at most 1 s (`patience`). A clash whose step
  hangs goes on alone, is not started again while it runs, and holds no other clash back. We chose this over a
  shorter deadline per call: planet's transfer may take 4 s on a loaded machine, and a step makes several calls.
  Steps of two clashes may now run at once; each touches only its own clash's row and its own ids. The runner's
  last call, once the process stops, waits for the steps still running.
- **A step that keeps failing is tried less often.** Three failures in a row are tried again at once; then the clash
  waits 2 s, 4 s, 8 s and up to 15 s, counted from the end of the failed step. A success or a new phase (a cancel, a
  start) clears the count. The count lives in memory: a restart tries every clash at once.
- **An operator sees a stuck clash in the logs**: each failure is an error line "a clash's step failed; it is tried
  again later", with the clash, its phase, its failures in a row, the next try and the reason. Planet logs its side
  ("failed to transfer tiles"). `ListCurrentClashes` still lists the clash in its phase.
- **The phases**: open → locking → locked → playing → settling → finished; a stopped locking goes locking →
  reopening → open; a cancel goes through cancelling while its match is stopped and its locks are freed, then
  cancelled.
- **A cancel while locked or playing stops the match before any bet unlocks** (`stop_match`, kept with the clash, so a
  restart still asks): the reconciler calls the minigame's `StopMatch` first, then frees the locks. A clash locked but
  not started may have a match booked whose answer was lost; a stop of a match not running changes nothing.
- **Seat locks the clash left and the clash joined in one statement, in the order of their ids**, so two players
  crossing between two clashes never wait on each other.

## What cancels a clash

- **The minigame lost the match** (`GetMatch` answers `NotFound`): a restart ends every running match, so a restart
  during play cancels. A match refused at start, or a ranking that is not a permutation of the countries, too.
- **Planet refused a lock or the transfer for good** (`FailedPrecondition`, `InvalidArgument`), or answers another
  board: a season reset freed the locks, or the world switched board.
- **The winner's flag closed during the match** (rare): planet moves no tile to a flag no one may play, so it refuses
  the transfer and the clash is cancelled. The page heard the match's Victory, then hears `ClashCancelling` and
  `ClashCancelled` with `CANCEL_REASON_PLANET_REFUSED`, and says why nothing moved. A transfer asked again after its
  tiles moved answers what it moved, even if the flag closed since: planet reads the kept transfer before the flag.
- **The organiser left** an open clash, or **the operator** called `CancelClash`.
- **An open clash has had no recorded organiser presence for five minutes.** The reconciler asks Player over
  loopback for the organiser's current visit or persisted last-seen time. Every lobby gets five minutes from opening.
  If Player cannot answer, the check is retried.
  The reconciler rechecks the clash under its row lock before applying the organiser-left cancellation.

## When planet refuses a lock

The module reads the player's tiles again and decides:

- **It holds fewer tiles than its bet.** The clash releases the locks and reopens. Custom clears every ready mark.
  Simple clears only the short player's mark. After gaining enough tiles, that player can retry with `MarkReady`.
- **A picked tile changed hands since the pick**: the refused lock is dropped and the tiles held now are picked, in the
  same round, at the next tick.
- **The same tiles are refused again**: the map takes no lock for now (an arena plays, or a reset runs). The clash
  opens again with that reason (`STOP_REASON_MAP_BUSY`), and no bet is marked short. A reset that took the tiles
  leaves the player holding fewer, which is short.

## Disabling clashes

**With the switch off and a database set, the module still runs its reconciler, and serves no call.** Each
tick it cancels every clash not over (`CANCEL_REASON_SWITCHED_OFF`), then steps them as usual, so every lock is given
back. A clash whose tiles are moving ends as it would. Without it, turning the switch off while a clash is locked
would freeze its bets' tiles until the switch came back. The cost is the module's two connections to postgres, and
its schema created on a database that never had a clash.

The reconciler also drains any remaining test clashes from the former rollout. Those records retain their test
marker so settlement never moves real tiles and their events stay out of public announcements.

Clashes pause whenever Planet freezes the map (by rule or for an arena) and during every scheduled Battle,
including the season finale. Gameplay calls and each reconciler tick check for both conditions. Either one
blocks play until both have ended. Players can still read the rules and leave a room. The reconciler cancels
waiting and playing clashes, stops their matches and releases their locks. A clash already settling completes
its transfer. If a check fails and neither service confirms a pause, gameplay calls return `Unavailable` and
the reconciler retries next tick without cancelling or advancing clashes.

## Talking to the others

- **Gamemaster** answers `GetBattleStatus` for the current Battle window.
- **Planet** answers `GetFreeze` for the map, `GetProvinceHolders` and `GetProvinceGround` for the region,
  `GetAllegianceOf` for the country, `GetHeldTilesOf` for a bet's tiles, `LockTiles`, `UnlockTiles`, `TransferTiles`,
  and `GetTiles` for the points the split reads. The internal `GetHeldTilesOf` is the public `GetHeldTiles`
  for a named holder because the reconciler acts for every player.
- **Progression**: `GetLevel` for the organiser's gate, and for each player's level when it sits, kept on its seat
  for the page's badge (`Player.level`). It is not read again: a level gained in the room shows at the next clash.
- **The minigame**: `PlayMatch` books a match with its teams; `GetMatch` reads whether it ended and its ranking;
  `StopMatch` stops it when the clash is cancelled (`minigames.v1.InternalService`). The booked matches run as the
  practice's do, in memory. The match's id is the clash's: a page that watches a clash's match asks the minigames
  for it by the clash's id (`WatchMatch`, see [Minigames](minigames.md)), so watching added nothing to this module.
- **A clash's own chat line for a change** hooks on the `clash.Changed` fact: the use case's transaction tells it
  through the feed after the commit, with the old and the new settings, as it tells the page's `ClashChanged`.
- **The chat**: `ClashOpened` and `ClashEnded` go out through the module's outbox; the
  [announcements](announcements.md) turn them into a `clash_opened` and a `clash_ended` line. `ClashOpened`'s count is
  the pot at the opening, as the page shows it, not the organiser's bet: a short organiser stakes fewer tiles.
- **Each clash's chat room hears its seat facts**: `clashtx` records `ClashPlayerJoined`, `ClashPlayerLeft`,
  `ClashPlayerKicked`, `ClashBetChanged` (the count before and after; a restake that keeps the count tells nothing),
  `ClashRulesChanged` (the game and team size before and after) and `ClashBetsLocked` in the outbox, in the transaction that keeps the clash, so a fact is told once the row is. A cancel
  is a `ClashEnded` with its `cancel_reason` and no ranking; the world's `clash_ended` line skips it. Each becomes one
  `clash_fact` line in the clash's room alone. A new fact is a case in `clashtx/room_facts.go`, an event, a subscriber in
  the announcements' `clash_room_subscriber` and the page's sentence.
- **The chat never asks the clashes who sits.** The announcements tell the chat who writes in the room from these
  facts (see [Chat](chat.md)); the module serves no internal call. With the switch off, the drain's cancels close
  every room.

## The wire

- **`Clash.buy_in` is present for Simple, even at zero.** Custom clashes omit it, including clashes created before
  the choice existed. The server stores `fixed_buy_in` alongside the immutable `opening_bet`. A new seat must echo
  the same optional amount in `JoinClashRequest` so an older client cannot commit tiles without showing the buy-in.
  The opening snapshot includes the organiser's ready mark. Each Simple join emits `PlayerJoined`, `BetChanged`
  and `ReadyMarked` in order. A `BetShort` in Simple also revokes that player's readiness.
- **One stream (`ListenForEvents`) of the clashes' facts**, each with the clash's version, plus heartbeats. It is
  told after the commit, from the process's own feed (a copy of the minigames' live hub), so a fact never precedes its
  row.
- **A clash's facts come in the order of its versions, and every version tells at least one.** Two calls on one clash
  may commit in one order and tell in the other, so the feed holds a version told early until the one before comes,
  and drops one older than what it told. The page applies each clash's facts in order and reads the clash again when a
  version is missing. A gap can still happen: after a restart, the first version the feed hears of a clash starts its
  order, and a clash waiting on 16 later versions stops waiting.
- **Each seat keeps its bet's stake** (`stake_tile_ids`): the tiles the page paints on the globe. Set bet and create
  pick them as the lock does, with `GetHeldTilesOf`: one board scan (a few ms) per bet change, under the rate limit, and
  none per viewer, who reads rows. The lock picks again, and the stake becomes the locked tiles (`ClashLocked` carries
  them); until then a stake can name a tile that changed hands. A player who holds fewer tiles than its bet is short at
  once, its stake the tiles it holds. The pot the page shows is the sum of the stakes' sizes, not of the bets' counts;
  `MarkReady` picks the stake again, so a ready seat's stake is its bet.
- **The seat facts the page needs before a tap are read, not guessed from a refusal.** A clash names the players
  kicked from it (`kicked_account_ids`). `GetMyAllowance` gives the clashes the caller organised and joined in the game
  day, counted as the daily limits count them (a copy of the store's query, checked equal by a test), and when the
  day ends; the page takes them from the rules' free numbers.
- **A page that was away at the end reads it** with `ListMyEndedClashes`: the caller's ended clashes (finished or
  cancelled) whose result it has not seen, the newest 10, each with its ranking, its players and stakes, the gifts,
  each player's tiles won and lost (`outcomes`) and each winner's tiles (`awards`). The admin's `ListClashes` reads the
  same `EndedClash`. The page calls `MarkResultSeen` once it has shown one.
- **"Seen" lives on the server, on the player's seat** (`players.result_seen`), not on the device: a new device would
  know nothing and play every recent result again. There is no time cut: the [loss recap](loss-recap.md) leaves a
  clash's transfers out, so this is the only place a player who comes back after days learns what a clash cost it.
  The answer is bounded instead. A player who left before the end has seen it: one who left or was kicked has no seat,
  and an organiser who left (or pledged another flag) keeps its seat in the cancelled clash with the mark set. A seen
  mark changes no version and tells no fact: no other player sees it.
- **`GetClashRules` is public**, as the list and the stream are (but see [Test](#test)): the page reads who may organise and the most bet
  before it shows a door, and a refusal (the switch off) shows none.
- **A refusal the page names carries a `ClashRefusal` detail** (its reason), as the chat's mutes carry a
  `MuteRefusal`: the page reads the reason, never the text. The Connect code stays the same. A refusal its code says
  alone (`Unauthenticated`, `NotFound`) carries none, nor one the page's buttons never let a player meet.
- **Every change needs a signed-in player** and passes a rate limit per account and per address (copied from the
  flags' upload limit; `clashes.calls`, cpratelimit's defaults when empty).
- **Admin**: `ListClashes` (by ended time, a window of 7 days at most), `CancelClash`, `GetRules`, `SaveRules`.

## Known gaps

- **An open clash is not cancelled at a season reset**; its region and bets are read again at lock.
- **The region is checked at create only.** An organiser who loses the region after it still plays.

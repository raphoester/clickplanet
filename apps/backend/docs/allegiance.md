# Allegiance: one change of flag an hour

**An account plays for one flag, and may change it once an hour.** Before this, a player could paint for one country
and defend another click to click. **Only `PledgeAllegiance` sets or changes the flag: no play ever does.**

**Every play is for the flag held, whatever flag the page names** (since 2026-12-08): a click, a shield, a bomb, a
virus, a mine, a trap and a rally each still send a `country_id`, and the server reads it only for an account that
holds no flag yet. A tab left open on the flag before a change plays for the new one, and its stream tells it to
follow (`allegiance_changed`). Before, such a tab was refused at every click, and the bomb, which checked nothing,
was announced under the page's flag ("Bahamas bombed Ukraine" for a French player, 2026-12-08).

- **The rules are on `Allegiance`**, pure and tested in the `allegiances` root.
  `Pledged(flag, at)` is a pledge: the first flag is kept with no wait, the next
  change is free too and starts the wait, and another flag within `changeEvery` (1h)
  of it is `allegiances.Refusal` (`ErrChangedTooSoon`), with the flag held and until
  when. The same flag again changes nothing. `Played()` is the flag a play is for: the flag
  held, and for an account with no flag yet a `Refusal` (`ErrNoFlag`).
- **A rule set may lock the flags** (`allegianceLocked`, part `allegiances.LockPart`, see [Rules](rules.md)): a
  battle's set does, so no player switches sides in the middle of a fight (the owner, 2026-10-31). Planet never hears
  of a battle: the lock is a rule of the set in force, like a freeze. While it is on, `Pledged(flag, at, lock)` refuses
  another flag to an account that holds one (`ErrLocked`), even after the hour, and the refusal says `Locked`. A first
  flag and the same flag still go, so a newcomer joins mid-battle. The hour's wait is not touched: a change before the
  battle still counts after it. A play is never refused for the lock: it is for the flag held.
- **While the knock-out plays, only a flag still in may be picked** (the owner, 2026-11-09): `Pledged(flag, at, lock, standing)` reads
  `Standing.Stands`, which the tile storage answers (see [The knock-out](capitals.md#the-knock-out-capitalsknockout)). A flag knocked
  out, or with no capital (a sold flag with no seat), is refused, `ErrDown` (`FailedPrecondition`), to a
  newcomer too. **An account whose flag does not stand changes at once, past the lock and the hour, and the change
  starts no wait** (the owner, 2026-11-23): the account keeps no `changed_at`, as after a release. While the battle
  plays, its lock still holds the flag picked, unless that one is knocked out too. **Once the knock-out ends, such an
  account changes back once, at once**, to any flag, and that change starts the hour. The other accounts are free too:
  under the lock no flag that stands changes, and a knock-out battle plays more than the hour (Capital Siege, 80 to 87
  minutes). Before this the forced change started the hour, and after the Capital Siege of 2026-11-21 the operator
  released each player by hand. While the knock-out does not play every flag stands, so nothing changes there.
  `Played` is not touched: with the reach, a flag with no land reaches nothing already (without it, see
  [Arena battles](arenas.md#known-gaps)).
- **A player who moves its tiles to the flag it paid for plays for it at once, starting no wait**
  (`Allegiance.Moved`, `Book.Move`, told as a pledge), past the lock and the hour; one that keeps them is released as
  `ReleaseAllegiance` does. See [The move offer](move-offer.md).
- **`allegiances.Book.Pledge(ctx, payer, flag)`** applies `Pledged` at the clock's
  time, in the store's `Change`: one transaction under `pg_advisory_xact_lock` on the
  account, so two tabs pledging two flags at once cannot both change it. A caller with
  no account is `ErrNoAccount`, and a flag that is no country `clicks.ErrUnknownCountry`.
  **A pledge that sets or changes the flag is told**, once written: `Teller.Pledged`, which
  `allegiance_facts` tells as `planet.v1.AllegiancePledged` (the account, the flag, the
  flag it left, empty for a first one) through the facts log, as the other facts go. The
  same flag again, a refusal and a release tell nothing. `alerts` hears it to move the
  player's Discord role (see [Discord pings](alerts.md)), and `chat` to end the player's stream of the room of the
  flag it left (see [Chat](chat.md#rooms)). In planet, the book's `allegiances.Tellers` also tell `notices.Board`
  (`allegiance_streams`), which moves every planet stream of the account to the new flag's mines (see
  [The mine](mine.md#who-sees-the-mines)) and sends each of them `allegiance_changed`, the flag alone: the page reads
  `GetAllegiance` again and follows it. **`Book.FlagOf`** reads the flag a caller plays for, for a stream as it opens
  and for `GetMines`.
  **`Book.Played(ctx, payer, asked)`** reads the store, with 1s to do it, and answers the flag the play is for: the
  one held. A caller with no account (`auth` off) plays for the flag asked, and so does an account with no flag that
  asked for no flag the game plays: the play refuses it as an unknown flag.
  **A flag that cannot be read refuses nothing**: the read's error is `ErrUnread`, with the flag asked, which every
  play lets through and `log_allegiances` logs, as a refusal that cannot be read does (see
  [Anti-bot](antibot.md)). Postgres down lets an account play the flag its page names, rather than stop every click;
  a shield still needs postgres to be spent.
- **The click reads it after the refusal and before the throttle** (`allegiance_click`,
  between `refusal_click` and `throttle_click`): it plays the rest of the chain for the flag held, a refused caller is
  told its refusal first, and a click of an account with no flag spends no token. `Out.Country` is the flag played,
  which `try_click` tells in `ClickTried`. **Each charge's gate reads it first** (the shield's, the virus's, the mine's,
  the trap's, the rally's, and `drop_bomb_usecase`) and answers the flag the use case plays, before anything is spent.
  A claim, a quiz and a refill name a flag only for what they announce, and are not held.
- **A refusal is `FailedPrecondition` with a `planet.v1.Allegiance` detail**
  (`allegiancemessage.Refusal`): the flag held, `changeable_at_unix_ms` and `locked`, for a pledge; a play is refused
  only with no flag held, and that detail has no country.
- **A flag must be playable** (`clicks.CheckFlag`, planet's catalog: see [The flags module](flags.md)): one the game
  ships with, or one opened since and not closed. A closed one is refused as an unknown flag (`ErrUnknownCountry`) for a
  pledge and for a click; its land stays. **A closed flag does not stand** (`Book`'s `standingFunc`), so the accounts
  that play for it change at once, past the hour and the lock, as for a flag knocked out; `Allegiance.closed` tells the
  page. While the rules lock the flags (a battle), a closed flag stays playable until the lock lifts.
- **The operator may lift the wait** (`AdminService/ReleaseAllegiance`, see [Operator tools](admin.md)):
  `Released()` keeps the flag and forgets the change, so the next change is free as the first one is. A lock still
  holds.
- **`ClickService/GetAllegiance`** answers the caller's (`allegiance_query`, straight
  from postgres, and `locked` from the set in force), as `Identified`: unset for an account that never pledged a flag,
  and `changeable_at_unix_ms` 0 for a flag never changed. Not `NO_SIDE_EFFECTS`. A set taking over sends
  `rules_changed`, and the web client reads it again.
- **`InternalService/GetAllegianceOf(account_id)`** is the same read for another module
  (`missions`, to draw an account's day; `chat`, to let an account into its flag's room), with the same query. An id that is no account is `InvalidArgument`.
- **`ClickService/PledgeAllegiance(country_id)`** is `Book.Pledge`, and answers
  nothing: the client reads `GetAllegiance` after it. `Identified`, since it writes
  only the caller's own state. No account is `Unauthenticated`, a flag that is no
  country `InvalidArgument`, and a change inside the hour or under a lock is refused as above. **The
  web client pledges** when the player picks a country, and before the first click of
  an account that holds no flag: a new guest gets its account from the mint of that
  click, so it has none at load.
- **No memory copy: every play reads postgres**, and a change writes
  it, in `planet.allegiances` (`account`, `flag`, `changed_at`, NULL for a first flag).
  Only the tile map is kept in memory and flushed. A failing database lets the click
  through, as above. `allegiances.StoreContractSuite` runs on postgres and
  on `MemoryStore`, the fake the use cases are tested over (behind the tag).
- **A row is never deleted**, not even with its account: without the row the next flag
  is a first flag again, which would hand out a free change. The row names nobody once
  the account is gone.
- **Guests are held per account**, like the bank: a private tab is a new guest and
  a new first flag.

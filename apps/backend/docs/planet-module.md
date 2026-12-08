# Inside the planet module: concepts, not layers

**There is no `domain` package and no `adapters` package, deliberately.** Both
name a layer, and a layer is the one thing every part of a module has in common
— so a package called that collects whatever does not fit elsewhere. What sits
under `internal/planet/internal/` is **one directory per concept of the game**,
and each concept carries its own layers inside it:

```
internal/planet/internal/
  clicks/                         the board: tiles, the map, what a click costs
    usecases/<name>_usecase/      one package per procedure
    inmemory_tile_storage/        an adapter: <tech>_<thing>_<role>
    embedded_board/
  ledger/                         every take and every bomb, and the operator tools that read it
    inmemory_ledger_storage/
    postgres_ledger_store/
    usecases/
  charges/                        the wallet: what each account holds and spends, and the grants it pays once
    postgres_charge_store/
    postgres_grant_store/
    inmemory_grant_store/
    usecases/
  viruses/                        a virus's way from the hand to the map, and the runner that spreads each one
    usecases/
  mines/                          a mine's way from the hand to the map, and the runner that sets off the ones a take tripped
    usecases/
  traps/                          a trap's way from the hand to the map, and the Snare that drains a taker's bank
    log_snare/
    usecases/
  rallies/                        a rally's way from the hand to the globe, the account's last one, and what a click inside costs
    postgres_rally_store/
    usecases/
  fish/                           the fish biomass of the world's sea, embedded, and the fish a bomb at sea fries in it
  notices/                        a spread, a rally and a trap sprung to every stream, a grant to the account's own, a mine or a
                                  trap laid to its flag's
  placements/                     a shield between the hand it left and the map's flush, and the boot that gives it back
    postgres_placement_store/
    usecases/
  allegiances/                    the flag each account plays for, and when it last changed it
    postgres_allegiance_store/
    log_allegiances/
  rules/                          planet's own rule values: the bounds a part checks, the fixtures; the sets are cprules'
    parts/                        the one list of the parts
  arenas/                         the shell of a fresh map an arena battle is fought on: when it opened and closed, its freeze,
                                  and the Seed contract it starts from; its map is the tile map's
    postgres_arena_store/
    usecases/
  seeds/                          the patterns a fresh map starts from (capitals), each an arenas.Seed
  resets/                         the map's resets, each applied once
    postgres_reset_store/
    usecases/
  archives/                       the ledger's rows before a reset, moved to R2 on the operator's order
    postgres_archive_store/
    postgres_archived/
    s3_archive_bucket/
    usecases/
  refusals/                       the callers planet refuses, and until when: the latest decision on each
    postgres_refusal_store/
    log_refusals/
  facts/                          what callers did, told in order to whoever listens: the log and its relay
  planetv1controller/             the edge: maps the wire to the use cases, nothing else
    get_account_takes_handler/account_takes_query/  InternalService/GetAccountTakes, progression's backfill of its
                                                takes by country, straight from ledger_events
    get_ledger_handler/changes_query/           AdminService/GetLedger, straight from ledger_events too
    get_loss_recap_handler/loss_recap_query/    ClickService/GetLossRecap: what a flag lost since a time, the map in memory
                                                over ledger_events from that time
    get_tile_holder_handler/holder_query/       ClickService/GetTileHolder, the last take of one tile, from ledger_events
    get_recent_map_history_handler/recent_history_query/  ClickService/GetRecentMapHistory: the map in memory rewound
                                                over ledger_events from its head, kept until the next half hour
    get_landmass_handler/landmass_query/       ClickService/GetLandmass: the holders from the tiles
    get_province_handler/province_query/       ClickService/GetProvince: the last fortify from ledger_events
    get_holdings_handler/holdings_query/       ClickService/GetHoldings: what each flag holds, from the tile map's tally
  subscribers/                    the edge for events: player.v1.PlayerForgotten → anonymize_takes_usecase
  commands/                       the edge for commands: planet.v1.GrantCharges → apply_grant_usecase,
                                  planet.v1.RefuseCaller and AdmitCaller → refusals.Book
```

- **`clicks/`** — what a click is worth, what the map looks like, and what
  changes when somebody takes a tile. Its root holds the rules that need no
  port: `Board` (which tile ids exist), `Toll` (what a click costs), `Tile` (a tile's
  owner, shields and holder, and `Claimed`, the one rule a player's claim changes them by),
  `Outcome` (taken, shielded or unchanged), `ShieldError`, `Claiming` (a player's claim
  read, decided and written under one lock of the tiles, then its fortify, as an
  `Impact`; see [A claim is one lock](tile-claim.md)), `Pacing` (how an
  operator's bulk change is spread out), `Geography` and `Borders`.
- **`ledger/`** — every act of a player on the map, oldest first. Its root holds `Event` and its kinds (`Taking`, `Striking`, `Spreading`, `Enclosing`, `Bombing`, `Shielding`), `Entry`, `Scene`, `Footage`, `History`, `Rewind`, `Recent`, `Player`, `Tally`, `Runs`,
  the `Storage` port, `Recording` (the tile writer that records each act) and `Retention`. `FindPlayers`, `TopPlayers` and
  `RevertPlayer` live here: they are one moderation workflow — find, see the refusal, undo. The ban is the antibot's
  (`antibot.v1.AdminService`).
  **The postgres copy is the whole history**: the memory keeps 72h, while `ledger_events` keeps every event and
  only blanks its address past the retention. `planet.v1.InternalService/GetAccountTakes` reads it there
  (`account_takes_query`), for progression's backfill of its takes by country, a page of 500 accounts at most: each account's
  tiles before its bound by the flag they were taken for and by the flag that held them, counting a take's own row
  and each tile in a spread's, an enclose's, a virus's or a mine's payload, as `Taking.Replay` does, a forgotten
  event too; then each forgotten event before the bound, as `TakesForgotten` tells it; and the ledger's end, the bound
  of an account with none. A parity test runs every kind of event through both. Until progression kept its own projection (built
  2026-11-30) it asked planet's old `GetTakesByCountry` at each call, a read of the account's every event (see
  [Progression](progression.md#takes-by-country)).
  **The events a revert forgets are told** (`relay_forgotten_usecase`, `planet.v1.TakesForgotten`): see [A revert
  erases the takes it forgot](revert-erasure.md#told-to-the-other-modules).
  **`InternalService/GetPlayDays(account_ids)` reads it there too** (`play_days_query`): the UTC days each account of a
  page (500 at most) took a tile on, from the events the relay tells as `TilesTaken` (a take, and a spread or an
  enclose that took a tile; a reverted one too), found through `ledger_events_account_kind`. A parity test runs every
  kind of event through it and `Replay`. Progression's backfill of the days played asks it.
  **`InternalService/GetLedgerTotals(since, until)` reads it there too** (`totals_query`): the events of each kind in
  the window and the accounts that made them, in one scan of `taken_at` (no index on it: seconds over a season). The
  gamemaster asks it once per ended season and keeps the answer (see [The gamemaster](gamemaster.md)).
  **`InternalService/GetMapHistory(since, until, step)` replays it from the last map reset at or before `since`**, or
  from its first event when none precedes it (`history_query`, `ledger.History`): the map is blank at a reset, so
  what came before it changes nothing, and a season's history reads the season's events alone (`WHERE taken_at >=`
  the reset, not the 4 million of the seasons before; the clips job asks it every run). Each tile of a frame says the
  seconds into the step it went to its owner (`seconds_into_step`, its last change of the step: an enclosure's tiles
  share one), so a replay plays each change at its time. The map at each step, the first frame every tile held at `since`, each next one the tiles whose
  owner changed, and each tile's changes and shield hits in the window, by `Event.Replay` and `Event.Strikes`, so no kind
  is asked. The read stops at the first event at or after `until`, since positions follow time, and the map's resets
  (`map_resets`, which write no event) wipe it at their time. It is the world's map: an event made while an arena's
  played changes no frame and no hit (see [Arena battles](arenas.md#the-ledgers-readers)). What a revert wrote is not in
  it. **The whole ledger is read for one caller at a time** (`world_replay.PostgresReplay.Replay`, in the order asked):
  every `GetMapHistory` (the gamemaster's season parts, the clips) and every revert wait in one line. Each read holds a
  season in memory and in postgres's page cache, and four at once stopped the clicks on 2026-11-29 (see [A revert
  erases the takes it forgot](revert-erasure.md#the-caches)). A caller that leaves the line reads nothing, and a read
  has 10 minutes from its turn, so the reads ahead of it spend none of its time.
  **A read starts at its season's first position, by the primary key** (since 2026-11-30): `postgres_ledger_positions`
  finds the first event a minute before the blank map in a few dozen lookups of the key, since positions follow time
  to a few milliseconds, and the read filters the time from there. Until then the query filtered the time alone, and
  postgres read every row of every season, then sorted the season: a 1-million-row ledger read for its last 10% touched
  10,384 pages, and now 1,310, with no sort (`plan_test.go` pins the plan). The erasure before the head starts there too.
  The ledger has no index on time: one built on millions of rows at boot could outrun its minute.
  **`ClickService/GetRecentMapHistory` is the last 24 hours of it, public**
  (`recent_history_query`, `ledger.Rewind`): rewound from the map in memory over the rows from the ledger's head, never
  replayed from the reset, and built once per half hour for every caller. See [The map's last 24
  hours](recent-map-history.md).
  **`ClickService/GetTileHolder(tile_id)` reads it there too** (`holder_query`): the last change `Taking.Replay`
  makes of the tile (a take, a tile a spread or an enclose took, a bomb's clear), as `{account_id, country_id,
  taken_at_unix_ms}`. A clear is no holder. **A take with no account still holds the tile**, with no `account_id`:
  a deleted account's takes keep their flag and time, and the client shows it as a deleted account. It needs no token. It knows no name: the
  client names the account with `player.v1.PlayerService/GetPlayer`, as the admin page joins `TopPlayers`. **It skips
  the events a revert forgot** (`forgotten`, see [Durability](durability.md)), as memory replays none of them, so a
  tile a revert gave back names the take it went back to. Until 2026-11-10 it named the reverted take, of another
  flag, and the card showed nothing. **It reads the takes of the map that plays**: while an arena plays only its own,
  after it none of its (see [Arena battles](arenas.md#the-ledgers-readers)). A revert writes no event, and the last second is not
  flushed yet, so the client names the holder only while the tile still wears its `country_id`. A parity test runs
  every kind through both.
- **`archives/`** — the ledger's rows before a map reset, moved to R2 when the operator orders it (`Order`, `File`,
  `Count`, `Next`, `Ordered`), and the guard that refuses a read from before an archived reset. See [The ledger's
  archive](ledger-archive.md).
- **`refusals/`** — the callers planet refuses, each a scope or an account (`Caller`), until when, and when that was
  decided (`Refusal`, `Decision`). It keeps the latest decision (`Refusal.Decided`), from the commands another module
  sends in planet's words (`RefuseCaller`, `AdmitCaller`). `Book.Refusal(payer)` is what the click, the bomb and the
  shield are refused from. See [A ban is told](antibot.md#a-ban-is-told).
- **`facts/`** — `Log` stamps each fact of a caller later than the one before and keeps it; `Relay` sends them every
  100ms, in order, from one goroutine. What tells: `try_click`, `get_map_usecase`, `listen_for_events_usecase` and
  `allegiances/allegiance_facts`. Planet does not know who listens. `Fact` is an alias of its func type, so a port that
  names the func type itself is met by the log. The box facts went with the offers on 2026-11-11, told from their own
  log.
- **`charges/`** — the wallet: `Held`, `Holder`, `Kind` (and `KindOf`, `EncodeKind`: planet.v1's word for it),
  `Charges` and its `Store`, `GrantID`, and the wallet's rules (`charges.Rules`, `charges.Part`, `charges.*` in a set).
  It is what planet answers the offers on its `InternalService` (`GrantCharges`; `GetChargesOf` went on 2026-11-13,
  with the wrong answer's hand, and `GetRoom` on 2026-11-16, when the bonuses module's draw stopped reading the hand). Its root also holds the rules a charge plays by: `Terrain` and `Pocket`
  (what an enclose closes) and `Bombing` (where a bomb lands and what it clears). See [Charges](charges.md).
- **The offers** (the box registry, the quizzes and their bank, the welcome, the hourly caps, what a box or a right
  answer grants) were `bonuses/` and `quizzes/` here until 2026-11-11, cut apart from the rest by step A
  ([Offers and the wallet](offers-and-wallet.md)). They were the bonuses module, which asks planet in its words
  ([The bonuses](bonuses.md)); the quizzes have a module of their own since 2026-11-13 ([The quizzes](quizzes-module.md))
  and the boxes since 2026-11-15 ([The boxes](boxes-module.md)).
- **`viruses/`** — a virus's way from the hand to the map (`Gate`, `Outbreak`), the use and the runner that spreads it
  every 20 s. Its rules are `clicks.Virus` and `clicks.Contagion`, since the tile storage keeps every live virus with its
  map. See [The virus](virus.md).
- **`mines/`** — a mine's way from the hand to the map (`Gate`, `Blasting`), the lay and the runner that sets off the
  mines a take tripped, woken by the storage's fuse. Its rules are `clicks.Mine` and `clicks.Minefield`, since the tile
  storage keeps every mine with its map. See [The mine](mine.md).
- **`traps/`** — a trap's way from the hand to the map (`Gate`), the lay, and the `Snare` the claim calls when a take
  springs a trap: it drains the take's player's bank and tells every stream. Its rules are `clicks.Trap` and
  `clicks.Trapline`, and the spring is `clicks.claim`'s, since the tile storage keeps every trap with its map. See
  [The trap](trap.md).
- **`rallies/`** — a rally's way from the hand to the globe (`Gate`, `Muster`), the call, the account's last rally in
  postgres (not map state: a ring is a place and a time), and the `Discount` the throttle asks what a click costs. See
  [The rally](rally.md).
- **`fish/`** — the fish biomass of the world's sea, a 1° grid `make fish` writes from FishMIP's data, read at the boot
  (`Embedded`), and the fish in a sea a bomb fills (`Biomass.Fish`), which `charges.Bombing` asks. See
  [The fish a bomb at sea fries](bomb.md#the-fish-a-bomb-at-sea-fries).
- **`notices/`** — what planet tells the streams open beside the map's changes: a spread and a rally to every one, all a
  signed-in account holds after a grant to its own, a mine or a trap laid to the streams of its flag's players alone
  (each stream knows its caller's flag, and every pledge moves it), and a trap sprung to every one, the taker's own with
  `yours`. `ListenForEvents` merges it with the tile feed.

**A concept's root is its domain.** The use cases under `usecases/` load, call
the root, and persist; a rule that could be unit-tested without a port belongs
in the root.

**An adapter lives under the concept whose port it implements**, named
`<tech>_<thing>_<role>` — `inmemory_tile_storage`, `embedded_board`. A
second implementation of the same port is a sibling directory, not a new layer.

**A port with a contract suite pins what every adapter must do.** `clicks.TileStorage`
is the whole tile map as it is kept, and `clicks.TileStorageContractSuite`
(`tile_storage_contract_testing.go`, behind the `testing` tag) is its behaviour:
a no-op publishes nothing, a blast is one event, a restore is a compare-and-set,
a shield placed while a claim decides waits for its write, and so on. An adapter's test suite embeds it and sets `NewStorage`, then adds only
what is its own — `inmemory_tile_storage` adds the snapshot and the slow-subscriber
tests. A second tile storage runs the same suite by embedding it the same way.
A port with one adapter and no second one coming (`ledger.Storage`) has no suite.

**The controller is the one exception**, at `internal/planet/internal/planetv1controller/`,
because it serves every concept over one Connect service. It only maps.

## Use cases (`<concept>/usecases/`)

**One package per procedure, and each declares its own ports.** Each exports
`New` and a `UseCase` with one `Execute`:

| package | what it does | what it needs |
|---|---|---|
| `clicks/usecases/click_usecase` | validates the country and the tile, then clicks it and answers what the click did | `TilesChecker`, `Tiles`, `CountryChecker` |
| `clicks/usecases/get_map_usecase` | a range of the map as one dense batch, told as a `MapRead` | `Board`, `DenseMapReader`, `Facts` |
| `clicks/usecases/map_density_usecase` | how many tiles there are | `MaxIndexReader` |
| `clicks/usecases/get_budget_usecase` | a caller's allowance, unspent | `ClickBudgetReader`, `Pricer` |
| `clicks/usecases/listen_for_events_usecase` | one client's live feed, heartbeat included, told as a `StreamOpened` | `UpdatesSubscriber`, `Notices`, `RulesFeed`, `Facts` |
| `ledger/usecases/find_players_usecase` | who is painting a flag, and where, and whom planet refuses | `Ledger`, `Owners`, `Borders`, `Refusals`, `CountryChecker` |
| `ledger/usecases/top_players_usecase` | who takes the most tiles, every flag, and whom planet refuses | `Ledger`, `Owners`, `Refusals` |
| `ledger/usecases/revert_player_usecase` | gives back what one caller's takes still show, from the whole season | `Ledger`, `World`, `Map` |
| `ledger/usecases/anonymize_takes_usecase` | flushes the ledger, then takes a deleted account off every take postgres keeps, then forgets it as the holder of its tiles | `Ledger`, `Takes`, `Tiles` |
| `ledger/usecases/replay_usecase` | the map as it was at a time, and every act on it since | `Ledger`, `Resets`, `MaxIndexReader`, `DenseMapReader`, `Clock` |
| `ledger/usecases/relay_forgotten_usecase` | tells each event a revert forgot, once flushed, as `TakesForgotten`, then marks it told | `Ledger`, `Sender` |
| `charges/usecases/drop_bomb_usecase` | spends a bomb where it was aimed | `Bombs`, `Map`, `Clearer`, `CountryChecker` |
| `charges/usecases/get_charges_usecase` | what the caller holds | `Charges` |
| `charges/usecases/use_refill_usecase` | fills the caller's bank with its refill | `Refills`, `Bank`, `Pricer` |
| `charges/usecases/grant_charges_usecase` | the operator gives an account charges | `Charger`, `Streams` |
| `charges/usecases/apply_grant_usecase` | grants the charges of a `GrantCharges` command, once per grant | `Grants`, `Charger`, `Streams` |
| `charges/usecases/pay_usecase` | pays a grant another module makes at once (`InternalService/GrantCharges`, the offers'), once per grant id, and answers what was kept and the hand after | `Grants`, `Charger` |
| `charges/usecases/place_shield_usecase` | spends a shield on a tile of the caller's flag | `Gate`, `Escrow`, `Tiles` |
| `placements/usecases/return_placements_usecase` | at boot, gives back every shield a stop left between the hand and the map | `Placements`, `Escrow` |
| `resets/usecases/reset_map_usecase` | wipes the map once per reset (see [The map reset](map-reset.md)) | `Tiles`, `resets.Store` |
| `archives/usecases/order_archive_usecase` | the operator orders the rows before a reset to R2, once the ledger's head passed it (see [The ledger's archive](ledger-archive.md)) | `Resets`, `Store` |
| `archives/usecases/archive_ledger_usecase` | moves the next file of rows an order asked: written to R2, kept, then deleted a step at a time; a `Runner` | `Store`, `Bucket` |
| `arenas/usecases/open_arena_usecase` | reads the battle's set, saves the world's map and plays the arena's seeded one, once per arena (see [Arena battles](arenas.md)) | `Tiles`, `Setups`, `Arenas`, `InPlay` |
| `arenas/usecases/close_arena_usecase` | deletes the arena's map and plays the world's again, once per arena | `Tiles`, `Arenas`, `InPlay` |
| `cprules.PlayUseCase` (shared, see [Shared](shared.md)) | plays the set postgres keeps, at boot and when it changes | `Store`, `Choices`, `Enforcer` |
| `cprules.SaveUseCase` (shared) | the operator makes a set or replaces its values; never the one that plays | `Store`, `Replaying` |
| `ledger/usecases/relay_ledger_usecase` | tells the other modules what the ledger flushed past its cursor, in ledger order: `TilesTaken` and `ShieldsStruck`, one per event in parts of `PartTiles` (4,096) at most, `BombLanded`, `Fortified` and `ShieldPlaced`, each with its position, each tile with its index in its event and a taken one with its point on the globe; a `Runner` | `Ledger`, `Cursor`, `Borders`, `Positions`, `Sender` |

**The interfaces in that last column are declared by the package that calls
them**, not gathered in a `gateways.go` every use case imports. A shared port
file makes every dependency everyone's, so `Click` ends up compiling against the
map reader it never calls. Here, adding a dependency to `get_map_usecase` is
invisible to the others — `inmemory_tile_storage` happens to satisfy several of
these ports at once, which is why `module.go` hands it over several times.

**`click_usecase` is the only one with an interface of its own (`IUseCase`)**,
because the click chain decorates it, from the inside out — `spread_click`, `enclose_click`, `prom_click`,
`throttle_click`, `reach_click`, `allegiance_click`, `refusal_click` and `try_click` (`module.go` builds it). The counting is a wrapper rather than a line inside the rule, so
a process that does not want it leaves it out and the rule does not change.

**`try_click` is outside every gate**, so a try the refusal, the allegiance or the throttle stopped is told too, with
what stopped it (`ClickTried.outcome`), and the bank the click left (`dry`), which the offers read. It changes nothing
and refuses nothing: it observes, as `prom_click` counts.
A gate in the chain would have to tell its own refusals, and three gates would tell one try. Until 2026-11-11
`bonus_click`, between the throttle and the reach, told the offers' registry in process.

`Geography` is in the `clicks` root, beside the sentinels and `TileUpdate`: the shape of the map, in `geography.go`. It is a model rather than a port — `embedded_board` builds one and hands it over. See [Map geography](map-geography.md).

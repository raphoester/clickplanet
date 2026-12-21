# Bounded contexts, one process

The backend is one Go process. Its modules are the ones `cmd/api/main.go` lists, each a folder under `internal/`: a
bounded context with its own domain types, its own proto package, its own storage and its own edge. That list is the
list of modules. This doc holds the rules between them.

## How modules depend on each other

- **Modules share only the process, the transport and the platform's packages** (`internal/shared/`, see
  [Shared](shared.md)). The flags the game ships with (`cpflags`) and the boards (`cpboards`) are the platform's data:
  reading them is not a dependency on the flags module, which keeps none of them.
- **A module never calls another module's code or reads its data in its own stack trace.** It calls over Connect on a
  loopback listener, to read or to ask for a change in the other module's words, or tells what happened as an event on
  Redis Streams. How each works: [The composite layer](composite-layer.md).
- **A downstream module speaks its upstream's language, never the reverse.** A change asked of the upstream is a call
  in the upstream's own proto package: the antibot calls planet's `RefuseCaller` (`proto/planet/v1/internal.proto`)
  from its own `BanChanged`. Planet tells what happened and is told whom to refuse; it never hears the antibot's words.
  A call is not a fact, so it does not break the rule that a fact is published where it happens.
- **The modules depend on each other with no cycle.** A module depends on another when its code uses the other's proto
  package: a call or an event heard. `cmd/api/modules_test.go` reads every module's imports, fails on a
  cycle, and pins each pair that once broke a rule. The full list of arrows is generated:
  [Every arrow between the modules](context-map-arrows.md).
- **`auth` and `arbitration` depend on no module, and `flags` on arbitration alone.** The flags module hears wrong decisions
  and asks arbitration for its judge. The shop's payments and the credits other modules give reach it as calls in
  its own words (`GrantTime`, `TakeBackTime`, `GrantCredit`). Arbitration knows no game module: the judges call it
  ([Arbitration](arbitration.md)).

## The cycles that decide an arrow's direction

The gamemaster plays the rule sets of planet, the antibot, the boxes, the bonuses, the quizzes and the missions. So no
module whose sets it plays may depend on the gamemaster, directly or through another module.

- **The bonuses may not hear progression**, since progression hears the gamemaster. Progression calls the bonuses in
  their words instead (`KeepUnlocks`, `PayLevelUp`), from its own subscribers to its own facts.
- **The missions know no day.** Hearing the gamemaster's days while the gamemaster plays their sets was a cycle.
- **The gamemaster plays none of the coins' rules**: the coins ask progression, which hears the gamemaster. The coins'
  rates are one document the operator edits.

## Where a concept belongs

- **The game modules face `player` for identity, and auth is player's detail.** Player hears auth's events and tells the
  others in its own words (`PlayerCreated`, `PlayerForgotten`, …), and answers what auth says of an account
  (`GetAccounts`). **Only `player`, `alerts` and the connector speak auth's language**: alerts because its Discord join
  needs the user's OAuth token, a secret auth keeps sealed and never puts on Redis; the connector to check the
  operator's token. The click token's key is the platform's: `cpbootstrap` fetches it once per process, so no module
  dials auth for it.
- **A reward is paid by the module that keeps it.** Granting is the offers', holding and spending is planet's. The boxes
  and the quizzes pay nothing: they tell each box caught and each answer, and the bonuses module pays. The bonuses
  module holds no charge: it grants through planet's wallet, in planet's words, and the wallet keeps what fits. The coins
  hand what they sell to its keeper: charges to planet, streak freezes to progression, flag time to the flags module's
  credits.
- **Scoring knows no season, day or battle.** It keeps books and rounds by the ids the gamemaster gives it. **The
  gamemaster knows rule sets by name, never their values**: never a point.
- **The chat knows no game.** A bomb, a podium or a flag's mission is only a line of a kind and a payload to it. The
  announcements module hears the game's facts and asks the chat to show each line; no module hears the announcements.
  A clash's room is the same: a room with writers to the chat, which the announcements open, feed and close from the
  clashes' facts. See [The announcements](announcements.md).
- **`internal/mcp` is not a bounded context.** It is the operator's connector: it owns no data and no proto package, and
  reaches the modules only as the admin page does, through the admin listener behind the gate. See
  [Claude as a connector](connector.md).

## Jobs live outside the modules

- **The clips job is a binary of its own** (`cmd/clips`). It shares no process and no config with the server, imports
  only `shared`, and reaches the server over ssh on the console listener, as an operator. **Its code is under
  `cmd/clips/internal/`**: `modules_test.go` and `cmd/contextmap` read `internal/` alone, so its calls do not count as
  the clips module's dependencies. An operator's call is not a module's dependency. Kept inside the module's package,
  the job made `clips` depend on the flags, the gamemaster and scoring.
- **A job decides nothing.** Promo says which battles are due and posts each teaser itself; `cmd/teasers` only renders
  the cards, uploads them and asks promo to post them.

## A module publishes its root package and hides the rest

- **Every module's interior is behind its own `internal/`** (`internal/planet/internal/clicks`). Go refuses to compile
  an import of another module's `internal/` package: no linter to run, no allow list to keep in sync.
- **So what one module may use of another is its root package**: `Config`, `NewModule`, and little more. This holds for
  `cmd/api` too: the composition root cannot reach a domain type, a store or a controller.
- **A `Config` may hold a field of an internal type** (`planet.Config.TilesStorage`). koanf fills it by reflection, and a
  caller can set its fields but cannot name its type. The settings are public because they are in the file; the code
  that reads them is not.
- **Adding a package inside a module is free. Taking one out of `internal/` is a deliberate act**, which shows in review
  as one moved directory.

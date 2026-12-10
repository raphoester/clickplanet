# Shared protobuf contract

`proto/` is the one source of ClickPlanet's API contract. Every app generates its own bindings from it; nothing is
copied by hand between apps.

## Where a message goes

- **One package per bounded context** (`planet.v1`, `chat.v1`, …). Connect derives each service's route from its
  package, so a new context gets its own path with no prefix to allocate.
- **A package splits its files by who calls**:
  - `<context>.proto`: the public service the pages call;
  - `events.proto`: what the module tells the others over Redis Streams;
  - `commands.proto`: what another module asks it to change on Redis, in the receiver's words;
  - `internal.proto`: what other modules (and auth's admin gate) call, served on the loopback internal listener alone. A
    change asked of another module is a call here, answered at once (see the backend's
    [The composite layer](../apps/backend/docs/composite-layer.md));
  - `admin.proto`: what an operator calls (`AdminService`), from the console listener, the admin page and the connector
    (see the backend's [Operator tools](../apps/backend/docs/admin.md)).
- **A message names a player by account id, never by name.** A chat message, a quote, a reaction, a scoring standing and
  the stream's `by_account_id` carry an account id; the page names it with player's `GetNameplates` and draws its badges
  from progression's `GetBadges`.
- **Every answer that names tiles names their board**, since two boards' tile ids collide (see [Boards](boards.md)).
- **The players' messages never carry a rule set's name**: the gamemaster's `Turn` and promo's `GetTeaser` speak the
  players' words.
- **A new kind of mission is a new message in a `oneof`, not a new field.**
- **A message postgres keeps as protojson is storage too**: each module's `rules.proto` (its rule sets) and promo's
  `Scenario`. A key the message no longer has is dropped on read.

## Changing a message

- **A change of the game's wire is a hard switch**: a page reloads when the backend restarts, so no tab keeps calling an
  old path or reading an old field (see [A server restart reloads the page](reload-on-restart.md)).
- **A removed field's number and name stay `reserved`, never reused.**
- **The backoffice does not reload**: after a change to an operator's call, reload the admin page by hand.
- **Every admin rpc keeps a comment, against the repo's no-comments default.** It is the description of the connector's
  tool, the text Claude reads before it calls, and a field's comment describes that input. The backend's tests fail on an
  admin method with none. `NO_SIDE_EFFECTS` makes a read-only tool (see the backend's
  [Claude as a connector](../apps/backend/docs/connector.md)).

## Regenerating the bindings

After editing a `.proto`, regenerate each app and commit what it writes:

```bash
cd apps/backend && make proto        # generated/proto, and the connector's generated/descriptors/admin.binpb
cd apps/frontend && npm run proto    # src/gen/grpc
cd apps/backoffice && npm run proto  # src/gen/grpc
```

Every app's `buf.gen.yaml` reads the whole `proto/` directory (the backend's from `apps/backend/proto/`), so a new
package needs no config change. Never copy the `.proto` files into an app.

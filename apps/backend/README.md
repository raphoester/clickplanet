# ClickPlanet — Backend

The Go API of [clickplanet.lol](https://clickplanet.lol). One process holds every module (one per bounded context),
and it needs postgres and Redis.

The docs are in [`docs/`](docs), indexed by [`CLAUDE.md`](CLAUDE.md). Start with [Commands](docs/commands.md),
[Configuration](docs/configuration.md) and [the bounded contexts](docs/bounded-contexts.md). To run the whole stack on
one machine, see [Local full stack](../../docs/local-stack.md).

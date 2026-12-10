# Adapters

## The Connect handlers

- **Each procedure is its own package** (`click_handler`, `get_map_handler`, …), which holds the one use case it calls and
  declares the one port it needs. It owns the mapping both ways and is tested on that mapping alone. A handler never sees
  an `http.ResponseWriter`: that is the point of serving the contract with Connect.
- **A service is a bag of handlers.** `ClickService` embeds its handlers and has no field, method, constructor or test of
  its own. Its one claim, that it carries every procedure, is checked at compile time
  (`var _ planetv1connect.ClickServiceHandler = ClickService{}`). A test that served it would test the handler packages
  again.
- **A caller's error becomes a Connect code in its handler, not centrally** (`clicks.ErrThrottled` becomes
  `CodeResourceExhausted`). The old shared `ErrInvalidArgument` was a status code dressed as a domain error: it told a use
  case nothing, and it made every caller error of the game the same one. What no handler maps is stopped by
  [The error net](error-net.md).

## The router and the contract

- **The proto package is the only version number.** Connect names each path from it (`/planet.v1.ClickService/`), so
  nothing is mounted under a prefix of ours, and the package names follow it (`planetv1controller`, `planetv1connect`).
- **One public server, one mux.** Operator and internal services are on listeners of their own (see
  [Operator tools](admin.md)). No connection demultiplexer such as `cmux` is needed: that is for a real gRPC server
  beside a REST one.
- **The server speaks HTTP/1.1 and unencrypted HTTP/2 (h2c) on one port** (`cpbootstrap` sets `http.Protocols`): gRPC
  and gRPC-Web need HTTP/2, and browsers use HTTP/1.1.
- **`generated/` is a committed copy of what the repo's root owns** (the protos, the boards, the quiz bank, the
  moderation policy), because the Docker build context is this app's directory. Never edit it by hand: run its make
  target (`make proto`, `make map`, `make quiz`, `make moderation`). How to change a `.proto`:
  [the shared protobuf contract](../../../docs/proto.md).

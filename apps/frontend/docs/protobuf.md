# Protocol Buffers

The page's types are generated from the shared [`/proto`](../../../proto) into `src/gen/grpc/` by `npm run proto`, and
committed. Never edit them by hand. How to change a `.proto`: [the shared protobuf contract](../../../docs/proto.md).

- **An `int64` is a `bigint` in the generated code: convert it at the edge.** `chatBackend.ts` turns `sentAtUnixMs`
  into a `number`, so nothing above it deals in two number types.

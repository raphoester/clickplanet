# Names and ids in signatures

A signature says what a call does and what it takes.

## Manipulators are verbs, builders are nouns

**A name says whether calling it changes anything** (from Elegant Objects). Only the auth module is checked against this
rule: fix a name when you touch the code, never in a sweep.

- **A manipulator changes state** (it writes a row, sends a request, spends a token, or changes its receiver or an
  argument), and its name is a verb: `SaveSession`, `DeleteSessions`, `Grant`.
- **A builder only reads or computes, and its name is a noun**, with `With`, `As` or `Of` where that reads better:
  `store.Session(ctx, hash)`, `accounts.OutcomeOf`, `Config.WithDefaults`. **A verb on a pure function is a bug in the
  name**: a `ClearCookie()` that only returns a `Set-Cookie` string is `ExpiredSessionCookie()`, and the caller sends it.
  A read port is `Session(ctx, hash)`, not `FindSession`.
- **A builder that returns a boolean is an adjective**: `Session.Linked()`, `Providers.Off()`, never `IsLinked` or
  `HasProvider`.
- **A manipulator returns no answer about what it did.** Ask with an adjective, then act: `if
  session.Extendable(now, lifetime)`, then save `session.Extended(now, lifetime)`. Never `ExtendIfDue(...) bool`, which
  acts and answers.
- **Prefer immutable values**: a builder returns a changed copy and leaves its receiver as it was. A method that sets a
  field on a domain value is the last resort.
- **A builder that returns an error is still a noun**: `Session.ExpiryError(now)`.
- **The exceptions are imposed from outside**: `Validate() error`, which `cpconfigs` calls by name; a generated Connect
  handler's method, which carries its RPC's name (`GetMe`); and Go's `New…` constructors.

## Every id is a type of its own

**An id is never a bare `uuid.UUID`, `string` or `[]byte` in a signature.** Each kind of id is a named type beside the
entity it names (`accounts.AccountID`, `accounts.TokenHash`). Passing a session's hash where an account is asked for then
does not compile. With bare types, `DeleteSessions(ctx, account)` and `DeleteSession(ctx, tokenHash)` differ by one
letter, and nothing checks which one a caller meant.

- **Convert only at the edge of the process**: a store to the driver's type and back, a handler to the wire's type. The
  id type has no `Scan` or `Value` of its own.
- **Never unwrap an id to hand it on**: that throws away what the type was for. An id that crosses modules is declared
  where it crosses: `cpsession.AccountID` sits with the click token, which auth mints and planet reads, and
  `accounts.AccountID` is an alias of it.
- **A new id starts as a type.** Adding the type later means changing every signature it already flows through.

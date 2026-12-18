# Claude as a connector

**Claude reaches the admin services as a claude.ai custom connector.** The operator adds
`https://api.clickplanet.lol/mcp` once (claude.ai, Settings, Connectors), signs in on the admin page and clicks Allow.
It then works in claude.ai, the iPhone app and Claude Code. There is no key to paste and no script, and the tokens renew
themselves.

The `mcp` module serves the tools, and auth serves the OAuth flow and the tokens. **Both are plain handlers of the admin
listener, outside the gate's middlewares** (`props.AdminHTTP`): Caddy sends `/mcp`, `/oauth/*` and
`/.well-known/oauth-*` there with no CORS.

## The tools

- **The tools are the admin services, read from their protos.** `make proto` writes `generated/descriptors/admin.binpb`,
  every `admin.proto` with its comments, and the module embeds it. Each method is a tool,
  `<context>_<method in snake case>`: its comment is the description, its request the input schema, and
  `NO_SIDE_EFFECTS` makes it read-only. **A new admin method is a new tool after `make proto`, with no code here.** So
  every admin rpc keeps a comment (see [the shared protobuf contract](../../../docs/proto.md)). `tools_test.go` fails on
  a method with none, and on an embedded set that does not match the generated code.
- **Some methods are hidden** (`tools.Hidden`):
  - the admin page's own sign-in and connection calls, which the gate refuses a token anyway;
  - the shop’s commerce report, journey funnel and manual financial entries, which require the operator’s backoffice session,
  - reads too big for a tool's answer: `GetReplay`, `GetLedger` (a 24-hour poll of it once pushed the box into swap) and
    `GetTerritories`; and bytes a text answer cannot show: arbitration's `GetCallPicture`;
  - the [evaluation inbox and comparisons](evaluations.md). The backoffice records reviews and only the
    private console can buy a comparison. `GetOpinion` can read advice on an open moderation case.
  - what only a job calls over ssh: the clips job's writes, a video's upload, a public post (`SchedulePost`) and a
    teaser's post (`PostTeaser`).
- **A new `auth.v1.AdminService` method is a choice.** The gate refuses a token every auth admin call but the reads in
  `appReads` (`internal/auth/admin_gate.go`), and `tools_test.go` fails on any other auth tool.
- **The server does not decide what Claude may do without asking.** `readOnlyHint` is a hint: the operator sets the
  writes to "Needs approval" on claude.ai, and Claude Code asks for each tool not on its allow list.

## A call

- **A call goes through the gate like the page's**: `tools/call` posts the arguments as protojson to the admin listener
  with the app's token. **What Claude does is kept apart from what the operator does**: the gate hands the app's name to
  the module (`cpctx.Operator`), and the moderation history keeps it with each mute, removal and rename.
- **A refusal is the tool's result with `isError`**, so Claude reads it and tries again. Only an unknown tool is a
  JSON-RPC error.
- **A call has 5 minutes**: a reconciliation walks every account. A revert answers at once and runs in the background.
- **MCP over Streamable HTTP, answered with plain JSON.** No session id and no stream from the server (`GET` is a 405).
  The handshake carries `tools.Instructions`, what Claude reads before any tool: dry runs first, account ids over scopes,
  the formats.
- **Every MCP request needs a live token.** None is a 401 with `WWW-Authenticate`, which starts the flow; a lapsed one is
  a 401 with `invalid_token`, which sends Claude to refresh; an account no longer an operator is a 403.

## The gate and a bearer token

- **A call with `Authorization: Bearer` is judged by the token alone**, from any origin and with no cookie read. A browser
  never sends a bearer token on its own, so the origin check, which keeps other pages from riding the cookie, has
  nothing to keep out.
- **A token never makes the page's own calls**: the sign-in, `WhoAmI`, `DescribeConnection` and `ApproveConnection` are
  refused before auth is asked. So a connected app can never let another app in.
- **The operator flag is read on every call**, so unsetting it ends every connection of the account at once.

## The OAuth 2.1 server

- **Any app may register, but only for a redirect in `auth.connector.redirectUris`** (Claude's two callbacks unless set).
  So a code only ever goes to Claude, whoever clicks Allow. **Claude Code's own OAuth (a localhost callback) is refused on
  purpose**: any local program could then receive a code. Every client is public, and PKCE (S256) is required.
- **A client or a redirect this server did not register gets a 400 page, never a redirect.**
- **The consent page is the backoffice's `/connect`** (see its [How it reaches the API](../../backoffice/docs/api.md)).
  `audit_approve_connection` logs every approval at Warn.
- **A refresh token is good once**: each trade spends it and answers a new pair of the same connection, so a connection
  used once a season never lapses. **A spent refresh token traded again ends its whole connection**
  (`admintokens.ErrReused`): somebody holds a copy, so every token of the connection lapses and the operator connects
  again. The trade reads every token of the connection `FOR UPDATE` in one transaction, so two trades of one token never
  both win. A client that retries a refresh it already won ends its own connection too.
- **Nothing of the flow is stored but the tokens** (`auth.admin_tokens`, each as its SHA-256). A client id, a request and
  a code are each sealed with AES-256-GCM under a key of its own derived from `auth.secret`, so a sealed client never
  opens as a code. Nothing is pruned: a lapsed row is refused anyway, and one operator makes a few dozen rows a day.

## Ending a connection

1. Take the account's operator flag away: every connection ends at once, and the backoffice session too.
2. Or delete the connection's rows of `auth.admin_tokens` (`deploy/vps/README.md`, "Connect Claude").

The page has no list of connections.

## Configuration

- **`auth.connector.issuer` must be an origin** (the API's, from `API_DOMAIN` in production), or the boot is refused. The
  connector needs `auth.admin.origin`, where the operator lets the app in.
- **`mcp.url`'s origin must be `auth.connector.issuer`**: the metadata names the issuer as the server. The boot does not
  check it. The `mcp` module needs the admin and internal listeners, or the boot is refused.

## Known risk: Cloudflare is in front

Claude calls from Anthropic's servers. A bot rule or a challenge on `api.clickplanet.lol` answers it a page instead of
JSON. If adding the connector fails before a sign-in page shows, look in Security, Events, and skip the rule for `/mcp`,
`/oauth/*` and `/.well-known/*`.

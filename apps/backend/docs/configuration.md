# Configuration

The config is a YAML file, and the environment overrides it, with `.` as the nesting delimiter
(`database.password=...`). `cmd/api/example.yaml` is the full schema for a local run, and `deploy/vps/backend.yaml` is
production's. Each block's fields and defaults are in the module's `Config`.

## How it loads

- **`shared/cpconfigs` owns loading**, as `cpbootstrap` owns running. The binary asks for the config it wants, never
  for the flag, the parser or the order of file and environment. `FromFlag()` reads `-config`. `FromFile(path)` is
  behind the `testing` tag: only tests need it. **An empty path is not an error**: the environment alone can carry a
  whole config.
- **A string can be an anchor**: `secret: env://SESSION_SECRET` reads that variable at load. So a config file in git
  names where each secret comes from, at the place it is used, with no table elsewhere. Production's env files are
  written from these anchors (see the [VPS runbook](../../../deploy/vps/README.md#secrets)). A new scheme is a new
  `SecretResolver` in `cpconfigs`, and no change to any config struct.
- **An anchored variable that is not set fails the load**, naming the field and the variable. A variable set to the
  empty string is a value: the block's own `Validate` decides. So `SESSION_SECRET` missing is a fault, and
  `SESSION_SECRET=` is a setting the block refuses on its own terms.

## How a setting is checked

- **A block that implements `Validate() error` checks itself**, and the load fails with its sentence wrapped in
  `cpconfigs.ErrValidation`. A bad setting is refused out loud, never turned into a zero value nobody reports.
- **Each module's block validates its own fields, and `cmd/api` only fans out** with `errors.Join`. So a new bound is
  added in the module that owns it, and a broken file reports every fault at once, not one per restart.
- **No struct-tag validation**, and so no validator dependency: the hook is enough.

## Rules for a new setting

- **Each module owns its config struct**, and `cmd/api`'s `Config` is every module's plus `httpServer`. Planet's keys
  stay at the top of the file (`koanf:",squash"`), so the file and every environment variable of `deploy/` stayed the
  same when planet became a module.
- **Every module that stores something has its own database block and pool.** See
  [Durability](durability.md#each-module-owns-its-schema).
- **Every `redis` block names the same Redis**, or a module publishes where nobody listens.
  `TestEveryModuleOfProductionTalksToTheSameRedis` pins it for production.
- **A secret is an `env://` anchor, never a literal.** A value that is in every link a client gets (a bucket's key id,
  an OAuth client id, an email account id) is not a secret and is written as it is.
- **A game rule is never a key here.** Planet's, the antibot's, the boxes', the bonuses' and the quizzes' bounds are rule
  sets in postgres, edited from the backoffice (see [Rules](rules.md) and
  [The antibot's rules](antibot-rules.md)). The YAML holds the machine only. A rule left in the antibot's block is read
  by nothing, and `TestEveryAntibotKeyIsOneTheConfigReads` refuses it.
- **A feature that needs an outside service can be left off**, and the server still boots: the shop with no Stripe
  key, publishing with no Zernio key, a judge with no Anthropic key, a bucket's feature with its switch off. **A feature
  turned on with a part missing refuses the boot.**

## Settings whose bound is not obvious

- **`httpServer.consoleBindAddress` and `internalBindAddress` must be loopback.** The console has no authentication,
  so loopback is its whole protection. Any other address refuses the boot.
- **`httpServer.allowedOrigin` is one exact origin**, never `*`. The public router answers CORS with
  `Access-Control-Allow-Credentials: true` so the `cp_sid` cookie travels, and a browser drops a credentialed answer
  that allows every origin: a wrong value would only show as every mint starting a new guest.
- **`httpServer.streamHeartbeat` (30 s) stays well under the proxy's idle cut.** Cloudflare answers 524 at ~125 s, and
  kills a stream that never speaks.
- **`httpServer.startupTimeout` is 1 minute, not 5 seconds.** It covers every module's build, the loads included. The
  first boot after a stop reads its pages back from swap and disk, and a 5-second deadline failed four boots in three
  days of October 2026.
- **`ledger.retention` is at least 24.5 hours**, or the boot is refused. This keeps the full day and its partial
  step within reach of a scope revert (see [A revert erases the takes it forgot](revert-erasure.md)).
- **`auth.turnstile.hostnames` empty refuses the boot**, rather than accept any token. Production's never lists
  `localhost`.
- **`auth.secret` is required while `auth.enabled`**, as 32 bytes of hex. An empty or malformed one refuses the boot,
  never gets invented. It is the only signing key: planet asks auth for the public half over the internal listener.
- **`auth.deletion.grace` (30 days) is named by the privacy policy.** A change of it is a change of the policy.
- **`player.tagSalt` may be empty**: it only hashes an address in memory, and the boot draws one. Production reads it
  from `CHAT_TAG_SALT`, the chat's old variable.
- **`flags.paidReview` is set by `main` from the shop, never in the YAML.**

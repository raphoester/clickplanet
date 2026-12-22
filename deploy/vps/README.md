# Production: one droplet and Cloudflare

The API, postgres, Redis, Caddy and Country Clicker's API run on one DigitalOcean droplet with Docker Compose. The
pages are Cloudflare Workers. Cloudflare is in front of everything. The deploy files beside this README
(`docker-compose.yaml`, `bootstrap.sh`, `render-env.sh`, `caddy/`, `backend.yaml`, `env.public`) and
`.github/workflows/deploy-backend.yml` say what runs and how. This page holds what they do not say.

## Holding backend deployments

For a coordinated release, run `touch "$HOME/.clickplanet-deploy-hold"` as the VPS deploy user before pushing.
Both backend workflows check it once when reading the running revision. A held run warns, checks migrations and
publishes images, including `latest`, but skips the entire VPS deploy job, including env uploads. It does not stop a
run that already passed the check or pause Cloudflare Workers. A failed check blocks deployment.

To resume, remove your hold with `rm "$HOME/.clickplanet-deploy-hold"`. Only new runs see that change. To ship a
skipped update, use **Run workflow** on `main` for each affected backend, one at a time.

## Why this setup

- **One droplet, no managed services.** The old stack cost ~$50 a month, and the managed Redis, load balancer and
  registry were most of it. The app needs none of them. Compose and a Caddyfile move to any Linux box.
- **DigitalOcean, not Hetzner.** Hetzner gives more for less, but it has no managed Postgres, Redis or registry. The next
  project may need one, and DigitalOcean has them. The difference is about $3 a month.
- **GHCR holds the images.** It adds no account, vendor or bill, and the push uses the built-in `GITHUB_TOKEN`. The
  packages are public, so the box pulls with no credentials.
- **CI builds both images, the box only pulls.** Caddy with the Cloudflare DNS plugin takes minutes of CPU to link, and
  enough memory to kill a small box in the middle of a deploy.
- **The origin is hidden.** Caddy gets its certificate by DNS-01 (a TXT record through the Cloudflare API), so port 80
  never has to answer the internet. The `api` record is proxied, and the box takes 80/443 from Cloudflare's ranges
  alone.
- **No Prometheus.** It holds 80–150 MB, and the job is to compare two samples a day apart. `cp-metrics-poller` appends
  the series to a volume. If you need `histogram_quantile` or a reset-aware `rate()`, delete the poller and run a real
  Prometheus. Do not extend the poller.
- **A deploy waits up to 8 minutes for the clashes in `locking`, `locked` or `playing`.** A restart ends every running
  match and so cancels its clash. The wait fails open: when postgres cannot answer, the deploy goes at once.

## Traps

- **Docker's userland proxy must stay off.** With it on, a connection that lands in the gap between `docker-proxy`
  and the NAT rule stays on `docker-proxy` for its life. Caddy then sees `172.18.0.1`, which is not a Cloudflare range,
  and ignores `Cf-Connecting-Ip`. Cloudflare shares its connections between visitors for hours: on 2026-09-14 one of
  them carried 78% of the clicks under one address and hid a bot in the crowd. `bootstrap.sh` sets
  `"userland-proxy": false`. Check: `docker info | grep EnableUserlandProxy`.
- **A published port skips ufw.** Docker forwards it before ufw sees the packet. So `bootstrap.sh` also filters 80/443
  in a `clickplanet-origin` chain jumped to from `DOCKER-USER` (in `/etc/ufw/after.rules`), and postgres is published
  on `127.0.0.1` only. Check from a non-Cloudflare address: `nc -z -w 5 <box ip> 443` must say nothing is open.
- **Caddy listens with plain TCP** (`net.mptcp.enabled=0`): Cloudflare connects with TCP, so MPTCP only adds kernel
  code to attack.
- **Compose mounts the `caddy/` directory, not the Caddyfile.** A single-file mount keeps the old inode after
  `git pull`. And `up -d` does not recreate Caddy for a Caddyfile change, so the deploy runs `caddy reload`. On
  2026-09-16 a CORS fix stayed out of production until a manual `--force-recreate`.
- **A deploy starts `cp-backend` once.** A second recreate killed the first boot while it migrated, left
  `schema_migrations` dirty, and the backend looped on restart.
- **An `env://` that names no secret refuses the boot, and the deploy does not check the boot.** Set the secret before
  you merge the config that names it, or the backend restarts in a loop.
- **Never change `POSTGRES_PASSWORD`.** Postgres reads it only when `pg_data` is empty, so a new value locks the API
  out. `REDIS_PASSWORD` can change: Redis reads it at each start.
- **A deploy that changes postgres's `max_connections` recreates postgres.** Every module's writes fail for a few
  seconds. Do it at a quiet time.
- **The SSL/TLS mode is Full (strict).** Flexible talks HTTP to the origin, Caddy redirects to HTTPS, and the page
  loops.
- **A silent stream dies at ~125 s** behind Cloudflare (524). `httpServer.streamHeartbeat` keeps each one talking.
- **The live streams pass Caddy unbuffered, and must stay so.** connect-go flushes after each `Send`. A stream has no
  Content-Length, so `reverse_proxy` flushes each write at once without `flush_interval`. `encode`'s default types skip
  `application/connect+proto`, so it never holds a tick. Measured with Caddy 2.11, 300 streams at 30 Hz: Chrome read
  each tick on its own, with no bursts. The gaps were the same with or without `encode`, and with or without
  `flush_interval -1`. So never add `application/connect+proto` to an `encode` match, and never add
  `buffer_responses` or a positive `flush_interval` to a block that carries streams.
- **Caddy keeps only 32 idle connections to the backend.** In a burst of unary calls, it opens and closes the rest. At
  1,500 calls a second it opened about 150 connections a second. A pool of 1,024, or h2c to the backend, cut that to
  almost none but did not change the round trip. So the default stays.
- **The backend image is amd64 only.** On an ARM droplet it does not run, and `bootstrap.sh` refuses `aarch64`.
- **A droplet has no swap.** A spike (apt, Docker unpacking layers) is then an OOM kill, and the killer picks the
  biggest process: the API with the game. `bootstrap.sh` adds 2 GB of swap at `vm.swappiness=10`, as a buffer only.
- **Limit the backend to one page of swap.** Paging the Go heap back in during garbage collection stalled inputs
  for 190 to 430 ms. Docker's `memswap_limit` includes the 2800 MiB of RAM. With equal limits on this host,
  the kernel initially sets zero swap but systemd records `MemorySwapMax=infinity`. A manager reload can then
  remove the cap. Adding 4096 bytes makes both keep the same limit. Check the running container with
  `systemctl show "docker-$(docker inspect -f '{{.Id}}' cp-backend).scope" -p MemorySwapMax` and
  `cat "/sys/fs/cgroup/system.slice/docker-$(docker inspect -f '{{.Id}}' cp-backend).scope/memory.swap.max"`.
  Both should report 4096. Inside the limit, `GOMEMLIMIT=2200MiB` makes the GC work harder before the hard limit kills the
  container, and `GOGC=50` lets the heap grow 1.5 times its live size between cycles, not 2 times. The cost is about
  twice the GC cycles (measured: 8 to 16 cycles in 30 s, 1,371 to about 1,070 MB from the OS, about 12% more CPU,
  no slower input calls). The backend normally uses 500 to 1,300 MiB. A live heap that nears 2.8 GB is an OOM kill of
  the backend alone: find what holds it (a read that loads a whole table) before you raise the limit.

## Secrets

**The repository's Actions secrets are the only copy.** The box used to be: `.env` edited over SSH, nobody else knew
what was set, and a rebuild started from nothing. Now every deploy runs `render-env.sh`, which writes the box's env
files from the secrets and `env.public`.

- **One env file per reader** (`.env` for compose, `.env.caddy`, `.env.backend`, `.env.countryclicker`). `env_file` is
  all or nothing, and one shared file would give the TLS proxy the key that mints click sessions.
- **Each file is derived from the config that reads it** (`env://NAME` in a YAML, `{env.NAME}` in the Caddyfile,
  `${NAME}` in compose). So a new secret is two steps: create it in the repository's Actions secrets, and name it in the
  one config line that uses it. Nothing else learns about it.
- **A secret cannot be read back.** Keep a copy in a password manager. The deploy also keeps the outgoing files as
  `.env.previous` on the box. `.env.example` says what each secret is for, with no value.
- **`VPS_HOST`, `VPS_USER` and `VPS_SSH_KEY` reach no file on the box**: a container breakout would get the machine.
- **To set one without showing it:**

  ```bash
  read -rsp 'Value: ' s && echo && printf '%s' "$s" | gh secret set NAME --repo raphoester/clickplanet && unset s
  ```

  A secret-only change takes effect at the next deploy. Run the *deploy backend* workflow by hand.

## A new box

1. **Make the Cloudflare API token** (My Profile → API Tokens → Create Custom Token). Two permissions: Zone / DNS /
   Edit and Zone / Zone / Read. Without Zone Read the DNS plugin cannot find the zone, and the issue fails with an
   unclear error. Scope it to the game's zones alone (`clickplanet.lol`, `countryclicker.com`, `countryclicker.lol`).
   Give it no expiry: a token that expires turns a renewal 60 days later into an outage. An IP filter, if any, names
   the droplet's address, not your laptop's.
2. **DNS**: `api` is an A record to the droplet, **proxied**. A grey record sends visitors straight to the box, where
   ufw refuses them, and publishes its address. `@` and `www` are the custom domains of the Worker `clickplanet`.
3. **The droplet**: Basic, Regular Intel/AMD, 4 GB (1 GB stopped holding the load), Ubuntu LTS, your SSH key.
4. **Run** `./deploy/vps/bootstrap.sh --host <ip> --api-domain api.clickplanet.lol --frontend-origin
   https://clickplanet.lol --cf-token '<token>'` from your laptop. It is idempotent: run it again after a failure. It
   makes the CI key pair (`~/.ssh/clickplanet_ci`), generates `SESSION_SECRET`, `POSTGRES_PASSWORD`, `REDIS_PASSWORD`
   and `CHAT_TAG_SALT`, and prints the `gh secret set` commands. Run them before the first deploy, then set every other
   secret `.env.example` lists.
5. **After the first build, make both GHCR packages public** (`clickplanet-backend` and `clickplanet-caddy`, in the
   package's settings). A new package is private even in a public repository. Link each to the repository.
6. **Check**: `curl -sS 'https://api.clickplanet.lol/planet.v1.ClickService/MapDensity?connect=v1&encoding=json&message=%7B%7D'`.
   No certificate after a few minutes: read `docker compose logs caddy | grep -i -e acme -e cloudflare`. An
   `unauthorized` or zone-lookup error is a missing token permission.

### The game's Worker

Workers Builds deploys the Worker `clickplanet` on a push. Its settings live in the dashboard: root `apps/frontend`,
build `npm ci && npm run build`, deploy `npx wrangler deploy`, and the build variables `VITE_API_BASE_URL`
(`https://api.clickplanet.lol`), `VITE_TURNSTILE_SITEKEY` and `VITE_KLIPY_KEY` (the chat's GIFs, ads off for the key;
public, since the page shows it).

## Turnstile and the click session

- **The widget**: "clickplanet click session", Managed mode, hostnames `clickplanet.lol` and `www.clickplanet.lol`.
  Make one with *Add widget manually*. *Configure with Spin* rewrites the integration the repo already has. Its sitekey
  is public and goes in the Worker's build. Its secret is `TURNSTILE_SECRET`.
- **Never add `localhost` to the production widget.** It would admit a token minted on a page an attacker runs
  locally. Make a second widget for development.
- **Check a Turnstile secret** without a browser: post it to
  `https://challenges.cloudflare.com/turnstile/v0/siteverify` with `response=dummy`. `invalid-input-response` means the
  secret is good. `invalid-input-secret` means it is not.
- **`SESSION_SECRET` is an Ed25519 seed**: 32 bytes as 64 hex characters (`openssl rand -hex 32`). It is the one key:
  planet asks auth for the public half at boot. Rotating it is cheap: every client mints again on its next click.
- **When clicks fail with 401**:
  - Every click: the Worker was built with no sitekey.
  - Every click, in the browser only: the Caddyfile lost `X-Session-Token` in `Access-Control-Allow-Headers`, so the
    preflight fails before the API sees the click.
  - Some players: an ad blocker blocks `challenges.cloudflare.com`. Nothing to do on the server.
  - `CreateSession` answers 403: the API log names the check. Usually the hostnames.

## Sign-in

- **Google and Discord**: each OAuth client registers the redirect URI `https://clickplanet.lol/auth/callback`
  exactly. Google's scopes are `openid email`, Discord's `identify email`. The client id goes in `backend.yaml`, the
  secret in the Actions secrets.
- **The admin page has its own Google client**, "ClickPlanet admin", in the same Google Cloud project, with the redirect
  URI `https://backoffice.clickplanet.lol/auth/callback`. Its secret is `ADMIN_GOOGLE_CLIENT_SECRET`.
- **Email codes go through Cloudflare Email Sending**, so there is no SMTP server. It needs the Workers Paid plan. The
  domain is onboarded with `npx wrangler email sending enable clickplanet.lol`. `CLOUDFLARE_EMAIL_TOKEN` has Email
  Sending: Edit and nothing else. It is not the Caddy token, which edits DNS.

## Discord pings

What the backend does is in [Discord pings](../../apps/backend/docs/alerts.md). What Discord must hold:

- **The bot is the sign-in's own application** (client id `1549822806420885616`). There is no second application and
  no second redirect URI.
- **The bot's settings**: no install link (the portal refuses a private bot that has one), Public Bot off, Requires
  OAuth2 Code Grant off, every privileged intent off. The bot only calls the API and never connects to the gateway.
- **Its six permissions**: Manage Roles (a role per flag), Manage Nicknames (the game's username in the server),
  Create Instant Invite (Discord needs it to add a player), View Channels, Send Messages, and Mention @everyone, @here
  and All Roles (without it a battle pings nobody). Add it with the OAuth2 URL Generator, scope **bot** only.
- **Keep the bot's role above every role players get.** The roles it makes go below its own, and it renames only
  members below it. Nobody can rename the server's owner.
- **Lock the nicknames**: `@everyone` has Change Nickname off, so a name in the server is the name in the game.
- **`#alerts` and `#battles`**: `@everyone` cannot send, the bot's role can.
- **The staff's channel is private and made by hand.** The bot has no Manage Channels. Its id is
  `alerts.discord.staffChannelId`. Empty, the warnings wait in Redis.
- **Quote the ids in `backend.yaml`.** They are long numbers, and YAML would read them as numbers.
- **`Missing Permissions` (50013)** in the log is a missing permission, a role above the bot's, or the owner.

## Web push

**Make the VAPID key once.** Each browser subscribed with the public key, so a new key unsubscribes every browser.

1. `npx --yes web-push@3.6.7 generate-vapid-keys --json` on your laptop. Keep only `privateKey`: the server derives the
   public key.
2. Store it as `PUSH_VAPID_PRIVATE_KEY`, then name it in `alerts.push.vapidPrivateKey`.
3. Check: `alerts.v1.AlertsService/GetPushOffer` answers `offered: true` and that public key.

## Watching the box

- **Logs go to journald on the host**, because a recreated container takes its `json-file` log with it.
  `journalctl CONTAINER_TAG=cp-backend` reads across deploys. `docker compose logs backend` shows the current container
  only. The journal must be persistent: `/var/log/journal` must exist.
- **The metrics** are on `localhost:8080/metrics` inside the backend:
  `docker compose exec backend wget -qO- localhost:8080/metrics`.

### cp-metrics-poller

It appends the metrics the API cannot keep across a deploy to the `metrics_history` volume, one file per UTC day
(`/history/metrics-<day>.prom`, and `metrics-countryclicker-<day>.prom`), and deletes them after
`POLL_RETENTION_DAYS`. **Each value is cumulative since the API started, so subtract two blocks of one run.** A block
lower than the one above is a restart.

### The access log

Caddy writes every request as a JSON line to `/var/log/caddy/access.log` on the `caddy_logs` volume. It holds personal
data (addresses, user agents, countries), so **14 days is a policy** (`roll_keep_for` in the Caddyfile). Nothing backs
it up. `X-Session-Token`, `Cookie` and `Authorization` are written as `REDACTED`. To read it, copy it out on the box,
and delete the copy when you are done:

```bash
docker compose exec -T caddy sh -c 'zcat /var/log/caddy/*.gz 2>/dev/null; cat /var/log/caddy/access.log' > /tmp/access.jsonl
```

### The antibot

How to read a ban line and its metrics is in [Anti-bot](../../apps/backend/docs/antibot.md). Two rules for the
operator:

- **Widen a bound in observe mode first** (`bans.enforce` false in the set). Before you loosen one, fight a tile war
  yourself and check that your own numbers sit clearly outside the new bound.
- **Lift a ban with `UnbanPlayer`, never with SQL.** Planet refuses from its own table, which the antibot's commands
  keep. A hand edit of `antibot.bans` reaches planet only at the next boot.

## Postgres

Every module keeps its tables in a schema of its own on the one postgres (`pg_data`). Country Clicker has its own
database there. A psql shell: `docker compose exec postgres psql -U clickplanet`. From your laptop, tunnel with
`ssh -N -L 5432:127.0.0.1:5432 deploy@<box ip>` and write `127.0.0.1`, not `localhost`: only IPv4 is published, and
`localhost` can resolve to `::1`.

**Nothing is backed up yet.** A copy by hand, one schema at a time:

```bash
docker compose exec postgres pg_dump -U clickplanet -n planet clickplanet > planet-$(date +%F).sql
```

DigitalOcean's droplet backups (+20% of the droplet's price) would cover the whole disk.

**A box set up before 2026-09-15** may still hold the `vps_tile_state` volume, which nothing reads, and a nightly cron
that tars it. Its `chat.log.imported` holds personal data. As `deploy`:
`crontab -l | grep -v 'vps_tile_state\|tiles-\*' | crontab -`, `docker volume rm vps_tile_state`,
`rm -f ~/backups/tiles-*.tar.gz`.

## Redis: the events between modules

Only the backend reaches it, over the compose network. **`noeviction`**: a full Redis refuses new events rather than
drop ones nobody read.

- **A subscriber renamed or removed in a release leaves its consumer group behind**, and that group holds its stream at
  `redis.maxLen`. Once the release is out:
  `docker compose exec redis redis-cli XGROUP DESTROY events:<type> <old subscriber>`.
- **The dead letters are read by hand**: `docker compose exec redis redis-cli XRANGE events:dead - +`. No alert watches
  `events_dead_total` yet.

## Operator tools

**The console listener** serves every `AdminService` on `127.0.0.1:8081` inside the container, with no session.
Loopback is its whole protection, so it is not behind Caddy. Every call is a JSON POST:

```bash
docker compose exec -T backend wget -qO- --header 'Content-Type: application/json' --post-data '{}' http://127.0.0.1:8081/<package>.v1.AdminService/<Method>
```

Scripts and jobs use it: the clips job's `fetch` sends `GetReplay` this way over SSH. A person uses the backoffice or
Claude's connector, which reach the same services on the admin listener, behind the admin gate. Each call and its rules
are in [Operator tools](../../apps/backend/docs/admin.md). The admin session is in
[Operators](../../apps/backend/docs/auth.md#operators).

### Connect Claude

The setup is in [Claude as a connector](../../apps/backend/docs/connector.md). To cut every connection of an account at
once, take its operator flag away, or delete its tokens:
`DELETE FROM auth.admin_tokens WHERE account_id = '<account_id>'`.

### Make an account an operator

Sign in on clickplanet.lol with the Google account you will use on the admin page. Then, by account id and never by
name (a name can change hands):

```bash
docker compose exec postgres psql -U clickplanet -c "SELECT account_id, name FROM player.profiles WHERE name = 'YourUsername'"
docker compose exec postgres psql -U clickplanet -c "UPDATE auth.accounts SET operator = true WHERE id = '<account_id>'"
```

`operator = false` takes it back and ends any admin session at once.

### Delete an account at once

The privacy policy promises it when a player emails from the address the account signed in with. Check that the player
asked first (`deletion_requested_at` is set; if not, ask them to press Delete account), then move the mark past the
30 days. The hourly purge deletes it everywhere, as on day 30:

```bash
docker compose exec postgres psql -U clickplanet -c \
  "SELECT account_id, provider, deletion_requested_at FROM auth.identities
   JOIN auth.accounts ON accounts.id = identities.account_id WHERE lower(email) = lower('player@example.com')"
docker compose exec postgres psql -U clickplanet -c \
  "UPDATE auth.accounts SET deletion_requested_at = now() - interval '31 days'
   WHERE id = '<account_id>' AND deletion_requested_at IS NOT NULL"
```

## The media bucket

**One R2 bucket, `clickplanet-media`, holds every module's files**, with one key: the notes' photos and videos at its
root, and the clip videos, the teasers' backgrounds, the flags' pictures, the ledger's archive and the season replays
under their own prefixes. R2 is free up to 10 GB, has no download fee, and is on the account that serves the site. Any
S3 bucket works: change `endpoint` and `region`.

### Photos and videos on a note

1. The bucket's CORS lets the pages upload. Without it the browser blocks every upload:

   ```bash
   printf '%s' '{"rules":[{"allowed":{"origins":["https://clickplanet.lol","https://backoffice.clickplanet.lol"],"methods":["PUT"],"headers":["content-type"]},"maxAgeSeconds":3600}]}' > /tmp/cors.json && npx wrangler r2 bucket cors set clickplanet-media --file /tmp/cors.json
   ```

2. An **Object Read & Write** token for that bucket alone (R2 → Manage API tokens). Its secret is
   `MEDIA_BUCKET_SECRET`. Its key id is in every signed link, so it is not a secret: it goes in every
   `bucket.accessKeyId` of `backend.yaml`. A new token changes them all.

- **The backoffice loads each file straight from the bucket**, so its Content-Security-Policy names the bucket's host.
  Another bucket is a change there too.
- **The request fees are the one cost the app cannot cap.** R2 has no spending limit. `maxStoredBytes` (9 GiB) keeps
  storage under the free 10 GB, but writes past a million a month are paid. Watch the bucket's operations if the bill
  moves.
- **Turn attachments off only once no note carries a file**: with no bucket, `ListNotes` fails on a note that does.
- **This was tested on an S3 server, not on R2.** If every upload answers 403, compare `region` and the key with the
  token.
- **The privacy page says Cloudflare stores these files.** Another provider changes that line.
- **Not done**: a lifecycle rule that deletes what is under `flags/uploads/` a day after it is written. An upload never
  submitted stays there.

### Battle teasers

Players load the teasers' backgrounds and the sold flags' pictures by plain URL on `https://media.clickplanet.lol`.
Every other prefix stays private, read only through links the backend signs.

1. **A WAF custom rule on the `clickplanet.lol` zone, made before the domain**, so the bucket is never public for a
   minute: block
   `(lower(http.host) eq "media.clickplanet.lol" and (not (starts_with(http.request.uri.path, "/promo/") or starts_with(http.request.uri.path, "/flags/pictures/")) or not http.request.method in {"GET" "HEAD"}))`.
2. **Connect `media.clickplanet.lol` to the bucket** (Settings → Custom Domains). **Leave the `r2.dev` URL off**: the
   zone's rules do not apply to it, so it would serve every file.
3. **A cache rule**: edge and browser TTL of a year. A file's name never changes, so a removed one may still be served
   from the cache.

Check: `curl -sI https://media.clickplanet.lol/promo/does-not-exist` answers 404 (it reached the bucket), and
`.../anything-else` and `.../clips/videos/x` answer 403.

### Sold flags' pictures

**A response header transform rule on the zone sets `Access-Control-Allow-Origin: *`** for
`media.clickplanet.lol` under `/flags/pictures/`. The globe draws each picture into a WebGL texture, which needs CORS,
and the cache keeps one copy whatever page asks: so the header must come from the zone, on every answer. Check:
`curl -sI https://media.clickplanet.lol/flags/pictures/does-not-exist.png` answers 404 with that header, and
`.../flags/uploads/x` answers 403.

## Answering notes by email

The operator answers a note from the backoffice, and the player's reply comes back to it (see
[Support](../../apps/backend/docs/support.md#answering-a-note)). A mail no note keeps goes to the operator's mailbox.

1. **Sending** uses Email Sending from `support@clickplanet.lol` with `CLOUDFLARE_EMAIL_TOKEN`. The domain is onboarded,
   so any sender on it works.
2. **The Worker's secret**, the same on both sides, drawn here and shown nowhere:

   ```bash
   s=$(openssl rand -hex 32) && printf '%s' "$s" | gh secret set MAILROOM_SECRET --repo raphoester/clickplanet && (cd apps/mailroom && printf '%s' "$s" | npx wrangler@4 secret put MAILROOM_SECRET) && unset s
   ```

3. **The operator's mailbox** is a verified destination address of Email Routing, kept as the Worker's secret
   `OPERATOR_ADDRESS` so the public repository does not show it (`npx wrangler@4 secret put OPERATOR_ADDRESS` in
   `apps/mailroom`). Unverified, the forward fails and the sender retries until it gives up.
4. **The Worker**: `make deploy` in `apps/mailroom` ([The mailroom](../../apps/mailroom/docs/mailroom.md)).
5. **Email Routing on `clickplanet.lol`**: Subaddressing on (so `support+<note id>@` reaches `support@`'s rule), and the
   rules `support@clickplanet.lol` and `news@clickplanet.lol` → Send to a Worker → `clickplanet-mailroom`. An address
   with no rule is refused at once, and the sender does not retry.

**The order**: the secrets, the Worker, then the backend and the rules. A reply that comes before the backend can take
it is retried by the sender. The Worker goes before a backend that answers a stray mail 200, since an older Worker takes
any 2xx as done.

## The shop

**Live Shekels.** Standard Checkout uses one EUR quote per top-up. Stripe Tax is included in the quoted
price (`shop.wallet.taxCode: txcd_10000000`). Each top-up disables Managed Payments for that session.
Wallet mode blocks new and resumed direct checkouts for flags and cosmetics. Keep the existing Managed
Payments products, price IDs and amounts below for earlier receipts, open pages and subscriptions.

**Deploy the game client first.** If the same release changes both services, [hold the backend deployment](#holding-backend-deployments)
until the new client is available. Complete the [wallet checks](../../apps/backend/docs/wallet.md#operating-the-wallet)
and verify that recorded payment modes agree with the live key. Start one Shop writer.
Verify the [wallet catalog](../../apps/backend/docs/wallet.md#prices-and-retries) and check
the logs for `wallet recovery failed`. Every rollback image must include Shop migrations through
`20261222205034_wallet_gifts` and Progression's `20261222164253_streak_repair`.

**Local payments** are enabled here with `shop.wallet.localPayments`. Check the active payment
methods in Stripe's live configuration and read access to balance transactions. Test a localized
checkout, a refund, and a card-only retry with the previous settings. Only Stripe Checkout chooses
which eligible methods to show. To stop offering them on new orders, set the switch to false.
Retain the [original payment settings](../../apps/backend/docs/wallet.md#local-payment-methods)
on existing orders for settlement and refunds.

**Card-free top-ups** (vouchers, phone credit, E-PIN) are sold by Xsolla, behind `shop.wallet.xsolla.enabled`, off.
Its secrets are `XSOLLA_API_KEY` and `XSOLLA_WEBHOOK_SECRET`; Caddy sends `/xsolla/*` to the admin listener. The steps
are the [wallet's runbook](../../apps/backend/docs/wallet.md#runbook).

**Pause new funding** with `shop.wallet.pauseTopUps: true`. Leave the wallet enabled for spending and keep
the live key, webhook and [recovery worker](../../apps/backend/docs/wallet.md#recovery-limits) running.
Existing pages can settle. Delivery, revocations, refunds and disputes still need processing.

### Stripe settings for the wallet and earlier direct orders

1. **Managed Payments on** (Settings → Managed Payments), after a business profile that describes the game.
2. **One product per plan or cosmetic offer**, each with one price, **tax included** (Managed Payments uses the price's tax behavior):

   | product | tax code | price |
   |---|---|---|
   | Regional flag, 1 week | `txcd_10201003` (video games, streamed, not a subscription) | 4.00 EUR, one-off |
   | Regional flag, 1 month | `txcd_10201004` (video games, streamed, subscription) | 10.00 EUR, monthly |
   | Regional flag, 1 year | `txcd_10201004` | 60.00 EUR, yearly |
   | Sunwing, Polar ice, Tidal or Orbit frame for the map and profile | `txcd_10000000` | 2.99 EUR each, one-off |
   | Rivals emotes | `txcd_10000000` | 1.99 EUR, one-off |
   | Poland or Palau set with one frame, four chat emotes and a capture effect | `txcd_10000000` | 5.00 EUR each, one-off |

   In `backend.yaml`, `shop.stripe.plans` and `shop.cosmetics.offers` name the active price for each direct offer.
   Each amount must match its Stripe price. Keep past prices available for outstanding orders.
   The Void set has `walletOnly: true`, costs 125 Shekels and has no Stripe price.
3. **The terms on Stripe's page**: `https://clickplanet.lol/sale` and `https://clickplanet.lol/privacy`.
4. **A restricted key** (`STRIPE_SECRET_KEY`) needs write access to Checkout Sessions, Subscriptions and Refunds
   and read access to Invoices, Invoice Payments, Prices, Products, Payment Intents, Charges and Disputes.
   Verify that the key can retrieve a charge and list its refunds.
5. **The webhook** to `https://api.clickplanet.lol/stripe/webhook`, **API version `2026-10-28.endive`** (stripe-go's:
   an event of another version is refused), with `checkout.session.completed`,
   `checkout.session.async_payment_succeeded`, `checkout.session.async_payment_failed`, `invoice.paid`,
   `charge.refunded`, `charge.dispute.closed` and `customer.subscription.created`, `.updated` and `.deleted`. Its
   signing secret is `STRIPE_WEBHOOK_SECRET`.
6. **Check**: Stripe's "Send test event" answers 200, and journald shows `Stripe event heard`.

**Expiry reporting** uses `checkout.session.expired` on the webhook above. The checkout return feature
does not change live webhook settings. Without that event an abandoned checkout can stay pending until the buyer
checks it. The shop can verify expiry directly against the original session. A redirect or elapsed time alone
cannot establish that it expired.

**Storefront rollout.** Follow the [release gates](../../docs/storefront.md#decisions-and-release) before the
first upgrade. Reconcile and drain flag grants before migrating existing receipts. The API and game page switch
together for that upgrade. The [permanent catalog](../../apps/backend/docs/cosmetics.md) uses separate
`shop.cosmetics.offers` in the same file. Production uses a live key and `liveMode: true`. Test with a
separate database and test key. To pause new cosmetic sales set only `shop.cosmetics.enabled` to false.
Keep the live server and mode in place to deliver open orders and process refunds.

**A direct flag sale** is a Stripe coupon (percent off, duration once, redeemable until the sale's end, limited to the three
products, in test and live mode), then `shop.stripe.sale` in `backend.yaml` with the same percent. The server's clock
starts and ends it, with no deploy.

## Country Clicker

A second game on the box: the compose service `countryclicker` (`cc-backend`), in a profile so ClickPlanet's deploy
neither pulls nor starts it, its own database on the same postgres, and the Caddy site `api.countryclicker.com`.
`deploy-countryclicker-backend.yml` rolls `cc-backend` alone and never restarts postgres or ClickPlanet. See
[its deploy doc](../../apps/countryclicker-backend/docs/deploy.md).

What Cloudflare must hold:

- The zones `countryclicker.com` and `countryclicker.lol`, SSL/TLS Full (strict), in the Caddy token's zones.
- **Always Use HTTPS on both zones.** The API's CORS allows only the `https://` origins, so a page opened over
  `http://` gets no guest.
- `api.countryclicker.com`: an A record to the box, proxied.
- The Worker `countryclicker` in Workers Builds (root `apps/countryclicker-frontend`, build `npm ci && npm run build`,
  deploy `npx wrangler deploy`, `VITE_API_BASE_URL=https://api.countryclicker.com`), with the four apex and `www`
  domains as its custom domains.
- If the box's first pull of `countryclicker-backend` is refused, make that GHCR package public.

## Rollback

- **A bad backend build**: append `BACKEND_IMAGE=ghcr.io/raphoester/clickplanet-backend:<sha>` to `.env` on the box,
  then `docker compose up -d backend`. The next deploy renders `.env` again and drops the pin, so fix forward. **Roll
  back no further than the build that added the newest migration**: an image that lacks the version the database is at
  refuses the boot.
- **Country Clicker**: the same with `COUNTRYCLICKER_IMAGE`, then
  `docker compose --profile countryclicker up -d --no-deps countryclicker`. Its matches are kept, so the older image
  resumes them.
- **Lost or corrupt data**: stop the backend, `drop schema <name> cascade`, restore that schema's dump, start it again.
- **A page**: roll back the Worker's deployment in the Cloudflare dashboard.

# Production deploy: one DigitalOcean droplet + a Cloudflare Worker

Replaces the old DigitalOcean stack (droplet + managed Redis + load balancer +
container registry, ~$50/month). The droplet was never the expensive part — the
managed add-ons were, and none of them are needed. Target cost is **~$6/month**.

| Piece | Where | Cost |
|---|---|---|
| Frontend (static bundle + textures) | Cloudflare Worker with static assets | free |
| API (`cmd/api`)             | DigitalOcean droplet, Docker Compose | ~$6/mo |
| TLS | Caddy, automatic Let's Encrypt over DNS-01 | free |
| Images | GitHub Container Registry | free |
| DNS | Cloudflare | free |
| Photos and videos on a note | Cloudflare R2 (see [12](#12-photos-and-videos-on-a-note)) | free up to 10 GB |

Prices are from late 2025 — check before you commit.

## Why DigitalOcean and not something cheaper

Hetzner is roughly 4x the resources for 60% of the price, and its API is good.
But it has no managed Postgres, Redis, Kubernetes or registry: the moment
another project needs a managed data service, that's a new vendor to stack on.
(This app needs none of them — but the next one might.)
DigitalOcean sits at the deliberate middle — enough managed services to grow
into, few enough to stay legible, an API and console that are already familiar.
The delta is about $3/month, which is noise next to the ~$44/month saved by
deleting the add-ons.

Nothing here is DO-specific, though. The stack is Docker Compose plus a
Caddyfile; it moves to any provider that rents a Linux box.

## Layout

- `bootstrap.sh` — provisions a fresh droplet end to end. Run it from your
  laptop with `--host`; it copies itself over and re-runs there as root.
- `docker-compose.yaml` — Caddy + backend, plus a small metrics poller that
  keeps a history the API's in-process counters cannot (see
  [Evidence has to outlive a deploy](#evidence-has-to-outlive-a-deploy-and-by-default-it-does-not)),
  the postgres that holds the tile map and the chat (see [9. Postgres](#9-postgres)), and the Redis the modules
  tell each other what happened through (see [10. Redis](#10-redis-the-events-between-modules)).
- `caddy/Caddyfile` — TLS via DNS-01, reverse proxy, CORS. Compose mounts the
  whole `caddy/` directory, so a deploy can reload it (see
  [7. CI and the image registry](#7-ci-and-the-image-registry))
- `caddy/Dockerfile` — Caddy built with `caddy-dns/cloudflare`. The stock image
  has no DNS provider module and cannot solve the DNS-01 challenge.
- `backend.yaml` — API config. Each secret is an `env://NAME` anchor, so the
  file names the variable and never holds the value.
- `env.public` — the settings that are not secret (`API_DOMAIN`,
  `FRONTEND_ORIGIN`, and `ADMIN_ORIGIN`, the backoffice's origin, the only
  one the admin gate answers), in git so a change to any shows up in a diff
- `render-env.sh` — writes the three env files the stack reads, from the
  repository's Actions secrets plus `env.public`. Every deploy runs it, and so
  does `bootstrap.sh` (see [Where the secrets live](#where-the-secrets-live)).
- `.env.example` — documentation of what each secret is for. Nothing copies it.

`deploy/docker-compose.yaml` (one level up) stays as the *local* full-stack
compose. This directory is only for the production box.

## 1. The Cloudflare API token

Caddy issues its TLS certificate with the ACME **DNS-01** challenge: it proves
control of the domain by writing a `_acme-challenge` TXT record through the
Cloudflare API, rather than by answering an inbound request on port 80. That is
what lets the origin stay hidden — the A record can be proxied and port 80 never
has to be reachable from the public internet, at renewal as well as at first
issuance.

Create the token at **dash.cloudflare.com → My Profile → API Tokens → Create
Token → Create Custom Token**.

### Permissions

Exactly two, both required:

| Type | Resource | Level | Why |
|---|---|---|---|
| Zone | **DNS** | **Edit** | Create and delete the `_acme-challenge` TXT record |
| Zone | **Zone** | **Read** | Look up the zone ID that owns the domain |

`Zone / Zone / Read` is easy to miss and the failure is opaque — without it the
plugin cannot resolve which zone `api.clickplanet.lol` belongs to, and issuance
fails before any TXT record is attempted.

### Zone resources

| Field | Value |
|---|---|
| Include | **Specific zone** → `clickplanet.lol` |

Scope it to the single zone. "All zones" grants DNS edit over every domain on
the account, and this token lives in a file on a $6 box.

### The rest

- **Client IP filtering** — optional, and if you use it the allowed address is
  the **droplet's**, not your laptop's. Caddy is the only thing that ever uses
  this token and it runs on the box, so a filter set from the machine where you
  created the token fails with `[9109] Cannot use the access token from
  location: <droplet ip>` and nothing else. Pinning it to the droplet is good
  hardening — a leaked token is then useless anywhere else — but remember to
  update it if you rebuild the box on a new address, and note that you will no
  longer be able to test the token from your laptop.
- **TTL / expiry** — leave it unset, or set a calendar reminder. Certificates
  renew roughly every 60 days with no human involved; an expired token turns
  that into a silent failure that surfaces as an outage two months later.

Copy the token when it is shown — Cloudflare will not display it again. It goes
to `bootstrap.sh --cf-token`, which puts it in `.env.caddy` (mode 600) on the
box as `CLOUDFLARE_API_TOKEN`. Set it as an Actions secret of the same name as
well — that is where every later deploy reads it from, and `bootstrap.sh`
finishes by printing the command that pushes it and the rest of the box's
secrets up. See [Where the secrets live](#where-the-secrets-live).

To check it works before deploying:

```bash
curl -sS -H "Authorization: Bearer $CLOUDFLARE_API_TOKEN" \
  https://api.cloudflare.com/client/v4/user/tokens/verify
```

`"status": "active"` means the token is valid — though that endpoint does not
confirm the two permissions above, only that the token exists.

## 2. DNS

Both records on `clickplanet.lol` are **proxied**:

| Name | Type | Value | Proxy |
|---|---|---|---|
| `api` | A | Droplet IPv4 | **Proxied (orange cloud)** |
| `@` / `www` | Worker | custom domains of the Worker `clickplanet` | Proxied (orange) |

The orange cloud on `api` is load-bearing here, not cosmetic. `bootstrap.sh`
restricts ports 80 and 443 to Cloudflare's published IP ranges, so a grey-clouded
record means visitors reach the box directly and get refused by ufw — and it
publishes the origin IP into DNS, which is the thing this setup avoids.

Set the zone's SSL/TLS mode to **Full (strict)**. Caddy presents a real
Let's Encrypt certificate, so strict verification passes; the Flexible mode
talks plain HTTP to the origin, which Caddy redirects to HTTPS, giving a
redirect loop.

Long-lived server-streaming responses pass through the proxy on the free plan, provided they are never silent — see `httpServer.streamHeartbeat`.

## 3. The droplet

A **Basic / Regular droplet** with **4 GB of RAM** runs production. It started as the $6 one (1 vCPU, 1 GB RAM,
25 GB SSD, 1 TB transfer), which stopped holding the load and was resized before the season 0 finale (31 Oct
2026). The Go API holds the whole tile grid in a few MB and there is no
database beside it. Pick the Ubuntu LTS image and a region near your players,
and attach your SSH key at creation.

A droplet has no swap by default, so a transient spike —
an apt upgrade, docker unpacking layers — is an OOM kill rather than a slow
moment, and the killer picks the biggest process, which is the API holding the
game state. `bootstrap.sh` adds a 2 GB swap file with `vm.swappiness=10` (an
emergency buffer, not somewhere to page the working set); `--swap none` skips
it.

`apps/backend/Dockerfile` pins `GOARCH=amd64`, so stay on a **regular Intel/AMD**
droplet — the backend image will not run on an ARM one, and `bootstrap.sh`
refuses to continue if it finds itself on `aarch64`.

Everything else is one command from your laptop:

```bash
./deploy/vps/bootstrap.sh \
  --host YOUR_DROPLET_IP \
  --api-domain api.clickplanet.lol \
  --frontend-origin https://clickplanet.lol \
  --cf-token 'YOUR_CLOUDFLARE_TOKEN'
```

It copies itself to the box over SSH and re-runs there as root, then: installs
Docker and turns off its userland proxy (see below), creates the `deploy` user, generates and installs a CI keypair
(`~/.ssh/clickplanet_ci`, private half never leaves your laptop), restricts ufw
to SSH plus Cloudflare's ranges on 80/443 (and Docker's forwarded 80/443, see
below), clones the repo to
`/opt/clickplanet`, renders the three env files, builds
Caddy with the Cloudflare DNS plugin, and starts the stack. It finishes by
printing the `gh secret set` commands for step 5.

It is idempotent — re-running after a failure skips whatever is already done —
and it stops with a specific message rather than a confusing one when something
is not ready: the wrong CPU architecture, a token you did not pass, a
grey-clouded DNS record, or a backend image that is not pullable yet.

On first boot the API finds no tiles in postgres and starts from an empty map,
logging `loaded the tile map` with `ownedTiles=0`. Check it:

```bash
curl -sS 'https://api.clickplanet.lol/planet.v1.ClickService/MapDensity?connect=v1&encoding=json&message=%7B%7D'
```

If the certificate does not appear within a few minutes, the DNS-01 challenge is
where to look:

```bash
ssh deploy@YOUR_IP 'cd /opt/clickplanet/deploy/vps && docker compose logs caddy | grep -i -e acme -e cloudflare -e certificate'
```

An `unauthorized` or zone-lookup error there almost always means the token is
missing one of the two permissions in step 1.

### Docker's userland proxy is off, and must stay off

With it on, every request on some Cloudflare connections reaches the API as the
same caller, `172.18.0.1`. `docker-proxy` starts listening on 80/443 slightly
before the NAT rule that forwards to Caddy exists. A connection that lands in
that gap stays on `docker-proxy` for its whole life, and Caddy sees the bridge
gateway as its peer. That is not a Cloudflare range, so Caddy ignores
`Cf-Connecting-Ip`. Cloudflare keeps origin connections open for hours and
shares them between visitors. On 2026-09-14 one connection, opened 1.8 s after a
Caddy restart, carried 78% of all clicks. It merged a bot into a crowd, so no
watchdog could see it, and it put the crowd one metronome flag away from a
persistent ban. Every deploy restarts Caddy.

`bootstrap.sh` sets `"userland-proxy": false` in `/etc/docker/daemon.json` and
restarts Docker once when it changes. Re-running it on an existing box applies
the fix, with a few seconds of downtime. To check a running box:

```bash
ssh root@YOUR_IP 'docker info | grep EnableUserlandProxy; ss -tn src 172.18.0.1 dport = :443'
```

`false` and an empty socket list means every request keeps its real address.

### Caddy's ports are filtered in DOCKER-USER, not only in ufw

Docker forwards a published port to its container before ufw's input rules see
the packet. So ufw's Cloudflare rules alone do not cover Caddy's 80/443.
`bootstrap.sh` puts the same
Cloudflare ranges in a `clickplanet-origin` chain, jumped to from `DOCKER-USER`
for 80/443 on the public interface, in a marked block at the end of
`/etc/ufw/after.rules`. ufw loads that file at boot, before Docker starts, and
Docker keeps what is in `DOCKER-USER`. A re-run writes the block again with
fresh ranges, and `--open-origin` empties it.

From your laptop, or any address that is not Cloudflare's:

```bash
nc -z -w 5 YOUR_IP 443 && echo open || echo filtered
```

`filtered` is correct. On the box, `iptables -nvL clickplanet-origin` counts the
dropped packets.

### Caddy listens with plain TCP

Go opens every listener with MPTCP when the kernel allows it. Cloudflare
connects to the origin with plain TCP, so MPTCP only gives an attacker more
kernel code to reach. `docker-compose.yaml` sets `net.mptcp.enabled=0` in
Caddy's network namespace, and Go falls back to TCP. To check:

```bash
ssh root@YOUR_IP 'nsenter -t $(docker inspect -f "{{.State.Pid}}" cp-caddy) -n ss -Mltn'
```

No `mptcp` line is correct.

## 4. Frontend on a Cloudflare Worker

The Worker `clickplanet` serves `dist` as static assets (`apps/frontend/wrangler.jsonc`). Workers Builds deploys it
from the GitHub repo:

| Setting | Value |
|---|---|
| Root directory | `apps/frontend` |
| Build command | `npm ci && npm run build` |
| Deploy command | `npx wrangler deploy` |
| Env var | `VITE_API_BASE_URL=https://api.clickplanet.lol` |
| Env var | `VITE_TURNSTILE_SITEKEY=0x4AAAAAAEuFCQwAVFUYug8z` (see [§5](#5-turnstile-and-the-click-session)) |
| Env var | `VITE_KLIPY_KEY=<the app key from partner.klipy.com>`: the chat's GIFs, with ads off for the key. Public: it is read off the page |

Generated protobuf code is committed, so the build needs no `buf`.

`npm run build` also copies `static/` into `dist/static/`. `copy:static` fails the build if a content-addressed
`.bin` is missing, and names the script that makes it.

The `.bin` name carries a content hash, and `public/_headers` caches it
`immutable` for a year: regenerating the tile map ships a new file name, so a
stale blob can never be served. The backend reads each board's tile count from its manifest, so no config follows
it (`gameMap.maxIndex` went on 2026-11-18).

## 5. Turnstile and the click session

The API refuses a `Click` that carries no session token it minted, and the only
way to get one is to pass Turnstile. Without this configured on both sides the
game still runs — `auth.enabled: false` keeps the old address-only
behaviour — but the anti-bot floor is back to what a blocklist can do.

### The widget

Already created, as **clickplanet click session**:

| | |
|---|---|
| Sitekey | `0x4AAAAAAEuFCQwAVFUYug8z` — public, goes in the build of the Worker `clickplanet` |
| Secret key | dash.cloudflare.com → Turnstile → the widget → *Settings*; an Actions secret, `TURNSTILE_SECRET` |
| Hostnames | `clickplanet.lol`, `www.clickplanet.lol` |
| Mode | Managed |
| Pre-clearance | none |

To recreate it, or to make a separate one for development:
dash.cloudflare.com → **Turnstile** → *Add widget manually* (**not** *Configure
with Spin* — that path rewrites the frontend and backend integration, which this
repo already has):

| Setting | Value |
|---|---|
| Domains | `clickplanet.lol`, `www.clickplanet.lol` |
| Widget mode | Managed |

**Do not add `localhost`.** The widget's domain list and the backend's
`auth.turnstile.hostnames` are checked against the hostname siteverify
reports, and a production allowlist that admits localhost admits a token minted
from a page an attacker controls locally. Use a second, separate widget for
development if you want one.

It gives you two keys:

- the **sitekey**, public — it is read straight off the page — which goes in the
  build of the Worker `clickplanet` as `VITE_TURNSTILE_SITEKEY`
- the **secret key**, which becomes the `TURNSTILE_SECRET` Actions secret and
  reaches the box only in `.env.backend`

### Set it

`bootstrap.sh` generates `SESSION_SECRET` and leaves `TURNSTILE_SECRET` empty.
Set it where every deploy reads it, from your laptop — `gh` sends the value
straight to GitHub and prints nothing back:

```bash
read -rsp 'Turnstile secret: ' s && echo && printf '%s' "$s" | gh secret set TURNSTILE_SECRET --repo raphoester/clickplanet && unset s
```

Then redeploy, or run the *deploy backend* workflow by hand. Editing the file on
the box works until the next deploy overwrites it.

To check a secret is the right one before trusting it, without a browser:

```bash
read -rsp 'Turnstile secret: ' s && echo && curl -s \
  https://challenges.cloudflare.com/turnstile/v0/siteverify \
  -d "secret=$s" -d 'response=dummy'; unset s; echo
```

`"error-codes":["invalid-input-response"]` means the **secret is valid** and only
the dummy token was rejected. `invalid-input-secret` means it is not.

If you ever need to regenerate `SESSION_SECRET`:

```bash
openssl rand -hex 32
```

The click token is an **Ed25519 signature**, not a MAC, so the key that mints and
the key that checks are different halves. `SESSION_SECRET` is the **seed**, 32
bytes as 64 hex characters — which is what that command already gives you — and
only the auth module is handed it. The planet module asks auth for the public
half over the loopback internal listener, once per boot, and builds a `Verifier`
that has no `Mint` on it: the part of the server that checks a click cannot
issue one.

**There is one key to set.** The public half is never configured and never
travels outside the box, so there is no second value to keep in step with this
one and nothing to rotate twice.

It **cannot be left empty** while `auth.enabled` is true, and it cannot be a
passphrase: a value that is not 32 bytes of hex fails the start, naming the
variable. Rotating it deliberately is cheap — every client mints again on its
next click.

The env files on the box are gitignored. `.env.example` beside them is
documentation of what each secret is for, and holds no value — see
[Where the secrets live](#where-the-secrets-live).

### If clicks start failing with 401

- **Every click** — the frontend build has no sitekey, or
  the Worker `clickplanet` was not rebuilt after the build variable was added.
- **Every click, in the browser only** — check the preflight. `caddy/Caddyfile` must
  list `X-Session-Token` in `Access-Control-Allow-Headers`; a custom header on a
  cross-origin POST is what makes it preflighted, and a preflight that omits it
  fails the click before the API ever sees it.
- **Only some players** — an ad blocker or privacy extension blocking
  `challenges.cloudflare.com`. That is what `SessionUnavailableModal` tells them
  to fix; there is nothing to do server-side.
- **`CreateSession` itself answering 403** — the API log says which check
  tripped (the caller is never told). Usually `hostnames` not matching the
  origin the widget is actually embedded on.


### Sign-in with Google and Discord

Off in `backend.yaml` (`auth.signIn.enabled: false`). Keep it off until the
frontend has the button and the privacy policy page is live: we store email.

1. Create an OAuth client in each provider. Google: Cloud console > APIs &
   Services > Credentials, type "Web application", scopes `openid email`.
   Discord: developer portal > your application > OAuth2, scopes
   `identify email`. In both, register the redirect URI
   `https://clickplanet.lol/auth/callback` exactly.
2. Put each client id in `backend.yaml` (`auth.google.clientId`,
   `auth.discord.clientId`). A provider with no client id is not offered.
3. Put each client secret in the Actions secrets, the same way as the Turnstile
   one:

   ```bash
   read -rsp 'Google client secret: ' s && echo && printf '%s' "$s" | gh secret set GOOGLE_CLIENT_SECRET --repo raphoester/clickplanet && unset s
   read -rsp 'Discord client secret: ' s && echo && printf '%s' "$s" | gh secret set DISCORD_CLIENT_SECRET --repo raphoester/clickplanet && unset s
   ```

4. Set `auth.signIn.enabled: true` and deploy. A client id with no secret
   refuses the boot.

### Discord pings

Off in `backend.yaml` (`alerts.enabled: false`). On, signing in with Discord also adds the player to the game's
Discord server with the role of their flag and their username in the game as their nickname ("Join Discord" in the
game's chat is that sign-in), and the server pings that role when their flag is attacked, and everybody (`@everyone`)
when a battle or a season starts.

**It is the same Discord application as the sign-in** (client id `1549822806420885616`): the application gets a bot,
and the bot joins your server. There is no second trip and no new redirect URI: the sign-in asks Discord for the
leave to add the player to the server (`guilds.join`) when `auth.discord.joinServer` is on.

#### 1. Give the application a bot, and copy its token

1. Open <https://discord.com/developers/applications> and sign in with the Discord account that owns the game.
2. Click the application whose **Application ID** (on **General Information**) is `1549822806420885616`.
3. In the left menu, click **Installation**. Under **Install Link**, choose **None**, then **Save Changes**. The
   portal refuses to make a bot private while it has an install link.
4. In the left menu, click **Bot**. Set these, then **Save Changes**:
   - **Public Bot**: off. Only you can add it to a server.
   - **Requires OAuth2 Code Grant**: off. On, the link in step 2 does not work.
   - **Privileged Gateway Intents** (Presence, Server Members, Message Content): all off. The bot only calls the API;
     it never connects to the gateway.
5. Still on **Bot**, under **Token**, click **Reset Token**, confirm, and type your 2FA code if asked. Click **Copy**.
   Discord shows the token once; if you lose it, reset it again (the old one stops working).
6. Store it as an Actions secret, on your laptop. `gh` asks for it and hides what you paste:

   ```bash
   read -rsp 'Discord bot token: ' s && echo && printf '%s' "$s" | gh secret set DISCORD_BOT_TOKEN --repo raphoester/clickplanet && unset s
   ```

#### 2. Add the bot to your server

1. In the left menu, click **OAuth2**. Check that **Redirects** lists `https://clickplanet.lol/auth/callback` (the
   sign-in added it). Add nothing.
2. Further down, in **OAuth2 URL Generator**, tick the scope **bot** only. A **Bot Permissions** box appears below it.
   Tick these six, and nothing else:
   - **Manage Roles**: the bot makes one role per flag, paints it, and gives it to players.
   - **Manage Nicknames**: the bot gives each player their username in the game as their nickname in the server.
   - **Create Instant Invite**: Discord needs it to add a player to the server.
   - **View Channels**
   - **Send Messages**
   - **Mention @everyone, @here, and All Roles**: a battle pings everybody. Without it Discord posts the battle and
     pings nobody.
3. Leave **Integration Type** on **Guild Install**. Copy the **Generated URL** at the bottom and open it in your
   browser.
4. Pick the game's server under **Add to server**, click **Continue**, keep the six permissions ticked, and click
   **Authorize**.
5. In Discord, the bot is now in the server's member list, offline. That is normal: it only posts through the API.
   It also has a role of its own with the application's name. The roles the bot makes go below that role, so leave
   the bot's role where it is or above. The bot renames only members whose highest role is below its own: keep it
   above every role players get, and expect the server's owner and the moderators above it to keep their own names.

**A bot added before the nicknames** (it has the five other permissions, not **Manage Nicknames**): **Server
Settings** > **Roles**, open the role with the application's name, **Permissions**, turn **Manage Nicknames** on, and
**Save Changes**. No new token, no new link.

**Lock the nicknames**, so a player's name in the server is their name in the game: **Server Settings** > **Roles** >
**Default Permissions** (`@everyone`) > turn **Change Nickname** off > **Save Changes**. Check that no other role
players get turns it back on. Players change their name in the game, and the bot follows.

#### 3. Make the two channels

1. In your server, click **+** next to **Text Channels** and make `alerts`. Do the same for `battles`.
2. For each one: right-click it > **Edit Channel** > **Permissions**. For **@everyone**, turn **Send Messages** off
   (so players read the pings and talk elsewhere). That also stops the bot, so let it back in: **Add members or
   roles** (the **+** next to Roles/Members), type the application's name, pick the role with that name (or the bot
   itself), and turn **View Channel** and **Send Messages** on for it. You do not make that role: Discord made it
   when the bot joined in step 2, with the permissions you ticked. It shows in **Server Settings** > **Roles**
   with the application's name.

#### 4. Copy the three ids

1. In Discord, **User Settings** (the gear) > **Advanced** > turn **Developer Mode** on.
2. Right-click the server's icon > **Copy Server ID**. That is `guildId`.
3. Right-click `#alerts` > **Copy Channel ID** (`alertsChannelId`), and `#battles` the same way (`battlesChannelId`).

#### 5. Turn it on

In `deploy/vps/backend.yaml`, make the `alerts.discord` block whole, set `enabled: true`, and let the Discord
sign-in join the server:

```yaml
auth:
  discord:
    clientId: "1549822806420885616"
    clientSecret: env://DISCORD_CLIENT_SECRET
    joinServer: true

alerts:
  enabled: true
  # database and redis stay as they are
  discord:
    botToken: env://DISCORD_BOT_TOKEN
    guildId: "<the server id>"
    alertsChannelId: "<the #alerts id>"
    battlesChannelId: "<the #battles id>"
```

Keep the quotes around the ids: they are long numbers, and YAML would read them as numbers otherwise. Merge to main:
a change under `deploy/vps/` runs the deploy workflow, which passes the secrets and restarts the backend. A missing
secret or id refuses the boot, so set the secret (step 1) before you merge.

#### 6. Check it

1. Open the game, then press **Join Discord** in the chat's Discord bar (or sign in with Discord from the menu).
   Discord asks to let ClickPlanet sign you in and join servers for you: **Authorize**. You are back in the game,
   signed in, and the bar says **Open Discord**.
2. In the server, you now have your flag's role, in a color of its own, and your username in the game as your
   nickname. Change flag in the game: the role follows. Change your name in the game: the nickname follows. (As the
   server's owner, you keep your own name: Discord lets no bot rename the owner. Try it with another account.)
3. To see the offer again, unlink your account on the backoffice: **Players**, open yours, the **Discord** tool,
   **Unlink Discord**. The bot takes the flag's role and the nickname off you, you stay in the server, and the game
   offers **Join Discord** again on the next load.
4. The backend log says why a join or a ping failed:

   ```bash
   ssh root@64.225.102.150 'journalctl CONTAINER_TAG=cp-backend --since "10 min ago" -o cat | grep -i "alerts\|discord"'
   ```

   `Missing Permissions` (50013) means a permission from step 2 is missing, a role the bot must give is above the
   bot's own role, or the member the bot must rename is the server's owner or above the bot.

#### The staff's channel for the flags that wait on you

The bot posts to a private channel each flag that waits on a person: a player's "Ask a person to look again", and a
paid flag the judge was unsure of. Each post links to the submission on the backoffice. The bot cannot make the
channel (it has no **Manage Channels**), so you do it once:

1. In the server, **+** next to a category > **Create Channel** > **Text**, a name such as `flag-reviews`, turn
   **Private Channel** on, **Next**, and add nobody but yourself > **Create Channel**.
2. Right-click the new channel > **Edit Channel** > **Permissions** > **Add members or roles**, pick the
   application's role (or the bot itself), and turn **View Channel** and **Send Messages** on for it.
3. Right-click the channel > **Copy Channel ID**, and put it in `deploy/vps/backend.yaml`:
   `alerts.discord.staffChannelId: "<the id>"`. Merge to main: the deploy restarts the backend. Empty, nobody is told,
   and the warnings wait in Redis until a channel is named.

#### The players who signed in with Discord before the alerts

Their sign-in never asked to join the server, so they have no role and get no pings. Once the backend runs with the
alerts on, open the backoffice: **Ops** > **Link Discord members** > **Link Discord members** > **Yes**. Each of them
already in the server (by the invite) gets their flag's role, with nothing to do on their side. The answer also says
how many are not in the server: Discord lets nobody add them but themselves, and the game shows them **Join
Discord** in the chat's Discord bar, one press and one **Authorize**. Run it again any time: it links nobody twice,
but it does link again an account you unlinked to try the offer, if it is still in the server. Over SSH instead:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{}' http://127.0.0.1:8081/alerts.v1.AdminService/LinkMembers
```

The answer is `{"linked":N,"outside":M,"failed":F,"named":K}` (a count of 0 is left out). A `failed` one is in the
log above with its reason (`failed to link or name a Discord member`).

#### The players linked before the nicknames (November 2026)

The players linked before the bot gave nicknames still show their own Discord name. Once **Manage Nicknames** is on
(above) and the backend runs this version, run **Link Discord members** once, as above: it gives every linked member
their username as their nickname (`named`), and links nobody twice. Each later rename in the game follows by itself.
Its `failed` count then holds the server's owner and any member above the bot, which no bot can rename, at every run.

#### A server set up before the one connection (November 2026)

1. Give the bot's role the new permission: **Server Settings** > **Roles** > the role with the application's name >
   **Permissions** > turn **Mention @everyone, @here, and All Roles** on > **Save Changes**.
2. Nothing else by hand: the first boot deletes the `Battles` role the bot made, and paints each flag's role in its
   color. The log says `Discord roles tidied`, or why not.

### Web push

The attack alerts sent to the browsers that subscribed (see [`docs/web-push.md`](../../docs/web-push.md)). Off
until the VAPID key is a GitHub secret. Do it once; a new key unsubscribes every browser, because each subscribed
with the old public key.

1. Make the key pair on your laptop. Nothing is sent anywhere:

   ```bash
   npx --yes web-push@3.6.7 generate-vapid-keys --json
   ```

   It prints `publicKey` and `privateKey`. Only `privateKey` is needed: the server derives the public key from it.
2. Store it as an Actions secret. `gh` asks for it and hides what you paste:

   ```bash
   read -rsp 'VAPID private key: ' s && echo && printf '%s' "$s" | gh secret set PUSH_VAPID_PRIVATE_KEY --repo raphoester/clickplanet && unset s
   ```

3. In `deploy/vps/backend.yaml`, under `alerts.push`, set `enabled: true` and add
   `vapidPrivateKey: env://PUSH_VAPID_PRIVATE_KEY`. Merge to main: the deploy passes the secret. A key that is not 32
   bytes on P-256 refuses the boot.
4. Check it: `alerts.v1.AlertsService/GetPushOffer` answers `offered: true` and the public key `npx` printed.

### Sign-in by email

Off in `backend.yaml` (`auth.email.enabled: false`). The server sends a
six-digit code through Cloudflare Email Sending, so there is no SMTP server to
run. It needs the Workers Paid plan: 3,000 emails a month are included.

1. Onboard the domain, which adds its SPF, DKIM and DMARC records:

   ```bash
   npx wrangler email sending enable clickplanet.lol
   ```

2. Create an API token with **Email Sending: Edit** and nothing else. Not the
   Caddy token: that one edits DNS.
3. Put the token in the Actions secrets. `backend.yaml` already names it
   (`env://CLOUDFLARE_EMAIL_TOKEN`), so the next deploy writes it to
   `.env.backend` with no other edit. The account id is not a secret and is
   written in `backend.yaml` as it is:

   ```bash
   read -rsp 'Email Sending token: ' s && echo && printf '%s' "$s" | gh secret set CLOUDFLARE_EMAIL_TOKEN --repo raphoester/clickplanet && unset s
   ```

4. Set `auth.email.enabled: true` and deploy. An empty token refuses the
   boot.

## 6. Watching for bots

Sessions raise the floor to "drive a real browser". What gets through that is a
userscript in a real browser, holding a genuine session — and the only thing
left that separates it from a player is behaviour.

`antiBot` watches ten behaviours, one per watchdog:

- **`retaker`** — takes a tile back moments after losing it, over and over, in a
  band no hand holds.
- **`sequencer`** — walks the tile ids rather than the map: 1, 2, 3, 4, on and on
  until a continent is painted.
- **`metronome`** — never varies and never stops. Timed between clicks *tried*,
  429s included, so the throttle cannot hide a steady loop.
- **`defender`** — nearly every take wins back a tile its country just lost.
  **Measuring only**: it sets no verdict until `minShare`/`certainShare` are set.
- **`catcher`** — catches every bonus box, at once.
- **`cohort`** — starts, paces and stops in step with other scopes, group after group.
- **`scraper`** — reads the whole map again and again. The web app reads it once
  per page load and opens one stream with it; a map read beyond one per stream
  is a client that is not the web app.
- **`churner`** — sheds its guest account for a fresh 60-click bank: many new
  accounts on one /64 (`churn`), or one fresh account after another on new /64s
  of one carrier, each starting as the last one stops (`relay`). IPv4 has its own,
  higher bounds, because one address is often a carrier's NAT.
- **`hopper`** — aims all over the globe: click after click a continent away from
  the last, where a hand paints where it is looking. **Suspect only**: it never
  bans alone.
- **`rotator`** — one person on several accounts of one flag, on one network or
  several, who changes account each time a click bank is empty: the accounts play
  in the same five minutes for hours and almost never in the same second. Its
  `suspect` counts for nothing. Its `certain` (4 hours of such slots in a day, where
  chance gives 300 shared seconds) bans the accounts alone, and no network. When
  the jury bans one of the accounts, it bans the ones it is sure of, and each ban
  line says `alongside` which account.

Each returns `certain` or `suspect`. **`certain` bans on its own; `suspect` is a
reading that would ban real players if it were trusted alone**, and counts only
alongside a second watchdog. `jury.minSuspects` (2) is how many it takes.

A banned caller's clicks, bombs and shields are refused with a 403 that says when
the ban ends, and the game shows it with a link to the rules. No reason goes out.
Until 2026-10-20 they were answered `OK` and dropped (a shadow ban), and most of
the people banned by mistake took it for a bug.

`backend.yaml` now runs with `bans.enforce: true`. It spent 2026-09-11 in
observe mode (`enforce: false`, which judges and logs without refusing anything)
and the bounds below were set from what that pass recorded — see "What the
measuring pass found". **Anything you widen here, widen back in observe mode
first.**

### The histogram says where the line is

```bash
docker compose exec backend wget -qO- localhost:8080/metrics | grep click_reaction
```

Every click that takes a tile another caller just took is timed into
`click_reaction_seconds`. Read the bucket counts directly: a reflex bot driven
by the update stream piles up under 150 ms, while a bot on a timer sits in a
narrow band wherever its timer is — one seen in production answered at almost
exactly 1 s. Human reactions spread out broadly and do neither.

The buckets step evenly to 2 s for that reason. An earlier set jumped 0.5 → 1 →
2, and a ~1 s bot was invisible in it: every reaction landed in two enormous
buckets that could not tell a tight timer from a broad human.

**The histogram is global.** It mixes the bot, the players reacting to the bot,
and everyone else, so it tells you *that* there is a band and roughly where —
never which caller owns it. It also only sees `retaker`; the other two watchdogs
have no histogram, because a sweep has no delay to time. Per-caller numbers come
from the log below.

### Setting the defender's shares

```bash
docker compose exec backend wget -qO- localhost:8080/metrics | grep click_retake_share
```

Once a minute, every caller with `minClicks` takes in the last `trackWindow` adds
its retake share to `click_retake_share`. The poller keeps it. A defence loop sits
at the top bucket for as long as it runs; a painter sits low. **Two people fighting
over one tile also sit at the top**, for as long as the fight lasts — so read how
long callers stay there, not only that they get there, and set `certainClicks`
past what a fight lasts.

### The log says who

The address is never a metric label — that is unbounded cardinality, and it
would put personal data in every scrape. It goes to the log instead:

```bash
docker compose logs backend | grep "antibot ban"
```

```
level=WARN msg="antibot ban" scope=198.51.100.20 flags=2 clicks=41022
  activeFor=11h20m2s longestGap=1.9s topCountry=fr topCountryClicks=41022
  tiles="[184430 184431 184432 ...]"
  retaker="clear"
  sequencer="certain stride share=0.991 steps=200 stride=1"
  metronome="certain cadence clicks=900 median=1.002s spread=11ms sustained=6h2m"
```

**Every watchdog is on the line, including the ones that said `clear`.** What did
not fire is half of reading a ban that did. The line above is the overnight
sweep: it never fought anyone for a tile, so `retaker` has nothing to say about
it, and under the old single-behaviour rule it would have run all night unseen.

**Read `spread`, not `median`.** A caller clicking at almost exactly one second,
nine hundred times, within 11 ms of itself, is running a timer — the delay is
human-looking on purpose and only the regularity gives it away. The same is true
of `retaker`: its `maxSpread` is the bound that does the work.

**`share` is `sequencer`'s equivalent.** 0.991 of two hundred steps sitting at
`stride=1` is a loop over an integer. Tile ids follow the icosahedron's vertex
order, so a hand filling in a shape does not produce that, whatever shape it is
filling.

**`flags` is how many times this caller has crossed the bar.** At
`reflagInterval` ≥ the watchdog's `trackWindow`, each flag rests on evidence the
previous one never saw, so `flags=6` is six independent judgements agreeing. A
caller that flags once and never again was probably a bad five minutes; one whose
count keeps climbing is a standing pattern.

**`activeFor` and `longestGap` are the persistence signal, and the one a
randomised delay cannot beat.** A bot author who reads this can jitter the delay
until `spread` looks human — and `metronome` will then say `clear`, which is
exactly why there is more than one watchdog. What costs them something real is
stopping. Eleven hours of `activeFor` with `longestGap` under two seconds is
nobody's evening. Neither number feeds a rule on its own, because deciding on
them would ban the genuinely obsessed.

`topCountry` is the country the caller painted with most. It is **context, not
evidence** — the client declares it in the request, so it is changed by editing
one string, and plenty of real players paint the same flags a bot does. Read it
to understand what a caller was doing; never widen a rule to act on it.

Before loosening any of these bounds, get into a tile war yourself and confirm
your own line's numbers sit clearly outside the ones you are about to set.

### What the measuring pass found

The observe pass on 2026-09-11 flagged six times, all one caller on one IPv6
/64. Reading those six lines changed two of the three watchdogs' bounds.

**`sequencer` was the only one whose evidence held, and its shipped bounds were
already right.** The caller tracked tile id N+1 for 150 of 200 steps. Walking
the ids is walking a geodesic: the id path turns **0.2° per step**, so following
it draws a ruler-straight line across the map, and with ~6 neighbours per tile a
hand choosing freely holds that for a few clicks rather than a hundred and fifty.
Simulating a perfectly straight human sweep — better than a person manages, one
click at a time with no drag to help — lands on N+1 a median **0.000** of the
time. Forty steps at a constant stride is past anything a hand produces; two
hundred is not arguable.

Note what this is *not*: N+1 being spatially adjacent to N proves nothing on its
own, and the ids are laid out so it nearly always is. The signal is holding one
stride, not the stride being small.

**`retaker.maxMedian: 2s` was letting the retaker ban alone, and four of the six
flags were that.** A median above `maxMedian` only demotes `certain` to
`suspect` — and 2s is slower than any human reaction, so it could never fail.
Every retaker suspicion arrived as `certain`, `certain` bans without a second
watchdog, and `jury.minSuspects` was never consulted. The four lines it produced
were humans in a tile war, at spreads of 689–879ms. Now `maxSpread: 300ms` /
`maxMedian: 250ms`, which sits between those humans and the 138ms bot above.
`maxSpread` is 200ms since 2026-12-09: a hand defending 8 tiles read 299.95ms (see the
backend's antibot doc).

**`metronome.maxSpread` stays at 400ms on purpose.** The caller read 248ms, but
a player spam-clicking into the 1 click/s throttle has its surviving clicks
handed back at the refill rate — the rate limiter runs *before* the antibot
interceptor, so this number partly measures the limiter. That is tolerable at
`suspect`, which needs a second watchdog to mean anything. `certainFor: 30m` and
`certainClicks: 900` are the ones that ban alone here, and the claim they rest on
is the absence of any pause past `maxGap`, not the spread.

Then `bans.enforce: true` and redeploy.

`banned_callers` is how many callers are inside a ban and **counts while
`enforce` is false too** — a non-zero gauge in observe mode means the rules are
biting, not that anything was refused. `refused_clicks` (planet's) is the one
that stays at 0 until you enforce.

`ban_flags` counts flags rather than callers, **labelled by watchdog**, so
the two read together: `ban_flags{watchdog="sequencer"} 40` against
`banned_callers 2` is two callers flagged twenty times each, which is a very
different picture from forty callers caught once. The labels also tell you which
watchdog is earning its keep before you enforce. All of them are readable with
the `wget` line above.

**A ban is the only thing those two count, so a day with no ban reads as
nothing.** On 2026-09-14 a bot attack produced zero bans and no sign of how
close the watchdogs came. Two series fill that gap, both labelled
`{watchdog, level}` with `level` `suspect` or `certain`:

```bash
docker compose exec backend wget -qO- localhost:8080/metrics | grep antibot_opinions
```

- `antibot_opinions_total` counts **rises**: a watchdog's reading of a caller
  reaching a level it has not held within `jury.suspicionWindow` (10m). A
  reading flapping across a bound counts once a window, not once a click; one
  that lapses and comes back counts again.
- `antibot_opinions_standing` is how many callers each watchdog reads at that
  level right now, set once a minute by the jury's sweep.

**Levels are cumulative**: `suspect` includes every `certain`, so
`suspect − certain` is the near misses. `antibot_opinions_total{watchdog="sequencer",level="suspect"} 30`
with `ban_flags` still at 0 is thirty suspicions nobody corroborated — look
at what the other watchdogs were reading on the same callers before loosening
`jury.minSuspects`. The poller keeps both.

Bans escalate: 24h for a first offence, 7 days for a second, 3 years from the
third. A caller that keeps going while banned only extends the ban it has. Bans
are kept in postgres only, in `antibot.bans` and `antibot.account_bans`: each
ban is written when it is passed and read on every click, so a deploy keeps
them. What the watchdogs are tracking is kept beside them, in
`antibot.evidence`, so a restart does not start their windows again; it keeps
three days at most, and is written every minute and once more on a clean
shutdown.

See every running ban:

```bash
docker compose exec postgres psql -U clickplanet -c "select * from antibot.bans where expires_at > now() order by expires_at"
```

To lift a ban that was a mistake, use `UnbanPlayer`: see
[Unban a player](#unban-a-player). Planet refuses from its own table,
`planet.refused_callers`, which the antibot's commands keep: a hand edit of
`antibot.bans` reaches planet only at the next boot, when the antibot tells it
every running ban again. The call keeps the offence count right, tells planet at
once and is logged.

```bash
docker compose exec postgres psql -U clickplanet -c "select * from planet.refused_callers where refused_until > now() order by refused_until"
```

Set `enforce` back to false to stop dropping clicks for everyone at once.
### Evidence has to outlive a deploy, and by default it does not

Everything above is in-process. A deploy pulls a new image and **recreates** the
container, which resets every counter and histogram to zero — and, less
obviously, deletes the log too: Docker's default `json-file` driver stores logs
per container id, so the old container taking its `antibot ban` lines
with it is the bigger loss of the two. Two pieces of the compose file exist for
this.

**The backend logs to journald**, which is stored on the host rather than under
the container:

```bash
journalctl CONTAINER_NAME=cp-backend --since '2 days ago' | grep "antibot ban"
```

`docker compose logs backend` still works and still shows only the current
container, which is usually what you want; `journalctl` is how you read across a
deploy. This needs a persistent journal — check `journalctl --disk-usage`, and
if `/var/log/journal` does not exist the journal is memory-only and this buys
nothing.

**`cp-metrics-poller` scrapes `/metrics` every `POLL_INTERVAL` seconds** and
appends the ban and click series to the `metrics_history` volume, one
file per UTC day, pruned after `POLL_RETENTION_DAYS`. Before 2026-10-20 the ban
series were named `shadowban_flagged`, `shadowban_flags` and `shadowbanned_clicks`
(now `banned_callers`, `ban_flags` and `refused_clicks`; the last was
`banned_clicks` until 2026-10-26):

```bash
docker compose exec -T metrics-poller ls /history
docker compose exec -T metrics-poller cat /history/metrics-2026-09-11.prom
```

It scrapes Country Clicker's API the same way (`countryclicker:8080/metrics`), into
`/history/metrics-countryclicker-<day>.prom`: its rooms, matches, clicks and rate-limit refusals
([the series](../../apps/countryclicker-backend/docs/observability.md)). While that container is down, each scrape is
one `scrape failed` line in that file.

Each block is stamped with the time it was taken. The values are cumulative
since the API started, so **you read this by subtracting two blocks**, not by
looking at one:

```bash
docker compose exec -T metrics-poller sh -c \
  "grep -A22 '^# 2026-09-11T06' /history/metrics-2026-09-11.prom | head -23"
```

A block whose numbers are *lower* than the block above it is where a deploy
happened and the counters restarted. Subtract within a run, never across one.

It is not a Prometheus, deliberately: a real one is 80–150 MB resident beside a
droplet already holding the tile map (1 GB when this was decided, 4 GB since before the season 0 finale), and the job here is comparing two
samples a day apart. If this ever needs `histogram_quantile` and proper
reset-aware `rate()`, that is the moment to spend the memory — the poller is
then deleted, not extended.

### Reading the access log

On 2026-09-14 a bot attack came through Cloudflare VPN addresses. Then `cp-caddy`
was recreated, and `docker logs` kept 16 lines. There was no record of who sent
what. So Caddy now writes every request as one JSON line to
`/var/log/caddy/access.log` on the `caddy_logs` volume. A recreated container
keeps it.

- Caddy rolls the file at 100 MiB and gzips the old one. It deletes rolls older
  than **14 days**, or past 150 rolls (about 1.5 GB) if an attack writes more.
- The same lines still go to `docker logs cp-caddy`. That copy is lost on
  recreate.
- **The access log holds personal data**: client IPs, user agents, countries.
  Like the chat messages, 14 days is a policy decision. Shorten `roll_keep_for` in the
  `caddy/Caddyfile` to hold less. Nothing backs up this volume.
- `X-Session-Token` is written as `REDACTED`. It is a bearer token. You can see
  if a request had one, not what it was.

Useful fields:

| Field | What |
|---|---|
| `ts` | Unix seconds |
| `request.client_ip` | The visitor, from `Cf-Connecting-Ip` (trusted only from Cloudflare ranges) |
| `request.uri` | `/planet.v1.ClickService/Click`, etc. |
| `status`, `duration` | HTTP status, seconds |
| `request.headers["User-Agent"][0]` | User agent |
| `request.headers["Cf-Ray"][0]` | Cloudflare request id |
| `request.headers["Cf-Ipcountry"][0]` | Country Cloudflare placed the visitor in |

Run these on the box, in the stack directory (`bootstrap.sh` installs `jq`).
Every command starts with the same line, which reads the old rolls then the
current file:

```bash
docker compose exec -T caddy sh -c 'zcat /var/log/caddy/*.gz 2>/dev/null; cat /var/log/caddy/access.log' > /tmp/access.jsonl
```

Top callers by `Click` count:

```bash
jq -r 'select(.request.uri == "/planet.v1.ClickService/Click") | .request.client_ip' /tmp/access.jsonl | sort | uniq -c | sort -rn | head -20
```

Status by path (query string cut off):

```bash
jq -r '"\(.status) \(.request.uri | sub("\\?.*"; ""))"' /tmp/access.jsonl | sort | uniq -c | sort -rn
```

Every request of one scope in a time range (UTC). For an IPv6 /64, change
`.request.client_ip == $ip` to `(.request.client_ip | startswith($ip))` and give
the prefix, `2001:db8:1:2:`:

```bash
jq -c --arg ip 203.0.113.7 --arg from 2026-09-14T06:00:00Z --arg to 2026-09-14T09:00:00Z 'select(.request.client_ip == $ip and .ts >= ($from | fromdate) and .ts < ($to | fromdate)) | {time: (.ts | todate), status, uri: .request.uri, ua: .request.headers["User-Agent"][0], ray: .request.headers["Cf-Ray"][0], country: .request.headers["Cf-Ipcountry"][0]}' /tmp/access.jsonl
```

`/tmp/access.jsonl` is a copy of the personal data. Delete it when you are done.

## 7. CI and the image registry

`.github/workflows/deploy-backend.yml` builds the image to GHCR and rolls the
container over SSH. GHCR rather than a dedicated registry because it adds no
account, no vendor and no bill: the code is already on GitHub, CI already runs
there, and the push authenticates with the built-in `GITHUB_TOKEN`.

Before anything builds, its `migrations` job reads the revision `cp-backend`
runs (the image's `org.opencontainers.image.revision` label) over SSH and checks
the new migrations against it: a migration golang-migrate would skip, or a boot
that would fail, stops the deploy there. See
[Migrations](../../apps/backend/docs/migrations.md).

### Where the secrets live

**The repository's Actions secrets, and nowhere else.** The box used to be the
only copy: `.env` was edited over ssh, nothing else knew what was set, a rebuild
started from a blank file, and a typo was found by the stack failing to come up.

Every deploy now renders the box's env files with `render-env.sh` and copies
them over. Three files, because `env_file` is all-or-nothing and a shared one
would hand the TLS proxy the secret that mints click sessions:

| File | Who reads it | Which secrets |
|---|---|---|
| `.env` | compose itself, to fill `docker-compose.yaml` | the `${NAME}` values there |
| `.env.caddy` | Caddy | the `{env.NAME}` values in the Caddyfile |
| `.env.backend` | the backend | the `env://NAME` anchors in `backend.yaml` |

Each file is derived from the file that reads it, so **adding a secret is two
steps**: create it in *Settings → Secrets and variables → Actions*, and name it
in the one config line that uses it. Nothing in the workflow, the script or the
Makefile learns about it, and no secret is named anywhere in the workflow.

Two things follow from Actions secrets being write-only:

- **A name is all the GitHub UI shows.** What each one is for is written in
  `.env.example`, which holds no values.
- **They cannot be read back.** Keep a copy in a password manager. The deploy
  also leaves the outgoing files as `.env.previous` on the box, which is what
  gets a dropped secret back.

`make env-preview` renders all three from invented values, to check their shape
without holding a real secret.

The deploy itself needs three more, which no service config names and which
therefore reach no file on the box — `render-env.sh` excludes them:

- `VPS_HOST` — the droplet's IP
- `VPS_USER` — `deploy`
- `VPS_SSH_KEY` — private key whose public half is in `deploy`'s `authorized_keys`.
  Excluded by name as well: writing it into a file a container reads would hand
  a container breakout the machine.

`bootstrap.sh` generates that keypair at `~/.ssh/clickplanet_ci`, installs the
public half on the box, and prints the exact commands to set all three:

```bash
gh secret set VPS_HOST    --body 'YOUR_DROPLET_IP'
gh secret set VPS_USER    --body 'deploy'
gh secret set VPS_SSH_KEY < ~/.ssh/clickplanet_ci
```

The workflow builds **two** images: the backend, and Caddy with the
`caddy-dns/cloudflare` plugin from `caddy/Dockerfile`. Both go to GHCR and the
droplet only ever pulls — linking Caddy with that plugin pulls in certmagic,
quic-go, smallstep, otel and the AWS SDK, which is minutes of CPU and enough
memory to OOM a 1 GB box mid-deploy.

Both GHCR packages must be set to **Public** after their first build, not just
the backend one.

`caddy/Caddyfile` is read from the checkout, so editing it needs no rebuild.
The deploy does this after `git pull`:

1. `caddy validate` on the new file, in a throwaway container. A bad file fails
   the deploy here, and the live Caddy keeps its old config.
2. `docker compose up -d backend`, with `--force-recreate` when the pull changed
   `backend.yaml`. This starts postgres and redis first if they need it.
3. `docker compose up -d --no-deps` for every other service. `--no-deps` keeps
   this step away from the backend.
4. `caddy reload` in `cp-caddy`. This keeps open connections. It does nothing
   if the config did not change.

Steps 2 and 3 start `cp-backend` once per deploy. Before 2026-10-26 the deploy
ran `up -d`, then a second `--force-recreate` of the backend when `backend.yaml`
changed. When the image changed too, the second recreate killed the first new
container 0.7 s into its boot. A boot runs each module's migrations, and a
container killed mid-migration can leave `schema_migrations` dirty: the next
boot then refuses to start, in a restart loop.

The reload is needed because `up -d` does not recreate Caddy when only the
Caddyfile changed. Compose mounts the `caddy/` directory, not the file: `git
pull` writes the file as a new inode, and a single-file mount keeps the old one
until the container is recreated. On 2026-09-16 that kept a CORS fix out of
production until someone ran `--force-recreate` by hand.

To apply a Caddyfile edit by hand on the box:

```bash
docker compose exec caddy caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
docker compose exec caddy caddy reload --config /etc/caddy/Caddyfile --adapter caddyfile
```

Changing `caddy/Dockerfile` means waiting for CI to publish a new image.

**One-time after the first successful build:** a new GHCR package is created
private even when the repo is public. Open
`https://github.com/users/raphoester/packages/container/clickplanet-backend/settings`,
set visibility to **Public**, and link it to the repo. The droplet can then
`docker pull` anonymously — no registry credentials on the box at all. If you'd
rather keep the package private, generate a read-only PAT with `read:packages`
and run `docker login ghcr.io` once as `deploy`.

Workers Builds deploys the frontend itself on push; no workflow needed.

## 8. Live chat

Chat is always on. The API serves `/chat.v1.ChatService/`, `ListenForEvents`
included, and Caddy already forwards it. `SendMessage` needs a
click token that names an account, so a sender first passes Turnstile, and the
server picks the name: a username, or `guest_` and the account's code. The
things that keep it usable are all config:

| Knob | Where | Default here |
|---|---|---|
| Per-IP throttle | `chat.rateLimiter` | one message per 3s, 5 in hand |
| Cutting someone off | `chat.blockedIPs` | CIDRs, `203.0.113.7/32` for one address |
| Message log retention | `chat.storage.retention` | 30 days |
| Moderation history (mutes, unmutes, removals with the removed text) | `chat.storage.moderationRetention` | 90 days |
| An operator's renames | `player.renameRetention` | 90 days |
| Address hash salt | the `CHAT_TAG_SALT` Actions secret | generated by `bootstrap.sh` on a fresh box |

**The salt no longer names anybody.** A sender is shown by its username, or by
`guest_` and a random code its account keeps, never by its address. The salt
only hashes an address in memory, so the roster can cap how many accounts one
address shows; the hash never leaves the server. `bootstrap.sh` still writes
one on a fresh box, and leaving it empty is harmless: the API generates one at
boot. To set it:

```bash
openssl rand -hex 16 | gh secret set CHAT_TAG_SALT --repo raphoester/clickplanet
```

Then redeploy. The deploy recreates the backend by itself when `backend.yaml`
changed; for a secret-only change, run the *deploy backend* workflow by hand.

**The chat messages hold personal data.** One row per message in `chat.messages`,
with the sender's IP beside their text. `chat.storage.retention` (30 days) is a
policy decision, not a cache size: an hourly prune deletes older rows. Shorten
it if you would rather hold less. A message that cannot be written to postgres
is refused, not broadcast: the table is the audit trail.

Anything in `backend.yaml` can also be overridden from the `environment:` block
instead — `cfgutil` reads env vars with `.` as the nesting delimiter, so the key
is the config path verbatim, which is how `CHAT_TAG_SALT` reaches
`player.tagSalt`. The variable kept the chat's name when the tag moved to the
player module.

## 9. Postgres

The tile map, the ledger and the chat are kept in the `postgres` service, on the
`pg_data` volume, and so are the antibot's bans and evidence. The API loads them
at boot, writes what changed every second (the evidence every minute), and
once more on a clean shutdown; each chat message is written before it is
broadcast, and each ban before the call that passed it returns. It is published on `127.0.0.1:5432` only: the backend and the box
itself reach it, the internet does not. Each backend module keeps its tables in a schema of its own (`planet`
for the tile map and the ledger, `antibot` for bans and evidence, `chat` for the
messages) and migrates it at boot. The API refuses to start without postgres.

**The password is the `POSTGRES_PASSWORD` Actions secret**, which reaches both
`.env` and `.env.backend`. `bootstrap.sh` generates one on a fresh box; push it
to the Actions secrets before the first deploy.
Without it, `docker compose up` refuses to start. Never change it: postgres reads it only when `pg_data` is empty, so a
new value locks the API out of the existing data.

How many tiles it holds, and how many of each act the ledger keeps (take, strike, spread, enclose, bomb, shield):

```bash
docker compose exec postgres psql -U clickplanet -c "select count(*) from planet.tiles"
docker compose exec postgres psql -U clickplanet -c "select kind, count(*) from planet.ledger_events group by kind"
```

A psql shell: `docker compose exec postgres psql -U clickplanet`.

From the box itself, any client reaches it at `127.0.0.1:5432` with the
`POSTGRES_PASSWORD` from `.env`. Write `127.0.0.1`, not `localhost`: only IPv4
is published, and `localhost` can resolve to `::1` first. From your laptop,
through an SSH tunnel:

```bash
ssh -N -L 5432:127.0.0.1:5432 deploy@YOUR_IP
```

### Backups

**Nothing is backed up yet.** All state is in postgres. For a copy by hand:

```bash
docker compose exec postgres pg_dump -U clickplanet -n planet clickplanet > planet-$(date +%F).sql
docker compose exec postgres pg_dump -U clickplanet -n antibot clickplanet > antibot-$(date +%F).sql
docker compose exec postgres pg_dump -U clickplanet -n chat clickplanet > chat-$(date +%F).sql
```

DigitalOcean's droplet backups (+20% of the droplet price, so ~$1.20/mo) cover
the whole disk if you would rather not think about it.

A droplet set up before 2026-09-15 still has the `vps_tile_state` volume, with
the `.imported` files of the first postgres boot, and a nightly cron that tars
it. Nothing reads them. `chat.log.imported` holds personal data. To remove both,
as `deploy`, once the backend runs without the mount:

```bash
crontab -l | grep -v 'vps_tile_state\|tiles-\*' | crontab -
docker volume rm vps_tile_state
rm -f ~/backups/tiles-*.tar.gz
```

## 10. Redis: the events between modules

The backend's modules tell each other what happened over Redis Streams, in the
`redis` service, on the `redis_data` volume (append-only file, fsync every
second). One stream per kind of event (`events:planet.v1.TilesTaken`, …), one
consumer group per subscriber. Nothing publishes a port: only the backend
reaches it, over the compose network. The API refuses to start without it.

**The password is the `REDIS_PASSWORD` Actions secret**, which reaches both
`.env` (the server's `--requirepass`) and `.env.backend` (each module's
`redis.password`).
`bootstrap.sh` generates one on a fresh box; on a box set up before, create it
before the deploy that brings Redis:

```bash
openssl rand -hex 32 | gh secret set REDIS_PASSWORD --repo raphoester/clickplanet
```

Without it, `docker compose up` refuses to start. Unlike postgres it can change:
Redis reads it at each start, so a new value takes effect once both restart.

`maxmemory` is 64 MB with `noeviction`: a full Redis refuses new events rather
than drop unread ones. A stream is trimmed every minute down to what its
slowest subscriber has not handled, so it stays small while every subscriber
keeps up; `redis.maxLen` (100k) caps one that stops.

Each module of `backend.yaml` has its own `redis` block, and all of them name
the same server. A subscriber renamed or removed in a release leaves its
consumer group behind, which holds its stream at `redis.maxLen`. Destroy it once
the release is out:

```bash
docker compose exec redis redis-cli XGROUP DESTROY events:<type> <old subscriber>
```

An event a subscriber failed `redis.maxDeliveries` times (8, about four
minutes of retries) is moved to `events:dead` and counted in
`events_dead_total`. To read them:

```bash
docker compose exec redis redis-cli XRANGE events:dead - +
```

How far behind each subscriber is (`events_lag`, `events_pending`), and what a
handler refused (`events_failed_total`), are on the metrics endpoint:

```bash
docker compose exec backend wget -qO- localhost:8080/metrics | grep ^events_
```

## 11. Operator tools

`httpServer.consoleBindAddress` serves the backend's operator services
(`planet.v1.AdminService`, `player.v1.AdminService`, `chat.v1.AdminService`, `support.v1.AdminService`,
`clips.v1.AdminService`, `gamemaster.v1.AdminService`) on `127.0.0.1:8081`, inside the container. They are
not behind Caddy and have **no authentication**: loopback is their whole
protection, so a non-loopback address refuses the boot. Reach them from the box
with `docker compose exec`. They are ordinary Connect RPCs, so a request is a
JSON POST to `/<package>.<Service>/<Method>`.

This is the **console listener**. The same services are also served on the
**admin listener**, for the admin page: see below. The console stays: scripts on
the box call it with no session, and the clips job reads its replays there.

### The admin listener (the admin page)

```
backoffice.clickplanet.lol → api.clickplanet.lol/<package>.v1.AdminService/* → Caddy → backend:8083 → the admin gate → the admin service
```

- **Two apps, two sessions, one account base.** An operator is a game account
  flagged `operator`. The admin page has a sign-in of its own: Google only, with
  its own Google client, and it opens an admin session, `cp_admin`. That session
  lasts 12 hours, is never extended, and is `SameSite=Strict`, host-only on
  `api.clickplanet.lol`. The game's `cp_sid` never opens the admin page. Signing
  out of one leaves the other open.
- **Only an operator gets an admin session.** The Google account must be one the
  game account already signed in with: the sign-in finds the account by that
  identity. It never makes an account, never links one, and never joins by email.
  Anybody else is refused at sign-in (`permission_denied`).
- **Only the admin page may call** (`auth.admin.origin`, from `ADMIN_ORIGIN` in
  `env.public`). A call from any other origin, or with none, is
  `permission_denied` before anything is read. A script on the box uses the
  console listener above.
- **Then the gate asks auth who calls**, except for the sign-in calls (start,
  complete, sign out): a live admin session of an account still flagged
  `operator`. Unsetting the flag ends a session already open. No admin session is
  `unauthenticated`; anybody else is `permission_denied`. Each refusal is logged:
  `journalctl CONTAINER_NAME=cp-backend | grep "admin call refused"`.
- **Every call that passes is logged** with its operator's account id, what it
  asked and how it ended, reads included:
  `journalctl CONTAINER_NAME=cp-backend | grep "admin call"`. The audit lines
  (`admin ban`, `admin chat mute`, …) say what the call did.
- The port is on the Docker network only, never published.
- The page is `apps/backoffice`, a Cloudflare Worker of its own (`clickplanet-backoffice`).
  It asks `auth.v1.AdminService/WhoAmI` first, so a refused page says why:
  not signed in, or not an operator.
- **Every tool in this section is on the page too**, in its burger menu:
  Players (find, ban, unban, revert, inspect, mute, unmute, grant charges), the Map
  page (replay) and the Ops pages (titles, names). Each asks before it changes anything, and a revert runs its dry run
  first. The commands below stay for scripts on the box.

### Connect Claude (the connector)

Claude can call every operator tool, from the Claude app on a phone too, as a
claude.ai **custom connector**. There is no key to keep and no token to paste:

1. Make your account an operator and sign in on the admin page once (below).
2. On claude.ai (the web or the desktop app): Settings → Connectors → **Add custom
   connector**. URL: `https://api.clickplanet.lol/mcp`. Leave the OAuth fields
   empty: Claude registers itself.
3. Claude opens a page that sends you to `backoffice.clickplanet.lol/connect`.
   Sign in with Google if asked, check it says **Claude** and **claude.ai**, and
   click **Allow**.
4. In the connector's settings, set the tools that change something to **Needs
   approval**. The read tools (top players, inspect, notes, reports, …) are
   marked read-only.

The connector then works wherever you use Claude, the iPhone app and Claude Code
on the web included. Its access token renews itself every hour, and its refresh
token lasts 90 days from its last use.

```
Claude (Anthropic's servers) → api.clickplanet.lol/mcp → Caddy → backend:8083 → the MCP endpoint → the admin gate → the admin service
```

- **Each tool is an admin method**, and its comment in `admin.proto` is what
  Claude reads. A method added to an `admin.proto` is a tool after the next deploy.
  The deprecated methods and the hidden ones (`tools.Hidden`: the big reads and
  the clips job's writes) are not offered.
- **A refresh token traded twice ends its connection**: somebody holds a copy.
  Claude then asks you to connect again.
- **Every call goes through the admin gate** with the connector's token, so it is
  logged like the page's, with `client=Claude`:
  `journalctl CONTAINER_NAME=cp-backend | grep "admin call"`. Each approval is
  logged too: `grep "admin connection approved"`.
- **Only Claude's callbacks can receive a code** (`auth.connector.redirectUris`),
  so a page that registers itself is never let in, whoever clicks Allow.
- **To disconnect**, remove the connector in claude.ai. To cut every connection
  at once, take the account's operator flag away; or delete its tokens:

  ```bash
  docker compose exec postgres psql -U clickplanet -c \
    "DELETE FROM auth.admin_tokens WHERE account_id = '<account_id>'"
  ```
- **Cloudflare is in front of `api.clickplanet.lol`.** If adding the connector
  fails with no page to sign in, look in Security → Events for a challenge or a
  bot block on `/mcp`, `/oauth/*` or `/.well-known/*`, and skip those paths: Claude
  calls them from Anthropic's servers, with no browser to solve a challenge.

### The admin Google client

The admin page signs in with a Google OAuth client of its own, "ClickPlanet admin",
in the same Google Cloud project as the game's. Its redirect URI is
`https://backoffice.clickplanet.lol/auth/callback`. Its client id is in `backend.yaml`
(`auth.admin.google.clientId`), and its secret is the repository secret
`ADMIN_GOOGLE_CLIENT_SECRET`. **Without that secret the backend refuses to boot**:
an admin page with an origin needs its Google client whole.

### Make an account an operator

On clickplanet.lol, sign in or link with **the Google account you will use on the
admin page**. Then find your account id: it is `accountId` in the answer of
`GetMe`, in the network tab, or by your username:

```bash
docker compose exec postgres psql -U clickplanet -c \
  "SELECT account_id, name FROM player.profiles WHERE name = 'YourUsername'"
docker compose exec postgres psql -U clickplanet -c \
  "UPDATE auth.accounts SET operator = true WHERE id = '<account_id>'"
```

Then sign in on backoffice.clickplanet.lol with that Google account.

Two steps, for the reason the crown has two (see the player module's admin flag):
a name can change hands, an id cannot. `operator = false` takes it back, and
ends any admin session at once. The flag is not the chat crown:
`player.profiles.admin` stays a display flag.

### Delete an account at once

The game keeps an account its player deleted for 30 days, so a sign-in can bring
it back. The privacy policy promises to delete it at once when its player emails
from the address it signed in with. Find the account by that address, check its
deletion was asked for (`deletion_requested_at` is set; if it is not, ask the
player to press Delete account first), then move the mark past the 30 days:

```bash
docker compose exec postgres psql -U clickplanet -c \
  "SELECT account_id, provider, deletion_requested_at FROM auth.identities
   JOIN auth.accounts ON accounts.id = identities.account_id
   WHERE lower(email) = lower('player@example.com')"
docker compose exec postgres psql -U clickplanet -c \
  "UPDATE auth.accounts SET deletion_requested_at = now() - interval '31 days'
   WHERE id = '<account_id>' AND deletion_requested_at IS NOT NULL"
```

The purge runs every hour (`auth.deletion.interval`) and deletes it with
everything every module keeps about it, as it would on day 30.

### Reconcile the players' titles

Makes every player's titles what the rules give it, no more and no less. Run
it **after a deploy that adds a title or changes a rule**: it grants what is
now earned and revokes what no longer is. Between such deploys there is
nothing to run, since titles are granted as players take tiles.

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{}' http://127.0.0.1:8081/player.v1.AdminService/ReconcileTitles
```

- The answer is `{"granted":N,"revoked":M}`, in titles. `{}` means nothing changed.
- **Guests hold no title**: only a signed-in account earns one, so a run
  revokes any title a guest still holds.
- **Running it twice is harmless**: the second run changes nothing. A title
  kept keeps the date it was first earned. A failed run is simply run again.
- It reads 500 players at a time and asks auth about each page at once.
- Every call is logged: `journalctl CONTAINER_NAME=cp-backend | grep "admin title reconciliation"`.

### Give a player charges

Gives one account a refill, a bomb, enclosures or spread clicks, as a box
would. Send any of them together:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"accountId":"0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10","refill":true,"bomb":true,"enclosures":3,"spreadClicks":8}' http://127.0.0.1:8081/planet.v1.AdminService/GrantCharges
```

- The account id of a username is in postgres:
  `docker compose exec postgres psql -U clickplanet -c "SELECT account_id FROM player.profiles WHERE name = 'TheUsername'"`
- **The caps hold**: one refill, one bomb, 3 enclosures and 8 spread clicks at
  most. `before` and `after` in the answer say what the account holds, so you see
  what fit.
- The player sees it when the page loads again.
- A bad account id or a grant of nothing shows as `server returned error: HTTP/1.1 400`.
- Every call is logged: `journalctl CONTAINER_NAME=cp-backend | grep "admin charge grant"`.

### Get a replay for a clip

The map as it was at `since`, and every act on it until `until` (unset: now). The
backend's `go run ./cmd/clips fetch` sends this over SSH and saves the answer, which
the frontend's `npm run clip` turns into a video:

```bash
docker compose exec -T backend wget -qO- --header 'Content-Type: application/json' --post-data '{"since":"2026-10-06T00:00:00Z","until":"2026-10-07T00:00:00Z"}' http://127.0.0.1:8081/planet.v1.AdminService/GetReplay > replay.json
```

- **It reads the ledger in memory**: no further back than 72 hours.
- A day is a few MB. It names no player.
- A `since` that is not before `until` shows as `server returned error: HTTP/1.1 400`.

### Find, ban and revert one player

For a pattern you see on the map and no watchdog catches. A player is a
**scope**: the address over IPv4, the /64 over IPv6.

Who painted the `ps` flag on Israel's ground, held or painted over since,
latest take first (`limit` is 20 when left out; leave out `areaCountryId` for
the whole map):

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"flagCountryId":"ps","areaCountryId":"il"}' http://127.0.0.1:8081/planet.v1.AdminService/FindPlayers
```

Who took the most tiles, over every flag and the whole map: most takes first,
then most tiles held (`limit` is 20 when left out):

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{}' http://127.0.0.1:8081/planet.v1.AdminService/TopPlayers
```

Each player has:

- `scope`, `firstAt`, `lastAt`, `activeFor` (`lastAt` minus `firstAt`)
- `accountId`: the account its click token named. Each account behind one address
  is a row of its own; a row with no `accountId` is the takes made with no account
- `tiles`: tiles it still holds — its take is the tile's latest and the paint is
  still there
- `takes`: every act that took or cleared a tile, held or painted over since; a
  tile taken twice counts twice, a bomb counts once, and a click with a spread or
  an enclose counts twice (the click, then the bonus). A click a shield stopped
  and a shield placed count nothing
- `tilesPerMinute` and `takesPerMinute`: each over `activeFor`, 0 for a single take
- `banned`/`bannedUntil`/`offence` when a ban is running

**High `takes` and `tiles` near zero is a bot being painted over as fast as it
paints.** These tools read the takes of the last 72h (`ledger.retention`), held
in memory, and they survive a restart. Memory holds at most 4M takes
(`ledgerStorage.maxTakes`); a busier stretch drops the oldest first and logs
`the ledger is full`. Postgres keeps every act for good in
`planet.ledger_events`, but drops its address once it leaves memory.

Ban first, or the player repaints behind the revert. Leave out `duration` to
take the ladder's step (24h, 7 days, 3 years); it counts as an offence either
way. An address is banned as its scope, which drops every account behind it. An
`accountId` is banned alone, from any address; send `scope` or `accountId`, not
both:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"scope":"203.0.113.7"}' http://127.0.0.1:8081/antibot.v1.AdminService/BanPlayer
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"scope":"2001:db8:1:2::/64","duration":"3600s"}' http://127.0.0.1:8081/antibot.v1.AdminService/BanPlayer
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"accountId":"0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"}' http://127.0.0.1:8081/antibot.v1.AdminService/BanPlayer
```

Ban the scope when the player is on a guest account: a guest drops its account
with a new cookie.

`"enforced":false` in the answer means the rule `bans.enforce` is off: the
ban is kept but refuses nothing. With it on, planet refuses the player a moment
after the answer, once the antibot's command reaches it. The three ban calls are
the antibot's (`antibot.v1`). To lift a ban, see [Unban a player](#unban-a-player).

Then revert, dry run first:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"scope":"203.0.113.7","dryRun":true}' http://127.0.0.1:8081/planet.v1.AdminService/RevertPlayer
```

- `accountId` instead of `scope` reverts that account's takes from every address,
  and leaves the other accounts on its address alone.
- `touched` is every tile the player took; `held` is those it still holds. Only
  `held` tiles change. A tile somebody took since stays theirs.
- Each goes back to what it held before the player's current run on it, or to
  nobody. When another player retook the tile in between, it goes back to that
  player's paint, not further: player il→ps, other ps→de, player de→ps gives
  `de`.
- Its bombs are undone too: each tile a bomb of the player cleared goes back to
  the flag it wore, while it is still empty. They count in `touched`. So are the
  tiles its spreads and enclosures took. Its shields and the shields it struck
  are not put back.
- Paced, 256 tiles every 50ms, each tile an ordinary update on the live stream, so
  open tabs repaint, the toll sees the new counts, and the next flush writes it to postgres.
- A second run answers zeros: a reverted player has nothing left to revert.
- Every ban and revert is logged: `journalctl CONTAINER_NAME=cp-backend | grep "admin ban\|admin player revert"`.

### Unban a player

For a ban that was a mistake: a rule read a person as a bot, or you banned the
wrong player. It ends the ban now, or forgets a ban that already ended. There is
no restart and no SQL:

```bash
docker exec cp-backend wget -qO- --header 'Content-Type: application/json' --post-data '{"accountId":"0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"}' http://127.0.0.1:8081/antibot.v1.AdminService/UnbanPlayer
docker exec cp-backend wget -qO- --header 'Content-Type: application/json' --post-data '{"scope":"203.0.113.7"}' http://127.0.0.1:8081/antibot.v1.AdminService/UnbanPlayer
```

- **Fix the rule first.** The unban does not change what the watchdogs hold. If
  a rule still reads the player `certain`, the jury bans it again on its next
  click, at the earliest 5 minutes after the last ban
  (the rule `bans.reflagInterval`).
  [`InspectPlayer`](#see-how-close-the-antibot-is-to-one-player) shows which
  rule it was. Change the rule ([Change the antibot's rules](#change-the-antibots-rules)), then unban.
- **The ban's offence is forgotten**: the next ban takes the same step of the
  ladder (24h for a first offence). This works after the ban ended too, so a
  player banned by mistake yesterday does not get 7 days at the next flag.
- **One call forgets one offence**, the latest. An older offence still counts;
  send the call again to forget it too. The answer gives the offence that was
  forgotten. A player with no offence left answers `not_found`.
- **A guest that the jury banned is banned on its account and on its scope.**
  Send two calls, one with `accountId` and one with `scope`. `InspectPlayer` with
  the `accountId` gives the scope of its latest click. A signed-in player is
  banned on its account only. Send `scope` or `accountId` in one call, not both.
- The answer is the ban that was lifted: `offence`, and `bannedUntil`, when it
  would have ended.
- A player with no running ban is refused: `server returned error: HTTP/1.1 404`.
  A bad scope or account is refused with `400`. While `antiBot.enabled` is off
  the antibot has no service, and every call is a `404` too.
- It is in postgres when the answer comes, so a restart keeps the player
  unbanned, and planet admits it a moment later.
- Every call is logged: `journalctl CONTAINER_NAME=cp-backend | grep "admin unban"`.

### See how close the antibot is to one player

The `antibot ban` log line is only written when a ban fires. To see where a
player stands before that, inspect its scope (an address is read as its scope),
or its `accountId`, which is read on the address of its latest click. It changes
nothing and is not logged:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"scope":"203.0.113.7"}' http://127.0.0.1:8081/antibot.v1.AdminService/InspectPlayer
```

- `readings` has one entry per watchdog: `level` is `clear`, `suspect` or
  `certain`, and `evidence` is the rule and its numbers, as the ban line writes
  them. A `clear` watchdog has no evidence. A verdict older than the rule
  `jury.suspicionWindow` reads `clear`.
- `suspects` against `minSuspects`, and `guilty`: what the jury would decide if
  the player clicked now. One `certain` is enough alone.
- `clicks`, `activeFor`, `longestGap`, `lastClickAt`, `topCountry`: the same
  summary the ban line carries.
- `banned`, `bannedUntil`, `offence`, `flags` when a ban is running, enforced or not.
- `"tracked":false` means the jury has not seen the scope in
  `antiBot.jury.trackWindow`: it is not clicking now, or not from this scope.
- A bad scope is refused: `server returned error: HTTP/1.1 400`. With `antiBot.enabled` off the antibot has no service: `404`.

### Change the antibot's rules

Every bound the antibot judges with is a rule of a set kept in postgres
(`antibot.rule_sets`), not in `backend.yaml`. Edit them on the backoffice: Ops →
Anti-bot rules. A save of the set that plays now takes over at once; a save of
another set plays when planet's schedule plays it. Either way the antibot then
logs `antibot rules in force` with its values.

- The antibot plays the set named like the planet rule set in force, and
  `default` when it has no set of that name. For the Final Battle, planet plays
  `rush`: make an antibot set `rush` (a copy of `default`) with the crowd it
  needs, `cohort.certainMembers` 50, **before 21:00**. While planet plays `rush`,
  a save of `rush` is refused, like any set that plays.
- To turn a watchdog off, set `"enabled": false` in its part of a set the
  schedule plays later. The jury then reads it as clear, and it keeps watching,
  so it reads again at once when turned on.
- A set any value of which cannot be judged with is refused, with every reason.
- Every save is logged: `journalctl CONTAINER_NAME=cp-backend | grep "admin antibot rule set"`.

From the console, the sets and the one playing:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{}' http://127.0.0.1:8081/antibot.v1.AdminService/GetRules
```

### Mute a player in the chat

A muted player keeps playing the map but can neither post nor react. Find its
account in the last messages, with the name the chat shows:

```bash
docker compose exec postgres psql -U clickplanet -c "select m.account_id, coalesce(p.name, 'guest_' || g.code) as name, m.text from chat.messages m left join player.profiles p using (account_id) left join player.guest_codes g using (account_id) order by m.seq desc limit 20"
```

Then mute it. Leave out `duration` for one hour:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"accountId":"<account_id>","duration":"3600s"}' http://127.0.0.1:8081/chat.v1.AdminService/Mute
```

- **The network is muted too**: the address of the player's latest message, as
  its /64 over IPv6 and exactly over IPv4. A new guest from the same network is
  muted, so a private tab does not get around it. The answer is that network,
  `scope`, and `mutedUntil`. `scope` is empty when the player never posted, and
  then only the account is muted.
- An IPv4 address can be a carrier's, shared by strangers: they are muted for
  as long too.
- Everyone in the chat sees "<name> has been muted for one hour", with the
  real duration, a moment after the answer. If the line does not come, the mute
  still holds: `journalctl CONTAINER_NAME=cp-backend | grep AccountMuted` shows why.
- A muted player's post or reaction is refused with the time the mute ends.
- A second mute does not shorten the first: the one that ends last holds.
- `duration` is whole seconds (`"86400s"` is a day). A bad account or duration
  is refused: `server returned error: HTTP/1.1 400`.
- Every call is logged: `journalctl CONTAINER_NAME=cp-backend | grep "admin chat mute"`.
- To see whether a player is muted, and until when (nothing set when it is not;
  `mutedAccountId` is another account when its network holds it):

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"accountId":"<account_id>"}' http://127.0.0.1:8081/chat.v1.AdminService/GetMute
```

- To end a mute early, unmute the account it was given to. Every mute given to
  it ends now, its network's too; `404` is no mute of its own. Logged as
  `admin chat unmute`:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"accountId":"<account_id>"}' http://127.0.0.1:8081/chat.v1.AdminService/Unmute
```

### Read what players sent

A player sends a suggestion or a bug report from Feedback, in Settings. Read the newest 100:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{}' http://127.0.0.1:8081/support.v1.AdminService/ListNotes
```

- `{"since":"2026-10-11T00:00:00Z"}` leaves out what was sent before, and
  `{"limit":500}` asks for more: 500 at most.
- `{"kind":"NOTE_KIND_BUG"}` reads the bug reports alone, and
  `{"kind":"NOTE_KIND_SUGGESTION"}` the suggestions.
- Every note has a `context` and a `userAgent`. `build` is the bundle the page
  ran, such as `play-RxjtzdfS.js`: compare it with the name the site serves now
  to see an old tab. `connectionDown` says the page had lost the server.
  `gpuRenderer` and `gpuVendor` name the graphics card, and `contextLost` says
  the globe had lost its WebGL context: that is a black globe.
- Each note has its `accountId`. To see the name the game shows for it:

```bash
docker compose exec postgres psql -U clickplanet -c "select coalesce(p.name, 'guest_' || g.code) as name from (select '<account_id>'::uuid as account_id) a left join player.profiles p using (account_id) left join player.guest_codes g using (account_id)"
```

- A note loses its account after 90 days (`support.retention`), and at once
  when its account is deleted. The text stays, and `accountId` is then empty:
  nothing says who sent it. The note keeps its `context` and `userAgent`.
- One address sends three, then one a minute (`support.rateLimiter`), and ten
  suggestions and bug reports a day, as does one account (`support.noteLimiter`).
- A note lists its `attachments`: each has a `contentType`, a `sizeBytes` and a
  `url`. **Open the `url` in a browser**: it is good for one hour
  (`support.attachments.linkTTL`), so run the command again for a fresh one.
  Every file a note lists was in the bucket when the note was kept. To print
  the links alone:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"kind":"NOTE_KIND_BUG"}' http://127.0.0.1:8081/support.v1.AdminService/ListNotes | jq -r '.notes[] | select(.attachments) | .text, (.attachments[] | "  \(.contentType) \(.url)")'
```

- A note keeps its files when it loses its account, as it keeps its text.

### Read the reports of players

A player reports another from the player's card: a reason, and sometimes a text
and the chat message. **A report does nothing by itself.** Read the newest 100:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{}' http://127.0.0.1:8081/support.v1.AdminService/ListReports
```

- `since` and `limit` work as for the notes. `{"openOnly":true}` leaves out the
  reports already decided.
- Each report names two accounts, with the name the game shows for each now:
  `reporterAccountId` and `reportedAccountId`. A name is empty when the account
  can no longer be named.
- `reason` is `REPORT_REASON_CHEATING`, `REPORT_REASON_CHAT_ABUSE`,
  `REPORT_REASON_BAD_NAME` or `REPORT_REASON_OTHER`.
- **To act**, give `reportedAccountId` to the tools above: `InspectPlayer` and
  `BanPlayer` for a cheater, `Mute` for the chat.
- A report from a chat message has its `messageId`. To read the message, removed
  or not:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"messageId":"<message_id>"}' http://127.0.0.1:8081/chat.v1.AdminService/GetMessage
```

- To remove it for everyone, at once. It stays in its place and reads "This
  message has been deleted", in the chat and in every quote; nobody can react to
  it or answer it. The row stays, as evidence, until the retention:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"messageId":"<message_id>"}' http://127.0.0.1:8081/chat.v1.AdminService/RemoveMessage
```

- Then close the report: `REPORT_OUTCOME_ACTED` when you acted, or
  `REPORT_OUTCOME_DISMISSED`. The comment is optional. A second decision
  replaces the first:

```bash
docker compose exec backend wget -qO- --header 'Content-Type: application/json' --post-data '{"reportId":"<report_id>","outcome":"REPORT_OUTCOME_ACTED","comment":"removed the message"}' http://127.0.0.1:8081/support.v1.AdminService/DecideReport
```

- Every removal and every decision is logged:
  `journalctl CONTAINER_NAME=cp-backend | grep -E "admin chat message removal|admin report decision"`.

- One account reports one player once a day (UTC). Many reports of one player
  are many accounts, or many days.
- A guest account is free to make. Do not count reports: read them.
- A report is deleted after 90 days, and at once when the reporter or the
  player reported is deleted.

## 12. Photos and videos on a note

On in `backend.yaml` (`support.attachments.enabled: true`). A player adds up
to 10 photos or videos to a suggestion or a bug report. They are not kept on
the droplet: its disk is 25 GB, and you read notes on a loopback listener, where
no browser can open a video. The page sends each file straight to an S3 bucket,
on a link the backend signs, then sends the note naming them. The backend reads
each file back from the bucket before it keeps the note, and `ListNotes` gives
you a link to each.

`backend.yaml` names a Cloudflare R2 bucket, `clickplanet-media`: R2 is free up to 10 GB, has no
charge for downloads, and is on the account that already serves the site. **It holds two modules' files**: the
support notes' photos and videos at its root, and the clip videos the operator uploads on the backoffice's Videos
page under `clips/videos/` (`clips.videos` in `backend.yaml`, the same key and secret; see the backend's
[Clip videos](../../apps/backend/docs/clip-videos.md)). **Any S3-compatible bucket works**: for DigitalOcean Spaces
($5 a month for 250 GB), change `endpoint` to `https://<region>.digitaloceanspaces.com` and `region` to
`us-east-1`, and do steps 2 and 3 in its control panel.

The first bucket, `clickplanet-support` (2026-10-14), held the notes' files alone. It was replaced on 2026-10-30 by
`clickplanet-media`, **without its files**, by choice: a note sent before that shows its files as gone.

1. Turn R2 on for the account in the dashboard (**R2 object storage**), then
   make the bucket. **Done on 2026-10-30**, in Western Europe:

   ```bash
   npx wrangler r2 bucket create clickplanet-media --location weur
   ```

2. Let the site and the backoffice upload to it. Without this rule the browser
   blocks every upload. **Done on 2026-10-30** too:

   ```bash
   printf '%s' '{"rules":[{"allowed":{"origins":["https://clickplanet.lol","https://backoffice.clickplanet.lol"],"methods":["PUT"],"headers":["content-type"]},"maxAgeSeconds":3600}]}' > /tmp/cors.json && npx wrangler r2 bucket cors set clickplanet-media --file /tmp/cors.json
   ```

3. In the dashboard, **R2 object storage → Manage API tokens → Create**: an
   **Object Read & Write** token for the `clickplanet-media` bucket alone. It
   shows an **Access Key ID** and a **Secret Access Key**, once.
4. Put the secret in the Actions secrets. `backend.yaml` already names it
   (`env://MEDIA_BUCKET_SECRET`). `gh` asks for it and hides what is pasted, in any shell:

   ```bash
   gh secret set MEDIA_BUCKET_SECRET --repo raphoester/clickplanet
   ```

5. In `backend.yaml`, write the Access Key ID in
   `support.attachments.bucket.accessKeyId` and `clips.videos.bucket.accessKeyId` (it is in every link the page gets,
   so it is not a secret), and deploy.
   **An empty key or secret refuses the boot, and the deploy does not check the
   boot**: set the secret before the deploy, or the backend restarts in a loop.
   With a new token, change both, then deploy.

To check it: the boot logs `support built ... attachments=true` and `clips built ... videos=true`, the Feedback
form in Settings shows **Add photos or videos**, a picture sent from it shows under its note in the backoffice, and a
video uploaded on the Videos page plays there.

- **The backoffice loads each file straight from the bucket**, so its
  Content-Security-Policy (`apps/backoffice/public/_headers`) names the
  bucket's host in `img-src` and `media-src`, and in `connect-src` for the videos it uploads. **With another bucket, change it
  there too**, or the backoffice shows none of the files.

- **A link is only good for the file it was signed for**: its type and its
  exact size. A player cannot use one to upload something else or something
  bigger than `support.attachments.maxBytes` (50 MiB).
- **This was tested on an S3 server, not on R2 itself.** If every upload
  answers 403, compare `region` and the key with the token.
- **The bucket holds 9 GiB at most** (`support.attachments.maxStoredBytes`),
  under R2's free 10 GB, so storage costs nothing. A file is counted from the
  moment its link is signed. Past it, the Feedback form shows no picker, and an
  upload is refused. To see what it holds:

  ```bash
  docker compose exec postgres psql -U clickplanet -c "select count(*), pg_size_pretty(sum(size_bytes)) from support.uploads"
  ```

- **Nothing deletes a file a note names**, not even when its note loses its
  account. Once those fill the 9 GiB, players can attach no more until you
  delete some or raise the cap (each GB past 10 costs $0.015 a month).
- **A file no note names is deleted after a day**
  (`support.attachments.keepUnsent`): a player who closed the form, or whose
  note was refused. Its room is free again.
- **One account and one address upload 100 files a day**
  (`support.uploadLimiter`), and send 10 notes a day.
- **The request fees are the one cost the app cannot cap**: R2 charges each
  write past a million a month ($4.50 a million), and an upload link works for
  10 minutes. Cloudflare has no spending limit on R2, so look at the bucket's
  operations in the dashboard if the bill moves.
- **Switch it off only once no note carries a file**: with no bucket,
  `ListNotes` fails on a note that does.
- The privacy page says Cloudflare stores these files. With another provider,
  change that line.

## 13. Battle teasers

A battle is teased in the game with cards: a background and words over it, kept per rule set by the backend's promo
module (see the backend's [Promo](../../apps/backend/docs/promo.md)). The operator uploads the backgrounds on the
backoffice's Promo page, **into `clickplanet-media` under `promo/backgrounds/`**, with the same key and secret as the
support files (`promo.backgrounds` in `backend.yaml`). Players load them by their plain URL on
`https://media.clickplanet.lol`, which serves that prefix and nothing else of the bucket.

1. **A WAF custom rule on the `clickplanet.lol` zone, before the domain**, so the bucket is never public for a minute:
   block `(http.host eq "media.clickplanet.lol" and (not starts_with(http.request.uri.path, "/promo/") or not
   http.request.method in {"GET" "HEAD"}))`. The support files at the bucket's root and the clip videos under
   `clips/videos/` stay readable only through the backend's signed links.
2. **Connect `media.clickplanet.lol` to `clickplanet-media`** (R2 → the bucket → Settings → Custom Domains). **Leave
   the bucket's `r2.dev` URL off**: the zone's rules do not apply to it, so it would serve every file of the bucket.
3. **A cache rule for `media.clickplanet.lol`**: edge and browser TTL of a year. A background's id is drawn once and
   its file never changes, so a URL can be kept for good; a background removed may still be served from the cache.
4. The upload needs nothing new: the bucket's CORS already lets `https://backoffice.clickplanet.lol` `PUT`.

To check it: `curl -sI https://media.clickplanet.lol/promo/does-not-exist` answers 404 (it reached the bucket), and
`curl -sI https://media.clickplanet.lol/anything-else` and `.../clips/videos/x` answer 403. The boot logs `promo built
... backgrounds=true`.

- **The pages load the backgrounds from that domain**, so the game's and the backoffice's Content-Security-Policy name
  `https://media.clickplanet.lol` in `img-src`.
- **The zone's Bot Fight Mode applies to that domain too**: it answers 403 to a headless Chrome on a GitHub runner, so
  the teasers job's renderer drops "Headless" from its user agent (the frontend's
  [Battle teasers, as posts](../../apps/frontend/docs/teasers.md)).
- **The pools and `max_connections`**: postgres runs with `max_connections=100`, postgres's own default, since
  2026-12-02 (`docker-compose.yaml`). The sum of the pools in `backend.yaml` stays 10 under it, for psql sessions
  (`cmd/api` tests it). **A new module adds its own pool, and never takes a connection from another module's.** From
  2026-11-11 to 2026-12-02 it was 42, and each new module took one from an older one to keep the sum under it: promo
  gave one to the bonuses module, support one to the vandal squad, the alerts one to the quizzes, progression one to
  the boxes, player one to the flags module, the antibot one to the shop, and missions one to the flag missions. Each
  has its own back since: promo, support, the alerts, the antibot and missions 2, player and progression 4, and the
  flag missions 1 of their own. The coins module came after, with 1 of its own (2026-12-02). **A deploy that changes `max_connections` recreates the postgres container**: a few
  seconds with no database, so every module's writes fail and are tried again. Send it at a quiet time.

## 14. Answering notes by email

The operator answers ideas and bug reports from the backoffice's Notes page, by email, and the players' replies come
back to the note (see the backend's [Support](../../apps/backend/docs/support.md#answering-a-note)). A mail no note
keeps (to `support@` itself, or to a note with no address any more) is forwarded to the operator's own mailbox. Four
parts on Cloudflare, two secrets, the operator's mailbox, and one order.

1. **Email Sending sends from `support@clickplanet.lol`.** `clickplanet.lol` is onboarded already (the sign-in codes
   come from `noreply@`), and the REST API takes any sender on an onboarded domain: nothing to add. The backend sends
   with `CLOUDFLARE_EMAIL_TOKEN`, the codes' token (`support.email` in `backend.yaml`).
2. **The secret the Worker posts the replies with**, the same on both sides. `gh` asks for nothing: it is drawn here.

   ```bash
   s=$(openssl rand -hex 32) && printf '%s' "$s" | gh secret set MAILROOM_SECRET --repo raphoester/clickplanet && (cd apps/mailroom && printf '%s' "$s" | npx wrangler@4 secret put MAILROOM_SECRET) && unset s
   ```

   **Before the backend deploy that reads it**: `env://MAILROOM_SECRET` unset refuses the boot.
3. **The operator's mailbox**, where the Worker forwards a stray mail: a **verified destination address** of Email
   Routing (Destination addresses; Cloudflare mails a link to click once), kept as the Worker's secret
   `OPERATOR_ADDRESS` so the public repository does not show it. Not set or not verified, `Forward` fails and the
   sending server tries again until it gives up.

   ```bash
   cd apps/mailroom && npx wrangler@4 secret put OPERATOR_ADDRESS
   ```

4. **The Worker**, from `apps/mailroom` ([The mailroom](../../apps/mailroom/docs/mailroom.md)):

   ```bash
   cd apps/mailroom && make deploy
   ```

5. **Email Routing on `clickplanet.lol`** (Compute, Email Service, Email Routing): **Subaddressing** on in Settings, so
   `support+<note id>@` reaches the rule of `support@`, and a rule **`support@clickplanet.lol` → Send to a Worker →
   `clickplanet-mailroom`**. An address with no rule is refused at once, and the sender does not try again. A second
   rule, **`news@clickplanet.lol` → the same Worker**, takes mail sent to the marketing mails' sender (see
   [Marketing emails](../../docs/emails.md#the-mail)), which the backend answers as a stray.

**The order**: the frontend that asks a guest for an address (it shipped first), then the secrets (2, 3), the Worker
(4), the backend and the rule (5). A reply that comes before the backend can take it is tried again by the sending
server. The Worker goes before the backend that answers a stray mail 200: an older Worker takes any 2xx as done.

**Check it**: answer a note of your own from the backoffice, reply from your mailbox, and read the backend's log:

```bash
ssh root@64.225.102.150 'journalctl CONTAINER_TAG=cp-backend --since "10 min ago" -o cat | grep "note"'
```

"a reply to a note was kept" is the reply on the note's page. Then write to `support@clickplanet.lol` from your
mailbox: "a mail no note keeps goes to the operator's mailbox" says why, and the mail is in the operator's mailbox.

## 15. Sold flags' pictures

A flag the operator opens on the backoffice's Flags page wears a picture the backend drew again (see the backend's
[The flags module](../../apps/backend/docs/flags.md)): uploaded **into `clickplanet-media` under `flags/uploads/`**,
private, then written under **`flags/pictures/<sha256>.png`**, with the same key and secret as the support files
(`flags.pictures` in `backend.yaml`). Players load it by its plain URL on `https://media.clickplanet.lol`.

1. **The WAF custom rule on the `clickplanet.lol` zone** ("media: promo only, GET and HEAD only") lets
   `/flags/pictures/` through too, and nothing else of `flags/`:
   `(lower(http.host) eq "media.clickplanet.lol" and (not (starts_with(http.request.uri.path, "/promo/") or
   starts_with(http.request.uri.path, "/flags/pictures/")) or not http.request.method in {"GET" "HEAD"}))`.
2. **A response header transform rule on the zone** sets `Access-Control-Allow-Origin: *` for
   `(lower(http.host) eq "media.clickplanet.lol" and starts_with(http.request.uri.path, "/flags/pictures/"))`. The
   globe draws each picture into its texture, which WebGL allows only with CORS, and the cache rule keeps one copy of a
   file whatever the asking page: the header must come from the zone, on every answer.
3. The cache rule for `media.clickplanet.lol` (a year) already holds: a picture's name is its content.
4. The upload needs nothing new: the bucket's CORS already lets `https://backoffice.clickplanet.lol` `PUT`.

To check it: `curl -sI https://media.clickplanet.lol/flags/pictures/does-not-exist.png` answers 404 (it reached the
bucket) with `access-control-allow-origin: *`, and `curl -sI https://media.clickplanet.lol/flags/uploads/x` answers 403.
The boot logs `flags built ... pictures=true`.

## 16. Players' flag submissions

A signed-in player submits a flag from the game page (see the backend's
[The flags module](../../apps/backend/docs/flags.md#submissions)): the page `PUT`s the picture under `flags/uploads/`,
as the support files, so the bucket's CORS already lets `https://clickplanet.lol` in. The server holds the picture drawn
again under **`flags/submissions/<id>.png`**, private, and the backoffice shows it through a signed link on the R2
endpoint, as a note's photos. The WAF rule of step 15 keeps `/flags/submissions/` off `media.clickplanet.lol`.

**Not done: a lifecycle rule** on `clickplanet-media` that deletes what is under `flags/uploads/` a day after it was
written. A file uploaded and never submitted stays there otherwise (20 a day per account and address at most). The
server deletes each upload it reads, and each rejected picture 30 days after its rejection.

## 17. The shop

The founder of an approved flag pays on Stripe's own page, under **Stripe Managed Payments** (Stripe, through Link, is
the merchant of record): see the backend's [The shop](../../apps/backend/docs/shop.md). **The shop is off** until
`backend.yaml` names a key and a webhook secret: no plan shows, `/stripe/webhook` is not served, and the operator's
`flags_open_submitted_flag` still opens a flag sold by hand. Production's `backend.yaml` names them since 2026-11-24.
The steps below are in Stripe's Dashboard, live mode. Nothing in the repo writes to Stripe but the shop itself, once on.

1. **The business profile** describes the game (Settings, Business, Public details): it still describes coaching. Then
   **activate Managed Payments** (Settings, Managed Payments): accept its terms and pass Stripe's eligibility review.
2. **Three products** (Product catalog, Create product), each with its tax code and one price, **tax included** in the
   price (Managed Payments uses the price's tax behavior):

   | product | tax code | price |
   |---|---|---|
   | Regional flag, 1 week | `txcd_10201003` (Video Games, streamed, non subscription, limited rights) | 4.00 EUR, one-off |
   | Regional flag, 1 month | `txcd_10201004` (Video Games, streamed, subscription) | 10.00 EUR, recurring monthly |
   | Regional flag, 1 year | `txcd_10201004` | 60.00 EUR, recurring yearly |

   Keep each price's id (`price_…`). The live ones were made 2026-11-24 through the Stripe API, with the product's
   `metadata.plan` (`week`, `month`, `year`): their ids are in `backend.yaml`.
3. **The terms on Stripe's page** (Settings, Checkout and Payment Links, Public details): terms of service
   `https://clickplanet.lol/sale`, privacy policy `https://clickplanet.lol/privacy`.
4. **A restricted key** (Developers, API keys, Create restricted key), named `clickplanet-shop`: Checkout Sessions
   **Write**, Subscriptions **Write**, Refunds **Write** (a rejected flag is refunded), Invoices **Read** (the shop lists
   an invoice's payments). If a call is refused for
   a missing right, the backend's log names the resource: add it to the key.
5. **The webhook endpoint** (Developers, Webhooks, Add destination): URL **`https://api.clickplanet.lol/stripe/webhook`**,
   API version **`2026-10-28.endive`** (stripe-go's: an event of another version is refused), and these events:
   `checkout.session.completed`, `checkout.session.async_payment_succeeded`, `checkout.session.async_payment_failed`,
   `invoice.paid`, `charge.refunded`, `charge.dispute.closed`, `customer.subscription.created`,
   `customer.subscription.updated`, `customer.subscription.deleted`. Keep its signing secret (`whsec_…`).
6. **The two secrets**, each pasted when `gh` asks:

   ```bash
   gh secret set STRIPE_SECRET_KEY --repo raphoester/clickplanet
   ```

   ```bash
   gh secret set STRIPE_WEBHOOK_SECRET --repo raphoester/clickplanet
   ```

7. **Then `backend.yaml`**, in the deploy that turns the shop on, merged only once both secrets are set (an `env://`
   that names no secret refuses the boot):

   ```yaml
   shop:
     stripe:
       secretKey: env://STRIPE_SECRET_KEY
       webhookSecret: env://STRIPE_WEBHOOK_SECRET
       returnURL: https://clickplanet.lol/play
       plans:
         week: {priceId: price_…, amount: 400, currency: eur}
         month: {priceId: price_…, amount: 1000, currency: eur}
         year: {priceId: price_…, amount: 6000, currency: eur}
   ```

   The amounts are what the page shows: they must be the prices' own.
8. **Check it**: Stripe's "Send test event" to the endpoint answers `200` (an event the shop never sold is ignored), and
   journald shows `Stripe event heard`. A first real payment, by the owner, of a flag of the owner's as it sends it, then
   its approval, shows the whole path (`time paid for granted` while it waits, then `FlagOpened`); a second flag sent,
   paid and rejected shows the refund (`a rejected flag refunded`, then `time paid for taken back`). While the shop
   sells, the backoffice lists a waiting flag only once it is paid for.

9. **A sale** (Black Friday 2026, `BLACKFRIDAY2026`): a coupon made in Stripe (Product catalog, Coupons), percent off,
   duration **once**, redeemable until the sale's end, limited to the three flag products, in test and live mode; then
   `shop.stripe.sale` in `backend.yaml` (the coupon, the same percent off, `from`, `until`). The sale starts and ends by
   the server's clock, with no deploy (see the backend's [The shop](../../apps/backend/docs/shop.md#a-sale)).

10. **The judge** (on since 2026-11-26, the owner's call): `flags.judge` in `backend.yaml` (it reads the
   `ANTHROPIC_API_KEY` secret the other judges use). A Claude model approves or rejects the clear flags within
   seconds of their sending, often before their buyer leaves Stripe's page, and leaves the rest in the backoffice's
   list with a Claude line. journald shows `flags sent judged`.

**Caddy** routes `/stripe/*` to the admin listener with no CORS, as `/mailroom/*`; a request nobody signed is `400`.
**The postgres pool**: the shop holds 1 connection, the antibot's second (section 13).

## 18. Country Clicker

A second game on this box: `apps/countryclicker-backend` as the container `cc-backend` (compose service
`countryclicker`, profile `countryclicker`), its own database `countryclicker` on this postgres, and the Caddy site
`api.countryclicker.com`. Its page is the Worker `countryclicker`. See
[its deploy doc](../../apps/countryclicker-backend/docs/deploy.md).

`.github/workflows/deploy-countryclicker-backend.yml` does what `deploy-backend.yml` does for ClickPlanet: build the
image to GHCR, render the env files (`.env.countryclicker` beside `.env`), create the database when it is missing,
validate and reload Caddy, and roll only `cc-backend`. It never restarts postgres or ClickPlanet.

### The operator's steps

| Step | Where | State |
|---|---|---|
| Zones `countryclicker.com` and `countryclicker.lol`, Free plan, SSL/TLS **Full (strict)** | Cloudflare | done 2026-12-08 |
| **Always Use HTTPS** on in both zones (as `clickplanet.lol`): the API's CORS allows only the `https://` origins, so a page opened over `http://` gets no `Access-Control-Allow-Origin` and no guest | Cloudflare → SSL/TLS → Edge Certificates | done 2026-12-08 |
| `api.countryclicker.com` A record, proxied, the box's IPv4 (as `api.clickplanet.lol`) | Cloudflare | done 2026-12-08 |
| Nameservers of both domains: `lindsey.ns.cloudflare.com`, `nitin.ns.cloudflare.com` | GoDaddy | done 2026-12-08 |
| Add both zones to the `CLOUDFLARE_API_TOKEN` token's zone resources, DNS:Edit (Caddy's DNS-01 for `api.countryclicker.com`) | Cloudflare → API tokens | done 2026-12-08 |
| The Worker `countryclicker` in Workers Builds: root `apps/countryclicker-frontend`, build `npm ci && npm run build`, deploy `npx wrangler deploy`, env `VITE_API_BASE_URL=https://api.countryclicker.com` | Cloudflare → Workers | done 2026-12-08 |
| Worker custom domains: `countryclicker.com`, `www.countryclicker.com`, `countryclicker.lol`, `www.countryclicker.lol` (as `clickplanet.lol` and `www`) | Cloudflare → the Worker | done 2026-12-08 |
| If the box's first `docker compose pull countryclicker` is refused, make the package `countryclicker-backend` public as `clickplanet-backend` is | GitHub → Packages | check on the first deploy |

### Its rules

The knobs of a new room are one row of `matches.rules` in the database `countryclicker`, edited in psql: see
[Rules](../../apps/countryclicker-backend/docs/rules.md).

## Rollback

- **Bad backend build:** `BACKEND_IMAGE=ghcr.io/raphoester/clickplanet-backend:<sha>` appended to `.env` on the box, then `docker compose up -d backend`. The next deploy renders `.env` again and drops the pin, so fix forward rather than leaving it.
- **Lost or corrupt tile state:** stop the backend, restore the `planet` schema from a dump (`drop schema planet cascade`, then `psql -U clickplanet clickplanet < planet-DATE.sql`), start it again.
- **Lost or corrupt chat messages:** the same, with the `chat` schema and `chat-DATE.sql`.
- **Backend rolled back below the chat mute:** that build refuses a history holding an announcement kind it does not know, so the chat is hidden until `delete from chat.announcements where kind = 'mute'` in psql.
- **In-process storage misbehaving:** there is no config switch back to Redis — that code is gone. Roll the backend image back to a pre-migration `<sha>` and restore the matching Redis stack from git history.
- **Frontend:** roll back the deployment of the `clickplanet` Worker in the Cloudflare dashboard.
- **Country Clicker:** `COUNTRYCLICKER_IMAGE=ghcr.io/raphoester/countryclicker-backend:<sha>` appended to `.env`, then `docker compose --profile countryclicker up -d --no-deps countryclicker`. Its matches are kept in postgres, so a rollback pauses the ones playing and the older image resumes them. An image older than the newest migration the database ran refuses the boot: roll back no further than the build that added it, or fix forward.

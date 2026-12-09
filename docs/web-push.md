# Web push attack alerts

**The game sends a player's browser an alert when its flag is attacked: the same attack the Discord ping tells, on a
second channel.** Designed and PR 1 (the backend and the proto) built 2026-12-09, PR 2 (the page) the same day
([the frontend's doc](../apps/frontend/docs/web-push.md)), PR 3 (the backoffice's Lab) the same day. Off by default (`alerts.push.enabled`).

## Why

The fake door ([The push ask](push-ask.md)) asked "Alert me when someone attacks my land?" for five days: 71% of 127
accounts said yes (Android 53 of 75), and the bar to build was 20%. The owner approved real web push on 2026-12-09.
Most players have no Discord, and the players who come back on day 2 to 7 have no other way to hear that their land is
attacked.

## The decisions

These were taken before the build, and are not open again:

1. **The Discord ping's trigger.** An attack is `pings.Watch`'s: one flag takes 200 of another's tiles within 5
   minutes. The same attack goes out on both channels, under the same caps: a flag at most once in 3 hours and twice a
   day (`pings.History`, read from `attack_pings`). No quiet hours.
2. **Push lives in the alerts module** (`internal/alerts/internal/push/`), as a second channel beside Discord. No new
   module.
3. **A flag is alerted when it has a Discord link or a browser.** Before, only a flag a Discord player linked was
   pinged. Discord is posted only when the flag has a role; the alerts go to the flag's browsers. One attack keeps one
   row in `attack_pings`, whatever channels told it.
4. **Behind a flag**: `alerts.push.enabled`, off by default. Off, `GetPushOffer` offers nothing, `SubscribePush` is
   refused (FailedPrecondition), and no alert is sent, even to a browser kept from before.
5. **The server sends the facts alone.** The page writes the alert in the player's language, from a small JSON payload
   (below), so no text is translated on the server.

## The wire (`alerts.v1`)

On `AlertsService`, public, with the session and the click token as `GetDiscordLink` (all four are `Identified`: any
token auth minted names its caller). Caddy routes them already: `deploy/vps/caddy/Caddyfile` lists
`/alerts.v1.AlertsService/*`.

- **`GetPushOffer`** → `offered`, and `vapid_public_key`, base64url with no padding: the browser's
  `applicationServerKey`. Empty when not offered.
- **`SubscribePush(endpoint, p256dh, auth, device, language)`**: the browser's `PushSubscription.toJSON()`, the
  device (`PushDevice`: android, iphone, desktop, other, the same four as `auth.v1.Device`) and the page's language (a
  BCP 47 tag, kept canonical: `pt-br` is `pt-BR`). An endpoint kept already moves to this account and takes the new
  keys. InvalidArgument for an endpoint of no known push service, keys of the wrong size, an unknown device or no
  language.
- **`UnsubscribePush(endpoint)`**: forgets the browser, whatever account kept it: the endpoint is the browser's own
  secret. An endpoint never kept is no error.
- **`OpenPushAlert(send_id)`**: the player tapped the alert. The first tap is kept; NotFound for a send never kept.

On `AdminService`, **`CountPushSends(since, until)`**: by device, the alerts the push services took (`sent`) and the
ones tapped (`opened`), a send in the window by the time it was sent. Claude calls it as `alerts_count_push_sends`
(every admin method is a tool, see [Claude as a connector](../apps/backend/docs/connector.md)).

### The payload

JSON, encrypted for the browser (RFC 8291), sent with VAPID (RFC 8292), TTL 600 s and urgency high. About 200 bytes,
1 KB at most (`push.MaxPayload`), well under the 4 KB a push service takes:

```json
{"kind":"attack","send":"0193…","victim":"ie","attacker":"gb","tiles":240,"ground":"us","lat":40.42,"lon":-100,"zoom":3}
```

- `kind`: `attack` alone today; a service worker ignores a kind it does not know.
- `send`: the send id `OpenPushAlert` takes.
- `victim`, `attacker`, `ground`: flag codes. `ground` is where most of the tiles were, as the ping names it.
- `lat`, `lon`, `zoom`: where the globe opens, the ping's `pings.View`. All three absent when the attack has no place.

## The browsers (`push/`)

- **`alerts.push_subscriptions`**: `id`, `account_id`, `endpoint` (unique: one browser, one row), `p256dh`, `auth`,
  `device` (enum `device`, the alerts schema's own), `flag` (`NULL`: the account never pledged one, or plays for a sold
  flag the alerts never heard, which no attack names), `language`, `created_at`. Migration `20261209102018_push`.
- **The endpoint is a push service's https address**: `fcm.googleapis.com` (Chrome, Edge on Android, Samsung
  Internet, Opera), `updates.push.services.mozilla.com` (Firefox), `web.push.apple.com` (Safari, and every browser on an
  iPhone), and `*.notify.windows.com` (Edge on Windows). The server posts to no other host, so a subscription is never
  a way to make it call an address of the caller's choice.
- **Five browsers an account at most** (`push.MostBrowsers`): a sixth forgets the oldest.
- **The flag follows the pledge.** `SubscribePush` asks planet `GetAllegianceOf`, as `join_server_usecase` does, and
  `alerts-allegiances`, which hears `planet.v1.AllegiancePledged`, moves every browser of the account
  (`follow_pledge_usecase`) before it moves the Discord role.
- **A deleted account loses its browsers** (`alerts-forgotten`, `player.v1.PlayerForgotten`, `forget_browsers_usecase`
  after the Discord link's): its sends are kept with no account, so a count never shrinks.

## Sending (`send_alerts_usecase`)

- `hear_take_usecase` reads the victim's browsers before the attack's transaction, keeps the row and posts on Discord
  in it, and sends to the browsers after it commits, **outside the transaction**.
- **With browsers, a post Discord refused keeps the row** and the alerts go out; the refusal is the batch's error
  after. With no browser, it is as before: a refused post keeps no row, and a flag with no role keeps none.
- **16 pushes at once** (`errgroup.SetLimit`), each with a send id of its own, 5 s each and 15 s in all. The
  sends and the browsers forgotten are written after, on a context of their own (5 s): pushes that used up the 15 s
  still keep what they did.
- **A 404 or a 410 forgets the browser**: the push service no longer knows it. Any other failure (a 4xx refusal, a 429,
  a 5xx, a timeout) is logged and not tried again: the attack is old news by then. The log is the pusher's decorator
  (`log_pusher`), which names the account and the device, never the endpoint: an error names its host alone.
- **`alerts.push_sends`**: `id` (the payload's `send`), `account_id` (`NULL` once the account is deleted), `device`,
  `ping_id` (the `attack_pings` row's `id`, with no foreign key: a send is a measure), `sent_at`, `opened_at`. One row
  per alert the push service took.

## The VAPID key

`alerts.push.vapidPrivateKey`, `env://PUSH_VAPID_PRIVATE_KEY`: base64url, 32 bytes on P-256. The public key is derived
from it, so the one secret is the whole pair. `alerts.push.subject` is who the push services may write to,
`https://clickplanet.lol` by default, or a `mailto:` address (the pusher hands it to webpush-go without
  `mailto:`, which the library adds back: given with it, the token said `mailto:mailto:` and Apple refused it). The operator's step (generate it with `npx web-push generate-vapid-keys`, store
it with `gh secret set`, turn it on) is in `deploy/vps/README.md`, "Web push". No key is in the repository. A new key
unsubscribes every browser: each subscribed with the old public key.

## Measuring it

- **Auth keeps the browser's prompt** (`auth.v1.AuthService/AnswerPermission(device, granted)`, steps `granted` and
  `denied` in `auth.push_asks`), after a yes on the game's card, and counts them in `CountPushAsks`. See
  [The push ask](push-ask.md).
- **The alerts count the sends and the taps** (`CountPushSends`).

## What PR 2 and PR 3 add

- **PR 2, the page** (`apps/frontend`), built: ask `GetPushOffer`; show the card (`AskPush` with `prompts`, `AnswerPush`)
  only while push is offered and the browser can take it; after a yes, the browser's prompt, told to `AnswerPermission`;
  `pushManager.subscribe` with the public key and `SubscribePush`; a service worker that writes the alert in the
  player's language from the payload, and on a tap opens `/play` at the view and tells `OpenPushAlert`; the "Attack
  alerts" switch, whose off is `UnsubscribePush`. See [the frontend's doc](../apps/frontend/docs/web-push.md). An
  iPhone needs the page added to the Home Screen, and the page has no manifest yet, so no iPhone gets alerts.
- **PR 3, the backoffice's Lab**, built: the first ask and the re-ask, each with granted, denied and granted / yes; the
  fake door's shown, yes and no up to 2026-12-09 in a table of its own; and the alerts sent and opened by device from
  `CountPushSends`. See the backoffice's [The Lab](../apps/backoffice/docs/lab.md#the-push-ask).

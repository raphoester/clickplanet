# Web push attack alerts

**A player's browser gets an alert when its flag is attacked: the attack the Discord ping tells, on a second
channel.** Off by default (`alerts.push.enabled`), on in production. The page's side is in
[the frontend's doc](../apps/frontend/docs/web-push.md), Discord's in the backend's
[Discord pings](../apps/backend/docs/alerts.md).

**Why**: most players have no Discord, and the players who come back on day 2 to 7 have no other way to hear that their
land is attacked. A fake door asked first (2026-12-04 to 2026-12-09): 71% of 127 accounts said yes, against a bar of
20% to build and 5% to drop the idea.

## The decisions

Taken before the build, and not open again:

1. **The Discord ping's trigger and caps** (see [The pings](../apps/backend/docs/alerts.md#the-pings-pings)): one
   attack goes out on both channels, under one cap. No quiet hours.
2. **Push lives in the alerts module** (`internal/alerts/internal/push/`), as a second channel beside Discord. No new
   module.
3. **A flag is alerted when it has a Discord role or a browser.** One attack keeps one `attack_pings` row, whatever
   channels told it.
4. **Off, `GetPushOffer` offers nothing, `SubscribePush` is refused, and no alert goes out**, even to a browser kept
   from before.
5. **The server sends the facts alone; the page's service worker writes the alert** in the player's language, so
   nothing is translated on the server.

## The payload

**JSON, encrypted for the browser (RFC 8291) and sent with VAPID (RFC 8292), TTL 600 s, urgency high, 1 KB at most**
(`push.MaxPayload`; a push service takes 4 KB):

```json
{"kind":"attack","send":"0193…","victim":"ie","attacker":"gb","tiles":240,"ground":"us","lat":40.42,"lon":-100,"zoom":3}
```

- `kind` is `attack` alone today; the worker shows the game's name for a kind it does not know.
- `send` is the send id `OpenPushAlert` takes. `lat`, `lon` and `zoom` are the ping's view, all three absent when the
  attack has no place.

## The browsers

- **Only a push service's https address is taken** (`fcm.googleapis.com`, `updates.push.services.mozilla.com`,
  `web.push.apple.com`, `*.notify.windows.com`): the server posts to no other host, so a subscription never makes it
  call an address the caller chose.
- **One row per endpoint.** `UnsubscribePush` forgets an endpoint whatever account kept it: the endpoint is the
  browser's own secret.
- **Five browsers an account at most**: a sixth forgets the oldest.
- **A browser's flag follows the pledge**, moved with the Discord role.
- **A deleted account loses its browsers; its sends stay with no account**, so a count never shrinks.

## Sending

- **The pushes go after the attack's transaction commits, outside it**: 16 at once, 5 s each, 15 s in all. The sends
  and the browsers forgotten are written after, on a context of their own, so pushes that used the 15 s still keep
  what they did.
- **With browsers, a post Discord refused keeps the row and the alerts still go**; the refusal is the batch's error
  after.
- **A 404 or a 410 forgets the browser. Any other failure is logged and not tried again**: the attack is old news by
  then.
- **The log names the account and the device, never the endpoint.**

## The VAPID key

- **One secret, the private key** (`alerts.push.vapidPrivateKey`): the public key is derived from it. No key is in the
  repository. The operator's steps are in `deploy/vps/README.md`, "Web push".
- **A new key unsubscribes every browser**: each subscribed with the old public key.
- **`alerts.push.subject` reaches webpush-go without `mailto:`**: the library adds it back, and given with it the token
  said `mailto:mailto:`, which Apple refused.

## The ask

The card "Alert me when someone attacks my land?" started as the fake door, with no prompt behind it. It is now the
real ask: a yes opens the browser's prompt.

- **Its steps are auth's, beside the arrivals** (`auth.push_asks`), the one tracking mechanism there is: the browser
  says, auth keeps it, an admin count reads it (`CountPushAsks`), the backoffice's Lab shows it.
- **Who is asked is the server's rule** (`pushasks.Asked`): an account made on an earlier UTC day, never answered, shown
  twice at most and never twice on one UTC day. An advisory lock keeps two tabs from showing it twice.
- **The re-ask**: an account whose yes no browser answer followed (every yes of the fake door) is shown the card once
  more, on a later UTC day. Its steps carry `reask`, so the fake door's numbers stay as they were.
- **Only a page that shows the browser's prompt re-asks** (`AskPushRequest.prompts`): an old page would spend the single
  re-ask on a card with no prompt.
- **The page asks only while push is offered** (`GetPushOffer`): auth knows nothing of the alerts' switch.
- **A deleted account keeps its steps with no account**, so a count never shrinks.
- **Only the Lab decodes `PushAskStep`, and it sums the steps it knows**: a step added later is left out, never an old
  tab's loop.

## Measuring it

`auth.v1.AdminService/CountPushAsks` counts the asks and the browser's answers by device, the re-ask apart;
`alerts.v1.AdminService/CountPushSends` counts the alerts sent and tapped by device. Both are Claude's tools.

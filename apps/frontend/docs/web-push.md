# Web push attack alerts, on the page

**A player who says yes gets an alert from the browser when its flag is attacked, written in its language by the
game's service worker.** Built 2026-12-09, PR 2 of 3. The design, the server's side and the payload are in
[Web push](../../../docs/web-push.md); the card's history is [The push ask](../../../docs/push-ask.md).

## Where it works

`browserPushOf(window)` (`src/app/alerts/browserPush.ts`) is `undefined` where a push cannot work: no
`navigator.serviceWorker`, no `PushManager` or no `Notification` (an iPhone's Safari outside the Home Screen, an old
browser). Then, and when `GetPushOffer` answers `offered=false`, the state is `unsupported`: no card, no switch, and the
page never calls `AskPush`.

The state (`usePush`, `src/app/alerts/pushStore.ts`) is the browser's own, read by `WebPush.read`:

- `unsupported`: above.
- `blocked`: `Notification.permission` is `denied`.
- `on`: the permission is `granted` and `pushManager.getSubscription()` holds one.
- `off`: anything else.

## The card

`usePushAsk` keeps the fake door's timing (once a page, after the under-attack moment, never with a recap) and asks the
server only while the state is `off`: never where push cannot work, is blocked, or is on already.

- **No** keeps the no (`AnswerPush`) and never touches the browser.
- **Yes** keeps the yes and, in the same tap, asks `Notification.requestPermission()`: the browsers allow the prompt only
  in the player's gesture, so the prompt does not wait for the server. The buttons wait meanwhile.
- **The browser's answer is told to auth** (`AnswerPermission`) after the yes is kept, never before it (auth refuses a
  permission with no yes). A permission already `granted` or `denied` is the answer as well. **A prompt closed with no
  answer tells nothing**: the permission stays `default`, and auth asks the account again on a later day (its re-ask).
- **Granted**: `pushManager.subscribe({userVisibleOnly: true, applicationServerKey})` with the offer's key, then
  `SubscribePush` (the endpoint and keys, `deviceOf`'s device, the page's language). The card says "Attack alerts on"
  for 3 s. **Denied**: "Blocked in your browser" for 3 s. **Closed**: the card goes.

## The switch

"Attack alerts" in Settings, below Click effects, shown only in the states `off`, `on` and `blocked`. It shows the
browser's state. On runs the card's Yes with no `AnswerPermission` (no yes came before it); off unsubscribes in the
browser and calls `UnsubscribePush`; the switch then shows the browser's state read again, even when the server did
not hear the off (it forgets the browser at the push service's 410). Blocked, it is disabled, with "Blocked in your browser" under it: only the
browser's settings can lift it.

## The subscription kept current

`useWebPush` reads the state at load and on each change of account, and sends a subscription the browser holds again
(`WebPush.refresh`): the server then holds this account and this language. A change of language reloads the page, so
the load covers it. A subscription made with another key than the offer's (the server's key changed) is dropped, in the
browser and on the server, and made again.

## The service worker

- **`/sw.js`**, built from `src/sw/sw.ts` by `vite.config.ts`'s `serviceWorker()`: esbuild bundles it whole into one
  classic script, since a worker cannot load the page's chunks, and the build emits it at the root, so its scope is the
  whole site. `npm run dev` builds it at each request. Registered by the page only when it reads a subscription or
  subscribes.
- **Served fresh**: `public/_headers` gives `/sw.js` `Cache-Control: no-cache` (the browser checks it at each visit),
  as `nginx.conf` does. Workers' assets serve it as `text/javascript`.
- **It caches nothing and serves no request**: no `fetch` listener, so a visit never goes through it.
- **On `push`** it reads the payload (`attackAlertOf`, `src/domain/pushAlert.ts`), ignores a kind it does not know,
  and shows the alert: the title "🇮🇪 Ireland is under attack" (`alerts.underAttack`), the body "🇬🇧 United Kingdom took
  240 of your tiles in the 🇺🇸 United States" (`alerts.pushAlert.body`, or `bodyNowhere` with no ground), the game's
  icon (`/static/favicon.png`), one alert per flag on screen (`tag`), which a newer attack replaces and rings again.
- **The words are the page's.** Each time the page subscribes or sends its subscription again, it writes
  `pushWordsOf(translator(), …)` (`src/app/alerts/pushWords.ts`) into the cache `clickplanet-push` at
  `/push-words.json`: its locale, the three raw lines, and each flag's name and "in" phrase in its language, for every
  flag the page knows (built-in and opened). The worker formats the lines with the page's own `message.ts`
  (`alertText`, `src/sw/alertText.ts`). A country's flag is its emoji; a sold flag has none. With no words in the cache
  (cleared by the browser), the worker writes English, each flag as its code. The flags' list comes after the load,
  so a subscribed page writes the words again after its first read and at each change of the list (`retell`): else a
  load whose subscription went first kept only the built-in flags, and a sold flag's alert named its code.
- **Every push shows something**: a payload the worker cannot read (a kind a newer server sends, bad JSON) shows the
  game's name and opens `/play`, and words that no longer format fall back to English, then the game's name. A push
  that shows nothing makes Chrome show its own line, and Safari drops the subscription after a few.
- **On a tap** (`notificationclick`) it focuses a game tab already open and moves it to the alert's address, or opens
  one: `/play?lat=…&lon=…&zoom=…&push=<send>` (`alertPath`), the place left out when the attack has none.

## The page opened by an alert

`main.tsx` reads `push` (`pushOpenedOf`), drops it from the address with the other params (`withoutPushOpened`, as
`discord=join`), and tells `OpenPushAlert` once. `lat`, `lon` and `zoom` start the camera on the attack, as a Discord
ping's link does (`linkedShot`).

## Fake mode

The fake alerts backend offers push with a real public key whose private half nobody holds, and keeps the browsers it
is given (`FakeAlertsBackend.browsers`, `opened`). `askPush()` tells the attack, and the card follows its moment.
**`pushAttack(tiles = 240, ground = "us")`** in the console hands an attack payload to the service worker, which shows
it with the same code as a push: no push service is involved. Only the worker `npm run dev` serves has that message
handler (`FAKE_PUSH`); the built one has none. It asks for the alerts to be on first.

## What it does not do

- **No quiet hours**: the server caps the alerts.
- **No Home Screen on an iPhone**: the page has no web app manifest, so an iPhone never offers it.
- **Not translated on the server**: the server sends facts alone.

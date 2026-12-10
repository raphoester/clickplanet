# Web push attack alerts, on the page

**A player who says yes gets an alert from the browser when its flag is attacked, written in its language by the
game's service worker.** The server's side, the payload and the ask's rules are in [Web push](../../../docs/web-push.md).

- **The state is the browser's own, read each time** (`usePush`): `unsupported`, `blocked` (`Notification.permission`
  is `denied`), `on` (granted, and `pushManager` holds a subscription) or `off`. `unsupported` (no service worker,
  `PushManager` or `Notification`, or push not offered) shows no card and no switch, and never calls `AskPush`.
- **No iPhone gets alerts**: an iPhone's Safari has push only for a page added to the Home Screen, and the page has no
  web app manifest.

## The card

- **Once a page, after the under-attack moment, never with a loss recap, and only in the state `off`.**
- **Yes asks `Notification.requestPermission()` in the same tap**, not after the server answers: browsers show the
  prompt only in the player's gesture.
- **The browser's answer is told to auth (`AnswerPermission`) after the yes is kept, never before**: auth refuses a
  permission with no yes. **A prompt closed with no answer tells nothing**, so auth asks again on a later day.

## The switch

- **"Attack alerts" in Settings shows the browser's state, read again after each change**, even when the server did
  not hear an off: it forgets the browser at the push service's 410. Blocked, only the browser's settings can lift it.
- **Its on is the card's yes with no `AnswerPermission`**: no yes came before it.

## The subscription kept current

- **A subscription the browser holds is sent again at each load and change of account**, so the server holds this
  account and this language. A change of language reloads the page.
- **A subscription made with another key than the offer's is dropped and made again**: the server's key changed.

## The service worker

- **`/sw.js` is one classic script, bundled whole by esbuild at the site's root**: a worker cannot load the page's
  chunks, and the root makes its scope the whole site.
- **It is served `no-cache`** (`public/_headers`, `nginx.conf`), so the browser checks it at each visit.
- **It caches nothing and has no `fetch` listener**: no visit goes through it.
- **The words are the page's**, written into the cache `clickplanet-push` each time the page subscribes or sends its
  subscription again, and again when the list of flags changes (`retell`): a page whose subscription went before the
  flags' read once named a sold flag by its code. With no words cached the worker writes English.
- **Every push shows something**: a payload the worker cannot read shows the game's name, and words that no longer
  format fall back to English. A push that shows nothing makes Chrome show its own line, and Safari drops the
  subscription after a few.
- **One alert per flag on screen** (`tag`): a newer attack replaces it and rings again.
- **A tap focuses an open game tab, or opens one, at `/play?lat=…&lon=…&zoom=…&push=<send>`.** The page tells
  `OpenPushAlert` once, drops `push` from the address, and starts the camera on the attack as a Discord ping's link
  does.

## Fake mode

- **`pushAttack()` in the console hands a payload straight to the worker**, which shows it with the push's own code.
  Only the worker `npm run dev` serves has that message handler (`FAKE_PUSH`); the built one has none.

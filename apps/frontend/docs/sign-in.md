# Sign-in

**Sign-in is optional from end to end.** A player who never signs in plays on the guest account the mint gives every
browser. Signing in with Google, Discord or an emailed code keeps that account on every device. What the server
decides (outcomes, links, the mailbox rule, deletion) is the backend's [Auth](../../backend/docs/auth.md).

- **`AccountStore` holds the section's state with no DOM and no network**, like `SessionClient`, so every transition
  is under test.
- **One `AuthError` for every refusal**, unlike a refused click: each is shown the same way, as one line beside the
  button pressed. A refused link is matched on its `LinkRefusal` detail, not its code.
- **Only the two reads are retried.** A retried `CompleteSignIn` would spend a code that is good once.

## The buttons and the trip

- **The buttons come from `GetSignInOptions`. Never probe with `StartSignIn`**: it spends the mint budget that
  `CreateSession` needs. Any failure of that read shows no button: a sign-in that cannot say what it offers is better
  absent. A signed-in account still shows when nothing is offered, so the player can sign out.
- **The Google and Discord buttons follow their brands' rules, not the game's look**: the brands' colours and a plain
  sentence-case label in the text face. They never become candy buttons or take the display face.
- **A guest's Sign in is sold like an offer**: the sentence's fact (the click multiplier, the same `factor` the sentence
  shows, through the existing `clicks.factor` words) on a burst, the sentence big and heavy beside it. No new text: the
  sentence carries the meaning in 18 languages, the burst only repeats its number.
- **A guest's Sign in sheet is only as tall as its content**, unlike the other places that fill the space between the
  bars. Its few lines left an empty navy field that made the screen that turns a guest into a player the flattest one.
  The rule lives in `Account.css` (`.sheet:has(.account-panel-guest)`), not in the sheet: only this place opts out.
- **Sign-in shares the mint budget** (one every 30 s, ten in hand): `StartSignIn` and `CompleteSignIn` each spend one.
- **The provider's code must not leak.** On `/auth/callback`, an inline script at the top of `play.html` adds
  `no-referrer` before any other request, `public/_headers` sends the same `Referrer-Policy`, and `main.tsx` takes the
  query out of the address bar before it renders.
- **`CompleteSignIn` runs once**: a ref guards it, since StrictMode runs the effect twice and a second trade would fail
  and hide the first one's success.
- **On success the click token is invalidated and the account read again**, and the game replaces the callback page in
  place, with no reload. The next click mints a token that names the new account.
- **"Try again" sends the same code only when the server did not use it** (a spent budget, a failure); a spent code
  goes back to the provider. A refused link offers only "Back to the game": the same identity would be refused again,
  and the server changed nothing.
- **Signing in by email stays on the page.** There is no callback, so the steps are store state. **Each
  `StartEmailSignIn` takes a fresh Turnstile token**, since each sends an email. A wrong code keeps the code step.

## The username

- **The server is the authority**, and alone knows what is taken (the backend's [Player](../../backend/docs/player.md)).
  The page mirrors the rule only to enable Save.
- **The mirror counts code points, never `length`.** The input's `maxLength` counts UTF-16 units, so it is twice the
  rule. JavaScript cannot name a character's script, so the page refuses only Latin, Greek and Cyrillic mixed, and the
  server refuses the rest.
- **The page never counts the 30 days between renames itself**: it shows the `renamableAt` the server answers.
- **The name is read after the account, by a signed-in account only.** `GetProfile` needs a click token, which can
  mean a mint, and a guest has no name and should not mint to learn that. A read or a save that lands after the
  account changed is dropped.
- **The color picker shows only with a username**: the server refuses a color without one.

## Asking a guest to sign in

**A guest is asked at two moments** (`useSignInNudge`): the tap that finds the bank empty, where newcomers leave, and
the click that ends its fast start (the backend's [Rate limiting](../../backend/docs/rate-limiting.md)).

- **Only when it is worth it**: the server offers sign-in, the map is not frozen, and the guest holds no refill (a
  refill is a full bank already).
- **It never covers a quiz.** A young account's first dry click brings its welcome quiz within about a second, so the
  ask waits 1.5 s and gives up if a quiz is up. The next dry tap tries again.
- **Once a page for each moment.** A page loaded after the fast start never saw it, and is not asked.

**A guest's own player card ends on the sign-in door**, the one thing to press on it; another guest's card offers none.
The page holds no account id for a guest (the profile is read only once signed in), so the card cannot tell it is the
viewer's by comparing ids: the chat, which knows the guest's own messages, says so when it opens the card. A card
opened from anywhere else is not known as the guest's own and shows no door.

## The marketing emails

**Every signed-in player gets the marketing emails until they say no**, and the no is the promo module's, not the
account's (the backend's [Promo](../../backend/docs/promo.md#the-marketing-emails-consent)).

- **A ticked box sits beside every sign-in button.** Unticked, the page calls `SetEmails(false)` once the sign-in
  leaves it on a signed-in account. For Google and Discord the choice crosses the redirect in session storage; for the
  emailed code, it is the box as it is when the code is checked.
- **A ticked box writes nothing**, so a returning player who once said no stays at no. A link and Discord's join show no
  box and write nothing: the account is in already.
- **The switch in You shows only for a signed-in account that holds an address** (`GetMe`'s `has_email`).

## The refill a first sign-in earns

**The game spends a guest's sign-in refill at once** (`useSignInRefill`), so a guest who signed in at an empty bank
comes back to a full one (the backend's [A guest's first sign-in](../../backend/docs/sign-in-refill.md)). Planet grants
it a second or two after the sign-in, so the page reads the charges at once, after 2 s and after 5 s, and spends the
first one held. After 10 s it stops: a refill held later is the player's to spend. It runs only when a guest's first
link was the outcome and the rules say a first sign-in earns one.

## Leaving and coming back

- **Every way out of an account invalidates the click token**: sign out, sign out everywhere, delete. The next click
  mints a new guest. `unauthenticated` on one of these means the account was already gone, and counts as done.
- **A sign-in that brings back an account asked deleted says so.** The server answers `restored`, and the page shows a
  welcome back once.

## Trying it locally

The fake backend (`VITE_FAKE_BACKEND`) has no sign-in flow: `signIn("Nova")` on the console links the account as a
finished sign-in would. For the real start leg, run the backend with `auth.enabled`, `auth.turnstile.enabled: false`,
`auth.signIn.enabled` and any Google `clientId`, and the dev server with Turnstile's always-passing test sitekey:

```bash
VITE_API_BASE_URL=http://localhost:8080 VITE_TURNSTILE_SITEKEY=1x00000000000000000000AA npm run dev
```

A whole Google sign-in needs a real client registered with `http://localhost:5173/auth/callback`. For the emailed code,
run the backend with `auth.email.enabled` and `auth.email.delivery: log`: the code is in the server log.

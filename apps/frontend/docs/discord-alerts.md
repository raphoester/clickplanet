# Discord pings

**A player joins the game's Discord server by signing in with Discord, and the server pings its flag's role when the
flag is attacked.** The backend's `auth` and `alerts` join and ping (see the backend's
[Discord pings](../../backend/docs/alerts.md)); the page only offers it.

- **Every Discord button is the Discord sign-in, the server's page once in, or nothing. No page links a plain
  invite**: a member who came in by an invite has no flag's role, so no ping reaches it. A second Discord trip of its
  own ("Get pinged") was dropped: two consents on one application, which nobody could tell apart.
- **For an account signed in already the button links Discord to it**, so the player stays on its account; for a guest
  it is a sign-in. A player who signed in with Discord before the sign-in joined the server gets the same button: only
  the user's own consent can add it.
- **The game pledges the page's flag before every Discord trip** when the account holds none (`claimFlag`): the join
  gives the role of the flag pledged, and a new guest pledges only at its first click. A first flag starts no wait.
  Under a battle's lock it holds the player to that flag, as a first click would.
- **The join lands a second or two after the sign-in answers**, so after a Discord sign-in the page reads the link
  again at 1, 2 and 4 s until it reads linked. A failed join signs the player in all the same, and the offer comes back.
- **Any failure to read the offer is no offer**, a 404 or `unimplemented` (the alerts off) too.
- **A player cannot unlink**: leaving the server stops the pings. To show a player the offer again, the operator
  unlinks its account on the backoffice's player page.

## The chat's Discord bar

- **One call to action, Discord, for the alert when the flag is under attack.** TikTok, YouTube and Instagram sat beside
  it, calls to action that had nothing to do with joining, and moved to About. With nothing offered there is no bar.
- **Its cross hides it for 20 hours, not 24**, so a player who comes back at the same hour each day finds it again. It is
  read when the chat is drawn, so it never comes back under a player who is reading.
- **Nothing is sent to Discord before a click**, as the privacy page says: no member count is asked.

## The under-attack moment

- **Once a page, the first time the flag the player took a tile for in this page loses ground.** A player who has not
  taken a tile sees nothing: a first visit would see it before it played.
- **"Get pinged" shows only while the sign-in is offered.** "Go there" flies to the flag's last tile lost.

## Links from outside the game

- **The plain pages link Discord as `/play?discord=join`**, since a plain page cannot start a sign-in. The game starts
  it once, the first time it is offered on that page.
- **A ping's `?lat=&lon=&zoom=` starts the camera on the attack, with no flight**: the player opened the link to see it
  at once. A missing or off-globe value opens the game at rest. `zoom` is the camera's (1 at rest), held in the game's
  own bounds. Longitude 0 is on −x and y is the north pole, as the tile positions are (`linkedShot.test.ts`).
- **These params are taken out of the address bar**, so a link copied later is the plain page, not an old attack.

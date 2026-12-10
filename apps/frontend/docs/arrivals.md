# Arrivals

**The backend keeps how each new account came, and only the browser knows it.** So the first page reads its `?s=` and
the referrer's host, keeps them, and the game sends them with every call that can make an account. The backend decides
what they mean: see the backend's [Arrivals](../../backend/docs/arrivals.md).

- **A tracked address starts with its source, one letter**: `clickplanet.lol/t` (TikTok), `/y` (YouTube),
  `/r?f=<flag>&r=<name>` (a player's link, pressed), `/v?f=<flag>&r=<name>` (the address a player's video shows,
  typed). The ones that matter are typed by hand off a video, and every letter costs arrivals. A word like `/tiktok`
  is longer and reads as a tracker. One letter is never a flag (two letters or more) nor a page. The rest goes in the
  query, which a pressed link carries for free.
- **TikTok has only its address.** TikTok sends no referrer, and its bio link cannot be clicked under 1,000
  followers, so people type it.
- **Old addresses keep counting**: `clickplanet.lol/<flag>` and `/<flag>/<name>`, and `?s=rc` and `?s=yt`, are in
  videos and descriptions already posted.
- **`?f=` is never sent**: it picks the flag played, and the backend has no use for it.
- **The recruiter is sent as an account, read from the name in the address** (`GetPlayerByName`). The address writes
  each space of a username as `-`, which no username holds, so the page turns it back. The read needs no session: the
  landing goes with the call that mints the first one. A name nobody holds or a failed read keeps no recruiter, and
  the game still opens on the flag.
- **Only the host of `document.referrer` is kept**, never its path or query, which can say who the player is. A page
  of the game's own is no referrer.
- **A flag's address hands its referrer to the game in session storage.** It moves to `/play` with
  `location.replace`, after which `document.referrer` is the address itself.
- **The landing is kept from the first page on**, an empty one too, so a later link never replaces it. The home page
  keeps it first: on `/play`, a newcomer's referrer is the home page. The account is often made later, after a reload
  or a sign-in's trip to Google. The landing is written before the name is read and again after, so a page closed in
  between still keeps the recruit.
- **The calls that can make an account wait for the landing** (a promise that settles once the name is read). The
  server keeps it only when the call makes the account, so sending it every time costs nothing.
- **`?s=` and `?r=` are taken out of the address bar.** Left there, a copied address would make a friend a YouTube
  arrival, or another player's recruit.
- **The newcomer is told who called it, once, by the name clips' `GetShownNames` answers**, and by none when it shows
  none (see [Player videos](player-videos.md#welcome-line)).

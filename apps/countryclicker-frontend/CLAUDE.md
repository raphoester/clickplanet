# CLAUDE.md

Country Clicker's page: one React page over a Three.js globe. The globe is ClickPlanet's, from the shared package
`packages/globe`, the tokens, the base CSS, the clicks' meter, the flag beside text (`CountryFlag`), the connection card, the
chat's log and composer, the picker, the dialog, the tabs, the choices and the notice bubble are its own too, from
`packages/ui`, and so is the network layer, from `packages/net`; the rest is made from copies of
`apps/frontend`. It talks to the Country Clicker backend only.

- [Commands](docs/commands.md) — dev, build, test, lint, the bindings, the deploy; `./node_modules/.bin/tsc -b`.
- [The board](docs/board.md) — the five boards, one a map size (`d150` tiny to `d79` huge, `d100` medium), in
  `static/boards/`, made by `npm run map:generate`, their border lines by `npm run borderLines`, and how to regenerate
  them with the backend's copy.
- [The globe](docs/globe.md) — ClickPlanet's parts from `packages/globe` (tiles with their flags, hover, glints,
  shields, borders, bridges on the sea, zoom), your capital's gold ring, the seats' names (a bot's muted, none covering
  another), the bomb's aim and range ring, ClickPlanet's bomb going off for every seat's bomb (the fall, the flash, the
  debris, the ring, the sound, the tiles cleared when it lands, the shake, the warm-up at load), ClickPlanet's spread
  and enclosure for every seat's (the sparks and green rings, the gold wall, fill and rings, the wall read off the
  map, each tile changed as the animation reaches it, your own's sound), ClickPlanet's goo for every seat's virus, ClickPlanet's boxes on
  tiles and the tap on one, ClickPlanet's loop that draws a frame only when one is needed, its click painted at once and undone on a refusal
  (the claim, the juice, the streak, the buzz, the sounds) and its pixel ratio, the reset when the stream opens again, and the line when the globe did not load.
- [The flow](docs/flow.md) — the flag, Play, the list of rooms, the room link, the room (link and chat, nations, the
  players with the crown and the bot seats, the settings), its name field and its flag change, the owner's controls
  (timer, start now with bots, settings with the knock-out, the phone's Players and Settings tabs, the map size and the
  reload onto its board), Leave and the reload that stays home, the match with its shields, the click painted before the server answers and what the page reads first, the
  refusals told apart (no click left, the rate limit, a full flag), the clicks you hold in ClickPlanet's meter less those in flight, loot, six charge slots
  (the refill that fills the meter, the shield placed on your tiles), the land cut off going blank and the nations knocked out or wiped out, Home from
  a nation that is out and from the result (it leaves the room), the result (the "wins" title, your box, the nations
  with their players, Tiles and Taken), Rematch and Play again, the stream and its reconnect, the page back from the background (the match as it is now, its
  result, or home when the room is gone), the clock at 0:00, the calls sent again, the connection card, the match or
  result picked up again after a server restart.
- [The chat](docs/chat.md) — one chat per room beside the lobby, match and result: a thin shell around ClickPlanet's
  log and composer from `packages/ui` (the pill, the Unread line, the flash, the peek, a removed message), the history
  read again after a reconnect, Report, the owner's Kick, the kicked guest sent home, what is off by props.
- [The guest and the funnel](docs/guest-and-funnel.md) — the guest token and name in `localStorage`, the arrival, the beats,
  the reload on a server restart.
- [The page's shell](docs/shell.md) — `index.html` and `public/`, copied from ClickPlanet's: the reload when an
  `/assets/` file of an older build fails (an inline copy, not shared), the link's card with no picture yet, robots and
  the sitemap, and what is not copied.

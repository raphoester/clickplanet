# What this is

**The operator's page, at `backoffice.clickplanet.lol`.** It calls the backend's `AdminService`s. Most admin methods have
a place on it; the jobs' calls and the reads too big for a tool are the jobs' and the connector's (see the backend's
[Claude as a connector](../../backend/docs/connector.md)).

## The app

- **It is a third app, not a page of the game: it imports nothing from `apps/frontend` and has no Three.js** (see
  [Independence of the apps](../../../docs/app-independence.md)).
- **A flag of the game is an emoji** (the regional indicators of its ISO code), never the game's flag atlas, which is
  the frontend's. Windows draws the two letters instead, so a flag always goes beside its country's name. A sold flag
  is its picture from the server's list; an id the page does not know is a plain grey flag.
- **The server's list of flags is read once when the console opens**, since no stream says it changed, and again by the
  Flags page on each read, so a flag opened there is named everywhere at once. Until it is read, a flag's name is its id
  in capitals.
- **`Intl.DisplayNames` names a country id, but never an `x` code but Kosovo's.** Intl names private-use codes as tests
  (`XB` is "Pseudo-Bidi"), and a sold flag may have one (`xb`). The name is a hint: the server holds the list of
  countries and refuses any other.

## Layout

- **An account is shown by its id, with Copy, wherever a tool takes it**: a name can change hands, and the id is what
  the operator tools take. A list is the exception: its rows show the flag and the name, and the id is on the page each
  row opens.
- **It must work on a phone**: a 16px gutter, and nothing scrolls sideways. Every id and text wraps
  (`overflow-wrap: anywhere`), and a table hides its wide columns (`col-wide`) below 720px or turns each row into a card.
- **Plain CSS in `src/index.css`**, tokens on `:root`, dark from `prefers-color-scheme`. A canvas reads its colours from
  the tokens as it draws, and draws again when the scheme changes (`useDarkScheme`).

## The menu and the address bar

- **`MENU` in `navigation.ts` is the only list of pages**, and a page's label is its title.
- **Home and the small replay form load with the console.** After the operator check, the first visit to a moderation,
  clips or operations page loads the related tools together. This keeps those screens out of the initial download
  while avoiding another round trip for each panel. The menu and sign-out stay available during a download. If a
  previous deployment's file is gone, Reload fetches the current app at the same address.
- **The page shown and what is open on it are in the address bar** (`#/reports/report-3`,
  `#/players/<account id or address>`): a reload or a link opens them again, and Back goes to the route before. The
  address bar keeps a player's id alone; what the opener knew (its name, its row) is kept beside it while it stays open.
- **Below 1024px the menu is a modal drawer; from 1024px it is a sidebar that stays open**, so a page is one click away.

## Not built yet

- A live chat view: `ListMessages` pages through the chat, and no admin method streams it.

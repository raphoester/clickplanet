# A server restart reloads the page

**The game page reloads itself when the backend it talks to restarts.** The page (a Cloudflare Worker) and the backend
deploy apart, and a page stays open for hours. Without the reload, every change of the wire had to keep the old shape
for the tabs opened before the deploy: the old field deprecated, both paths served, the old one cleared in a second PR.
With it, a page that sees a new server reloads and gets the bundle built for it. **So a change of the wire can be a
hard switch**: the new paths and messages only, in one PR.

## How

- **The server draws a boot id at each start** and puts it on every answer of the public router, in `X-Server-Boot`.
- **CORS must expose it**, or the browser hides it from the page. The backend's CORS middleware and the Caddyfile's
  `Access-Control-Expose-Headers` both list it.
- **The page keeps the first boot it reads, and reloads once on a second one** (`packages/net/src/restarts.ts`, in the
  interceptor list every Connect client gets). It reads answers, refusals and a stream as it opens. A restart ends every
  stream and the planet stream opens again 500 ms later, so a page reloads within a second of the new server.
- **It skips a `NO_SIDE_EFFECTS` call**: that call may be a GET, and a GET may come from the browser's cache, under the
  boot of a server that is gone.
- **An answer with no boot changes nothing** (the fake backend, a route that never reaches the backend).
- **Only the public router carries the boot.** The backoffice does not reload, so a hard switch of an operator's call
  needs the operator to reload the admin page.

The same move reloads the page when the server plays another board: see
[The board the page draws](../apps/frontend/docs/board-reload.md).

**What a player loses**: the globe loads again, a chat message being typed is lost, and a click in flight may be lost.
The click token and the identity stay in the browser.

## The order of the deploys

**The new page must be live before the backend restarts.** One merge starts both: Workers Builds deploys the page, and
the `deploy backend` workflow builds the image and restarts the container (about 3 minutes, sometimes much more).

- **Page first** is the normal case. A page loaded between the two is the new bundle on the old server: what it calls
  new fails until the backend restarts, and the restart reloads it.
- **Backend first** reloads every page onto the old bundle, and nothing reloads it again until the next restart. When a
  merge with a hard switch deployed in that order, run `deploy backend` again by hand once the page is live: the second
  restart reloads the pages onto the new bundle.

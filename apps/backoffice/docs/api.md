# How it reaches the API

- **Every call goes to `https://api.clickplanet.lol/<package>.v1.AdminService/<Method>`** (`src/api.ts`), which Caddy
  sends to the backend's admin listener (see the backend's [Operator tools](../../backend/docs/admin.md)).
  `VITE_API_BASE_URL` points it elsewhere; it is a build variable.
- **Calls go in binary protobuf, not JSON** (`useBinaryFormat`): writing a page of the ledger as JSON took the server 8
  times as long. An error still comes back as JSON.
- **`useCall`'s `run` must keep its identity** (module scope or `useCallback`): it aborts the call and runs again when
  `run` changes.
- **The home page and the revert tab share the same refresh rules.** `useLast` keeps the last successful answer on
  screen during a read or a failure. `useRefresh` starts the delay when a read ends and pauses the timer while the
  page is hidden. An overdue read starts when the page becomes visible.

## Signing in

- **The page signs in on its own, with Google only.** Its session is the `cp_admin` cookie: 12 hours, never extended,
  `SameSite=Strict`, host-only on `api.clickplanet.lol`. It travels from `backoffice.clickplanet.lol` because both are one
  site, and the transport sends `credentials: "include"`. **The game's `cp_sid` never opens this page**, and signing out
  of one leaves the other.
- **The gate admits a session of an operator, from the backoffice's origin alone.** The flag
  (`auth.accounts.operator`) is set by hand (`deploy/vps/README.md`, "Make an account an operator"). It is read on every
  call, so unsetting it ends a session already open.
- **`main.tsx` takes the code and the state off the address bar before anything renders**: a code is good once.
  `CompleteSignIn` is called once, behind a ref, since StrictMode runs an effect twice.
- **`WhoAmI` comes first**: `App` shows nothing else until it answers.

## Connecting Claude: `/connect`

- **`/connect` is where the operator lets an app in**, off the menu: Claude, as a connector (the backend's
  [Claude as a connector](../../backend/docs/connector.md)). The backend's authorize endpoint sends the browser there
  with the app's request sealed in `?request=`.
- **The request is kept for the tab** (`connect/pending.ts`, `sessionStorage`) and taken off the address bar, so an
  operator not signed in signs in with Google first and is asked on the way back. If storage is blocked, the request is
  lost: connect again from Claude.

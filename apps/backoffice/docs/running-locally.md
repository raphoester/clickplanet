# Running it locally

The scripts are in [`package.json`](../package.json). `.github/workflows/check-backoffice.yml` runs lint, build and
tests on every pull request that touches this app or `proto/`.

## Without a backend: `npm run demo`

**`npm run demo` serves `src/demo/api.ts` in place of `src/api.ts`** (an alias of the demo mode in `vite.config.ts`).
Every client answers in the page from `DemoAdmin`, with made-up players, chat, reports, notes, rule sets, flags and
submissions, the same on every load. It keeps what the operator does until the page reloads, and answers each call
after a quarter of a second, so the loading states show. `WhoAmI` answers a made-up operator, so there is no sign-in.
**A production build never holds it**: the alias is the demo mode's alone.

## With a backend: `npm run dev`

The page runs on `http://localhost:5174`, and needs a backend with auth on and an admin listener. In a copy of
`apps/backend/cmd/api/example.yaml`: `httpServer.adminBindAddress: 127.0.0.1:8083`,
`auth.admin.origin: http://localhost:5174`, `auth.enabled: true` and an `auth.secret` (`openssl rand -hex 32`). Then
`VITE_API_BASE_URL=http://localhost:8083 npm run dev`.

- **The boot needs `auth.admin.google.clientId` and `clientSecret`** once `auth.admin.origin` is set. Made-up values
  boot it. A real Google sign-in needs a real Google client that lists `http://localhost:5174/auth/callback`, and a
  Google identity on an account flagged operator.
- **Without Google, open a session by hand.** The table keeps the SHA-256 of the cookie's value. Any account will do,
  a guest's included: only the Google sign-in checks the identity, and this skips it. A cookie ignores the port, so the
  one set on `:5174` reaches `:8083`.

  ```sql
  UPDATE auth.accounts SET operator = true WHERE id = '<account id>';
  INSERT INTO auth.admin_sessions VALUES (sha256('local-test'), '<account id>', now(), now() + interval '12 hours');
  ```

  ```js
  document.cookie = "cp_admin=local-test; path=/"
  ```

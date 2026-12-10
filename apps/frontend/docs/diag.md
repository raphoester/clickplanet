# The page's report on a phone: `?diag`

A phone has no console. When `/play` stays blank on one, open `clickplanet.lol/play?diag` in the same browser, in a
normal tab. Ten seconds after the load, a panel covers the page with what a console would show: the browser and screen,
how many elements React drew (0: the app never drew, or a render threw), the canvas and its WebGL context, every error
since the load, and the storage keys. A tap removes it.

- **A storage key that names a session, a token or an account shows its length alone.** The panel is screenshotted
  and sent around.
- **`diag.ts` (in the shared `packages/net`) is imported first in `main.tsx`**, so it hears the errors of every module
  after it. Without `?diag` it does nothing.

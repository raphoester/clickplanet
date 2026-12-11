# Guides: what the page showed once

**A tutorial, a hint or a moment shown once is shown once per account, not per browser.** Before, each was a
`localStorage` key, and a second browser of the same account played every one again. The server keeps them in the
`guides` module (see the backend's [Guides](../../backend/docs/guides.md)); guests are accounts too.

- **Facts first.** A guide that a server fact already decides reads the fact, not a mark: the [front
  guide](front-guide.md) reads the account's takes (`GetStats`). Every other one is a mark: a guide, a key, a time.
- **One store, `useGuides`** (`app/guides/guidesStore.ts`). Each feature's store or hook derives from it and marks
  through it; none reads `localStorage` itself.
- **Nothing shows until the marks are known** (`known`). A guide that showed before must never blink on for a
  returning player while the page reads: each one waits, or reads "already shown", until `known` is true. A page whose
  read fails after its retries stays unknown and shows none of them.
- **The local copy is only a cache** (`clickplanet-guides`): the marks, and the marks not sent yet. The page merges
  the account's marks into its own as the server does: the union, the later time of a mark, the newest 50 per guide.
- **The feed** (`app/guides/useGuidesFeed.ts`) sends what is unsent, then reads the account's marks. A page with no
  account (no click yet) knows its own marks, and sends them with the first account. Later marks go a second after
  they are made, in chunks of 500. A new account (a sign-in) gets the page's marks too: a page never forgets one.
- **The old keys move once** (`app/guides/legacyMarks.ts`): at load the page turns each old key into marks, keeps
  them unsent, and removes the key. The streak shown is not moved (it may name another account): that one moment
  starts again from the next read.
- **What stays per device**: display settings, the chat's size and identity, the Discord bar, the order of countries,
  ghosts, the country preference, and the nudges (push ask, sale).

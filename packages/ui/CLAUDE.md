# CLAUDE.md

The games' shared look: the design tokens, the base CSS (panels, buttons, chips, fields) three React parts with no
game in them (`ScrollArea`, `HoldButton`, `Switch`), ClickPlanet's parts that Country Clicker shows too (the icons,
`BonusIcon`, `Modal`, the country picker, `Tabs`, `Choices`, `RankCoin`, `StatTiles`, `Bubble` and its queue), the
clicks' meter both games show (`ClickMeter`, `clickBudget.ts`), the
flag beside text (`CountryFlag`, `titleFont.ts`), the card shown while the server cannot be reached (`ConnectionLost`,
`useConnection`), `usePageVisible`, and the chat both games show (`chat/`: the log, the composer, the peek). This file
is only an index (see the root
[Docs rule](../../CLAUDE.md#docs-rule)).

- [Shared packages](../../docs/packages.md) — what is in this package, how an app links it, and the checks to run after
  a change: every app that uses it.
- [`DESIGN.md`](../../apps/frontend/DESIGN.md) and [Styling](../../apps/frontend/docs/styling.md) — the design system
  the tokens and the base CSS follow.

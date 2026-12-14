# Moments

**Every full-screen moment is drawn by one frame, `app/moment/Moment.tsx`**: the level-up, a title unlocked, the
streak, a flag mission done, the sale nudge, and the season's and battles' moments once they move to it. When each
feature drew its own, three frames drifted apart: titles of five sizes at two heights, buttons of three widths at
three heights, and the game showing through. A moment now brings only its hero and its lines; the frame owns the
rest, so a change to it changes them all.

- **The ground is opaque.** Nothing of the game reads through a moment: the chat's text behind a moment's main line
  was read as part of it.
- **Three zones, always in the same place**: the title at the top, the hero and its lines centred in the middle, the
  buttons at the bottom. A moment taller than the screen scrolls; the zones keep their order.
- **The title is one size in every moment and language (`--display-xxl`)**, and steps down one token
  (`--display-xl`) when its words do not fit on two lines or one word is wider than the screen ("Congratulations!"). The rule is measured, not set per language, so a new language needs nothing. It is
  measured again on a resize and once the fonts have loaded (`fit.ts`).
- **The button row is full width; every button in it is 68px high in one size of type.** A second choice is a navy
  button beside the main one, as wide. When one button's word does not fit, the whole row steps down one token, so
  two buttons of one row never differ. A face that rides high in its box (Luckiest Guy) gets more room on top; the
  faces of other scripts do not (`--moment-lift`).
- **The main button is lime**: it is the one thing to press, and it sends the player back to the game (OK, Close,
  Play, the sale's offer), whatever the moment paid. **Gold only when the press itself takes or wears something**
  ("Wear it"). The second choice is navy. One rule, so a player never reads a colour as a different action.
- **A mood, not a recolour per moment**: the default sunburst is yellow and pink, `battle` is orange, and `quiet`
  (a loss: "Streak lost") has no rays, no thud and a soft title. Loss is what makes players quit.
- **The rays are the only endless animation of the ground**: they turn by `transform` and play as
  `var(--endless, running)`, so they stop on a page nobody touches, and a hidden page draws no frames. Under
  `prefers-reduced-motion` they only fade in. No `filter`, no `backdrop-filter`.
- **Behaviour stays the moment's**: what closes it, when its buttons show (a Close that waits for the hero to land
  keeps its wait), its sound. The frame reserves the button row's height, so a late button does not move the hero.
- **A hero that lands (`MomentMedal`)** has its own rays, a ring going out and sparks at `--impact`, then floats: the
  title's emblem, the level's coin.

- **Long labels or more than two choices stack** (`stacked`: the clip notice's links, its video and Close), each full width, the
  main one on top, in one size of type as a row.

**Not on the frame yet**: the season's, battles' and "the world grew" moments
still use the old `title-reveal` classes, kept in `titles/TitleUnlocked.css` for them alone; that ground is opaque too.

# Moments

**Every full-screen moment is drawn by one frame, `app/moment/Moment.tsx`**: the level-up, a title unlocked, the
streak, a flag mission done, the sale nudge, the clip notice, the video, the day's and the season's reveal, a
battle's start, teaser and debrief, and "the world grew". When each
feature drew its own, three frames drifted apart: titles of five sizes at two heights, buttons of three widths at
three heights, and the game showing through. A moment now brings only its hero and its lines; the frame owns the
rest, so a change to it changes them all.

- **The ground is opaque.** Nothing of the game reads through a moment: the chat's text behind a moment's main line
  was read as part of it.
- **Three zones, always in the same place**: the title at the top, the hero and its lines centred in the middle, the
  buttons at the bottom. A moment taller than the screen scrolls; the zones keep their order, and the button row
  sticks to the screen's bottom, so the way out is never cut (the day's table on a laptop, any moment sideways).
  A hero's rays reach past the stage: the stage clips them in height only, so they never make a moment scroll and a
  spark still flies past the stage's sides.
- **The content keeps a phone's width (560px at most) on any screen**; on a wide screen the rays fill the rest. The
  battle teaser alone lays its cards beside the words on a wide screen, with the frame's title size.
- **A short screen (500px tall or less, a phone held sideways) starts the title one token down** (`--display-xl`,
  then `--display-l` when it does not fit), with a smaller hero and less room around the zones. The sale's tag is
  smaller there, so its plans show above the button. Stacked buttons go in one row there, the main one first, stepped
  down as any row: stacked, they covered the moment. The battle teaser puts its cards beside its words there too.
- **The title is one size in every moment and language (`--display-xxl`)**, and steps down one token
  (`--display-xl`) when its words do not fit on two lines or one word is wider than the screen ("Congratulations!"). The rule is measured, not set per language, so a new language needs nothing. It is
  measured again on a resize and once the fonts have loaded (`fit.ts`).
- **The button row is full width; every button in it is 68px high in one size of type.** A second choice is a navy
  button beside the main one, as wide. When one button's word does not fit, the whole row steps down one token, so
  two buttons of one row never differ. A label that still takes two lines at that step grows its button
  (`data-wrap`), with the room over and under that one line has: the sale's money button filled its face. A face that rides high in its box (Luckiest Guy) gets more room on top; the
  faces of other scripts do not (`--moment-lift`).
- **The main button is lime**: it is the one thing to press, and it sends the player back to the game (OK, Close,
  Play, the sale's offer), whatever the moment paid. **Gold only when the press itself takes or wears something**
  ("Wear it"). The second choice is navy. One rule, so a player never reads a colour as a different action.
- **A mood, not a recolour per moment**: the default sunburst is yellow and pink, `battle` is orange with the
  battle's tape along the screen's top and a hero's rays in war, and `quiet` (a loss: "Streak lost") has no rays, no
  thud and a soft title. Loss is what makes players quit.
- **The rays are the only endless animation of the ground**: they turn by `transform` and play as
  `var(--endless, running)`, so they stop on a page nobody touches, and a hidden page draws no frames. Under
  `prefers-reduced-motion` they only fade in. No `filter`, no `backdrop-filter`.
- **Behaviour stays the moment's**: what closes it, when its buttons show (a Close that waits for the hero to land
  keeps its wait), its sound. The frame reserves the button row's height, so a late button does not move the hero.
- **A hero that lands (`MomentMedal`)** has its own rays, a ring going out and sparks at `--impact`, then floats: the
  title's emblem, the level's coin.

- **Long labels or more than two choices stack** (`stacked`: the clip notice's links, its video and Close; a day's
  reveal that offers its video), each full width, the main one on top, in one size of type as a row.
- **A table in a moment is rows of `.moment-row`**: the rank, the flag, the name, the number at the end. The rank of
  4 and down is a number on the names' line, not a coin, so it takes the names' room on top: Luckiest Guy rides high,
  and without it the number sat 4px above the name.

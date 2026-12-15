# Season standings

**Every read takes the gamemaster's ids**: the season's `bookId` and the rounds' `roundId`. Scoring knows no season, day
or battle. The rules of a tally, a board and a round's places are scoring's (see the backend's
[Scoring](../../backend/docs/scoring.md#the-rules)).

## The countries' board

- **The countries' points are on the Countries board, where everybody looks.**
- **Its columns show the numbers that earn the points.** A day ranks both Tiles and Gained. A flag's gain starts with
  the tiles it holds now minus those it held at the start. The page subtracts tiles received and adds back tiles given
  away, using the round's signed `netTransfers`. A move or transfer still changes Tiles and the flag's share of the map.
  While a battle runs, the column is Taken, the tiles its players took, and shows no gain, since a battle
  places its fighters on the tiles held and taken. When it showed the gain, the chat asked why a flag 3,000 tiles down
  scored 45 points (2026-11-28).
- **Every number column has one centre line** (the owner, 2026-12-14, after end-aligned columns looked off centre
  "for the hundredth time"): its head's word, each value, and the share under the tiles are centred on one x, within
  1px, and the leader's points sit centred over their unit. The eye reads the word, so the sort chevron hangs before it
  out of the line, in the head's start padding; the same padding at the end keeps the word centred, and the head's tap
  area grew by it. In a battle the word is the group "⚔ ×3". The columns keep one width (a flat block in
  each cell, 2em in the compact table, 4rem beside it), so their centres keep one rhythm. Two values of neighbouring
  columns keep 8px between them with the largest numbers ("+12,345", "100 %"). The head band is sticky as one `thead`
  with transparent cells. A sticky background per head cut the head before it. The heads and the values have the
  same inline padding and no side borders, keeping the outer columns centred.
- **The country and player tables use flat rows with a fine divider.** A soft tint marks the caller's row. The
  column heads carry the sort and hint controls, and an available player name opens the player card.
- **A number's ink sits on its row's centre line**, within 1px, in every face: Luckiest Guy's digits ride 0.175em above
  the centre of their line box, so a number cell moves its content down by that less the face's `--display-sink-digits`
  (less for the tiles, whose share is in the text face). A country's name moves by 0.156em less `--display-sink`. Before,
  the numbers sat 2px to 3px above the names.
- **Under 300px of table (a 320 phone) Gained has no column**: the gain is the smallest news of a row, and the
  Cyrillic names had 45px.
- **Today is its own column**, so the points line up: as a badge beside the points, it pushed only the rows that had
  one.
- **The share of the map sits under the tiles, in whole percents** (the owner asked for it back on 2026-11-09). Two
  decimals beside the count would cut a country's name to a few letters on a phone.
  `<1%` is written left to right in Arabic too: right to left mirrors its sign.
- **A phone writes `earth-2`'s big counts short** ("129K"), so the number columns stay narrow and the names keep their
  room.
  The desktop menu is wide enough for six-digit counts, so most names show in full from 1200px.
- **A count that moved wears an arrow in the gap before it, not a "+3" after it**: after it, it sat between the share
  and Gained and read as a change of either. How much moved shows in Gained.
- **Today's points do not move the Points order**: when they did, two countries at 0 points swapped against their
  tiles, which read as a bug.
- **Gained and Taken share one head**, so the order picked on one holds on the other. Country does not sort: the board
  ranks by a number, not a name.
- **Ordered by Today, a row shows its ranks on tiles and on gained (or taken)**, the rank on tiles in the place of the
  map's share: with both, one cell had three lines and touched the row's edges. They are counted by the page as scoring counts
  them. Bulgaria, 7th on tiles and 3rd on gained, won a day over Brazil, 1st on tiles and 11th on gained, and the board
  gave no rank to add (2026-11-11). The ranks move with the tiles and the order with the 10 s read, so for a few seconds
  two close countries' ranks may not add up to their order.
- **A knock-out battle shows no ranks**: it places by the time each flag went out, which the page does not have. The
  page knows the knock-out plays from the rules in force, the battle's set; only an edit of the set during the battle
  could part it from the gamemaster's judgement.
- **The rank and the anthem follow the order picked**: on the map's order alone, the board put France 2nd under "France
  #4", and played Portugal's anthem in Poland's frame.
- **Each number says what it means in a bubble.** After a tap it stays 7 s or until the next touch anywhere: before
  2026-11-07 a phone had no way to close it. The first time the board shows points, it says what they are, once per
  browser, on the leader's points and above the whole card, wide so it is short: on the Points head it hid the leader
  and the heads. A bubble opened while the sheet slides in is placed again where the sheet stops. **The bubble renders
  beside its button, not inside**: inside, it mounts before the button's ref is set.

## The players' boards

- **The board is streamed, never polled**: the server sends the view's whole top 10 as the stream opens and at each
  change. `GetBoard` is not called.
- **`GetMyTally` reads with the identity token, never a Turnstile mint**, so a player back the next day sees its season
  at once. It is asked for the board on screen.
- **The caller's own numbers move on every take the server accepted.** On Players, a take for another flag adds
  nothing: only the server knows whether that flag became the main one. A spread's or an enclosure's extra tiles, and
  the ranks, wait for the next read.
- **The caller's row is the one with its account id**, never by name.

## On a phone

- **The view is picked from the board's heading, not from tabs**: the board is already a tab of the menu, and tabs in
  a tab read as one row.
- **In the sheet the heading is the place's title**: 34px on the Close row like every sheet's title, with its chevron.
  A long name (the player's country) steps down to 26px, then 20px, then takes two lines: never cut.
- **The view's list is `position: fixed` under its button**: absolute, it was clipped by the menu's scrolling body.
- **The whole sheet scrolls**, with the column heads stuck on top.
- **The heads sit on one line, and a column is as wide as the wider of its head and its numbers** (the owner,
  2026-12-15: two staggered lines of heads looked broken). The price is up to 10px of the names, "Сегодня" the most, so
  the heads have no chevron here: the order picked is the gold head. The name takes the rest of the row, and the tables
  lay out automatically for it: fixed widths held "Frankreich" at 101px with room left in the row. A name gets 66px
  (Russian) to 90px at 360 wide.
- **The countries' table picks this layout by its own width** (a container query, 420px or less), not the screen's:
  a desktop panel at 800 wide is as narrow as a phone, and its one-line heads left the names 1px. A number is never
  cut and never ends in "…": its column grows to it, and the name gives way.
- **The rank column is as wide as the widest rank**, three figures for a country and four for a player, and keeps 6px
  from the flag: a fixed one put "120" on the flag.
- **A country's name is never cut, and breaks only between words** (`standings/nameSteps.ts`, on the shared
  `useFitSteps`): it steps down one size, then takes two lines, then (in the table) goes under its flag at 12px on as
  many lines as it needs, and its row grows. No hyphen inside a word: "Брази-/лия" read as a broken word. Japanese has
  no spaces, so it breaks only at its "・" (`word-break: keep-all`). Measured with all 235 names at 320 and 360px in ru,
  bg, de, hi, ja and ar: none cut, none broken inside a word. The leader's name and the anthem's title take the same
  steps, without the last one; a name that fits none is cut on one line, smaller.
- **A narrow anthem row puts the volume under the credit** (the row under 290px, a 360 phone and less): beside it,
  "La" stood alone on the title's first line and the credit was cut. The credit's parts wrap whole, and the "·"
  between them goes with the line break: "Frankreich ·" ended a line.

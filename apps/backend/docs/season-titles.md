# Season titles

**Every season gives ten titles, and a new season needs no code.** Seven go to the players who fought its Final
Battle: Gold, Silver and Bronze for a fighter whose flag placed 1st, 2nd or 3rd on the season's table; Battle Top 1 to
3 for the fighters who took the most tiles in the battle, whatever their flag; Veteran for every fighter. Top 1 to 3 go
to the season's best players, fighters or not.

## The Final Battle's titles

- **A fighter is an account that took at least one tile in the finale's round, under the flag it took the most tiles
  for there.** A battle's set locks the flags, so a fighter has one flag for the whole battle: that flag counts, not
  the season's main flag. A bomb, a shield or a quiz is no take.
- **The place is the flag's rank on the closed table, and ties share it**: two flags level first are both gold, and no
  flag is then second. A flag not on the table gives Veteran only.
- **A guest is ranked among the fighters too**: a guest first leaves Battle Top 1 to nobody until it signs in.
- **The fights are recorded when the gamemaster tells `SeasonEnded`**: progression asks scoring for the closed table
  and the round's players, by the ids it names, and keeps each fight. A season with no finale records nothing. Every
  step can run again: scoring answers the same for a closed book and round, and the award grants only what is not held.
- **The titles read the fights through the career**, so `ReconcileTitles` gives a season's titles to whoever fought
  it, and a guest's fight earns its titles at its first take after it signs in.
- **A take counted after `SeasonEnded` is handled is no fight.** Scoring counts the round's takes on its own, so a take
  in the battle's last second could in theory come after progression read the round. The hops take seconds; accepted.
- **A new fact of the fight is recorded by a new consumer group**: a new group reads every `SeasonEnded` again from the
  stream's start, and scoring keeps a round's players for good. That is how the Battle Top titles reached season 0.
  Otherwise `player-finale-fights` keeps its name.

## The season's best players

- **A season's Top 1 to 3 are given by hand once it ended.** Its board is closed and will not change, so nothing records
  it, and progression knows no season but the ones its fights name. `SeasonTop` is a keepsake no career earns, so the
  award never gives one and the reconciliation never takes one back.
- **Only a signed-in player gets one.** A tie on the board gets the same place for each, and nobody the next place. A
  title held already answers `granted` false, so a second call is harmless.

To give them:

1. Read the first three of the season's players board (scoring's `GetBoard` for `season-N`).
2. For each, call `progression_grant_season_top` with `dry_run`, then for real.

## Every season

- **Each kind is one type for every season, and the season is read from the id** (`season_<n>_<kind>`). No list holds
  every season's titles, so a title of a season to come shows the moment it is given. Season 1 ended with none, since
  the catalog then held one type per season 0 title; its fights were recorded all the same, and `ReconcileTitles` gave
  its titles once the catalog was fixed.

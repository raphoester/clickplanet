# Season titles: each season's best players, who fought its Final Battle, and where their flag placed

**Every season gives ten titles** (the owner, 2026-10-31 and 2026-11-01, for season 0; for every season since
2026-11-29). Seven go only to the players who fought the season's Final Battle:

- `Season N Gold`, `Season N Silver` and `Season N Bronze`: a fighter whose flag placed 1st, 2nd or 3rd on season N's
  table;
- `Season N Battle Top 1`, `Battle Top 2` and `Battle Top 3`: the fighters who took the most, the 2nd most and the 3rd
  most tiles in the battle, whatever their flag;
- `Season N Veteran`: every fighter, whatever its flag's place. A gold fighter holds both.

Three go to the season's best players, fighters or not:

- `Season N Top 1`, `Top 2` and `Top 3`: the players 1st, 2nd and 3rd on season N's board of players, the one the
  Hall of Fame shows (see [The season's best players](#the-seasons-best-players)).

Their ids name the season: `season_0_gold`, `season_1_battle_top_2`, `season_12_veteran`. **A new season needs no
code** (see [Every season](#every-season)).

**A fighter is an account that took at least one tile in the finale's round** (`season-N/finale`), under the flag it
took the most tiles for there. A battle's rule set locks the flags (see [Allegiance](allegiance.md)), so a fighter has
one flag for the whole battle: the flag worn when the battle started is the one that counts, not the season's main flag.
A player who held a flag and never clicked during the battle fought nothing. A bomb, a shield or a quiz is no take.

**The place is the flag's rank on the closed table** (scoring's `Book.Table`): ties share the rank, so two flags level
first are both gold, and no flag is then second. A flag not on the table (no points all season) has no place: its
fighters are Veterans only.

**The tiles rank is the fighter's place among all the fighters by the tiles it took in the round**, ties shared the
same way. The flags are locked, so the tiles under its flag are all the tiles it took. A guest is ranked too: a guest
first leaves `Battle Top 1` to nobody until it signs in.

## How the titles are given

1. When the season ends (23:00 UTC for season 0, 21:00 UTC since), the gamemaster hears scoring close the season's
   book and tells `gamemaster.v1.SeasonEnded` (see [The gamemaster](gamemaster.md#hearing-scoring)): the season, its
   book and its finale's round. A season with no finale
   names no round, and nothing is recorded.
2. Progression's `player-finale-fights` subscriber (`season_ended_subscriber`, one minute to handle it) runs
   `record_finale_usecase`, which asks scoring by those ids: `InternalService/GetTable(book_id)`, which must be closed,
   and `InternalService/GetRoundPlayers(round_id)`, every account of the round under its main flag there, with its
   tiles (see
   [Scoring](scoring.md#the-reads)). `rpc_scoring_finales` turns the answers into `finales.Place` and `finales.Fighter`.
3. `finales.Result.Fights` gives each fighter its `Fight`: the season, the flag, that flag's rank, 0 when the flag is
   not on the table, and the fighter's tiles rank. A fighter with no flag refuses the whole result.
4. The fights are kept in `progression.finale_fights` (`season`, `account_id`, `country`, `flag_rank`, `tiles_rank`; one row
   per season and account, a fight recorded again takes the new answer), by `postgres_fight_store`.
5. Each fighter goes through the same award as a take (`notifying_award_titles` over `award_titles_usecase`): a player
   with the game open sees "New title!" at once. A guest earns nothing yet; its fight is kept, and the take after it
   signs in earns the titles.

**Every step can run again.** Scoring answers the same for a closed book and round, and the award grants only what is
not held, so a second delivery changes nothing, and a failure is delivered again by the stream.

**The titles read the fights through the career.** `titles.Career` holds the account's `finales.Fights` beside its
stats and account; `titles.Careers` reads the account from player (`player.v1.InternalService/GetAccounts`, through
`rpc_player_accounts`: whether it is linked, and when it was made) and the fights from the fight store, for one account
(`Of`, the award) or a page (`PageOf`, the reconciliation). Progression never asks auth (see
[Progression](progression.md#why-a-module-of-its-own)). So `ReconcileTitles` gives the season titles to whoever fought and keeps them.
`Fights.PlacedIn(season, rank)`, `Fights.RankedByTilesIn(season, rank)` and `Fights.FoughtIn(season)` are the whole
rule each title asks, and `Fights.Seasons()` the seasons whose titles a career is read for.

**An account player forgets** loses its fights (`progression-finales-forgotten`, `forget_fights_usecase`, on
`player.v1.PlayerForgotten`), as it loses its titles. Until 2026-11-04 the fights went on `auth.v1.AccountDeleted`
(`player-finales-accounts`).

## A deploy after the battle still gives them

A new consumer group reads its stream from the start, and the stream's trim keeps the last entry each group handled,
so `SeasonEnded` is still there for a group's first subscribe, even days later. Scoring keeps `round_players` for good
(only a deleted account leaves it).

**The Battle Top titles came after season 0 was recorded.** Its fights had no tiles rank (`tiles_rank` 0, migration
`20261101150000_finale_tiles_rank`). The subscriber's group was renamed from `player-finales` to `player-finale-fights`,
so the new group reads season 0's `SeasonEnded` again: the record fills each fight's tiles rank, and the award gives the
Battle Top titles, live. Once that release is out, `XGROUP DESTROY events:gamemaster.v1.SeasonEnded player-finales` removes
the old group. **`player-finale-fights` kept its name when progression took it from player** (2026-11-04), so season
0's `SeasonEnded` is not read again.

**The battle's tops were renamed once the season's came.** Season 0's battle tops were given as `season_0_top_N`;
migration `20261101180100_battle_top_titles` renames them, held and worn, to `season_0_battle_top_N`, and
`season_0_top_N` is the season's.

**A take scoring counts after `SeasonEnded` is handled is no fight.** Scoring counts the round's takes from
`planet.v1.TilesTaken` on its own, so a take in the battle's last second could, in theory, be counted after progression
read the round. The hops between the round's close and `SeasonEnded` take seconds; a deploy after the battle has no such race.

## The season's best players

**A season's tops are given by hand, once it ended.** Its board is closed and will not change, so nothing records
it: the operator reads its first three (scoring's `GetBoard` for `season-N`) and gives each its place with
**`progression.v1.AdminService/GrantSeasonTop(season, place, account_id, dry_run)`**, the connector's
`progression_grant_season_top` (`grant_season_top_usecase`; `audit_grant_season_top` logs each call at Warn, a
refusal too). `SeasonTop` is a keepsake no career earns (`EarnedBy` is false), so the award never gives one and the
reconciliation never takes one back; nothing does, so the call is checked first with `dry_run`.

- **The place is 1, 2 or 3** (`titles.SeasonTopOf`, `ErrNoTopPlace`: `InvalidArgument` otherwise). A tie on the board
  shares its rank, so two players level first both get `Top 1`, by a call each, and nobody `Top 2`.
- **Only a signed-in player** (player's `GetAccounts` says it is linked): a guest earns no title, and an account player
  does not know answers as one (`ErrNotAPlayer`, `FailedPrecondition`).
- **A title held already answers `granted` false** and changes nothing, so a second call is harmless.
- **The player hears it at once**: the grant goes to the title feed, as a take's award does, so a player with the
  game open sees "New title!" (see [Progression](progression.md#a-title-earned-reaches-the-player-at-once)).
- **The call does not read the board** or check that the season ended: progression knows no season but the ones its
  fights name, and asking scoring for a closed book's board is the operator's read, the one place this rule lives.

Season 0's tops were written in `player.titles` by hand, before the call (`progression.titles` since 2026-11-04).

## Every season

**Each kind is one type for every season**, in progression's `titles/season.go`: `SeasonPodium` (Gold, Silver,
Bronze), `SeasonTop`, `SeasonBattleTop` and `SeasonVeteran`, each holding its season and its place.
`titles.SeasonTitles(season)` is a season's ten, in the order they are shown. No list holds every season's: the
catalog reads a career's titles for the seasons its fights name (`Fights.Seasons`), and a held id for the season the
id names (`season_<n>_…`, `n` with no leading zero; an id of a kind or a place no season has is none). So a title of
a season to come shows, and is worn, the moment it is given, and `ReconcileTitles` gives every season's to whoever
fought it.

**Season 1 ended with none** (2026-11-28): the catalog held one type per season 0 title, and none of season 1's. Its
`SeasonEnded` was heard and its fights recorded all the same, since the subscriber and `record_finale_usecase` take
any season; only the award found nothing to give. The release that made the titles every season's was followed by
`ReconcileTitles`, which gave season 1's from those fights, and by its tops, given with `GrantSeasonTop`.

A title id may hold digits since player's migration `20261031130000_title_digits` (`^[a-z0-9_]+$`, on `titles` and
`worn_titles`, which moved to `progression` with that check). The client draws every season's in a frame of its own,
reading the season and the kind from the id (see the frontend's [Titles](../../frontend/docs/titles.md)).

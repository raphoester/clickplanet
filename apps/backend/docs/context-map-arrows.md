# Every arrow between the modules

Written by `make context-map` from the code; see [The context map](context-map.md). An arrow means "depends on": downstream → upstream.

![The full context map](context-map.svg)

| arrow | pattern | what |
|---|---|---|
| `alerts → auth` | call (sync Connect) | `InternalService/GetDiscordGrant`, `InternalService/GetDiscordUsers` |
| `alerts → auth` | event (Redis Streams) | `DiscordJoinGranted` |
| `alerts → flags` | event (Redis Streams) | `FlagOpened`, `FlagRenamed`, `ReviewAsked` |
| `alerts → gamemaster` | event (Redis Streams) | `BattleStarted`, `SeasonStarted` |
| `alerts → planet` | call (sync Connect) | `InternalService/GetAllegianceOf` |
| `alerts → planet` | event (Redis Streams) | `AllegiancePledged`, `BoardSwitched`, `TilesTaken` |
| `alerts → player` | call (sync Connect) | `InternalService/GetPlayers` |
| `alerts → player` | event (Redis Streams) | `PlayerForgotten`, `PlayerLeaving`, `PlayerNamed`, `PlayerReturned` |
| `announcements → chat` | call (sync Connect) | `InternalService/AllowWriter`, `InternalService/CloseRoom`, `InternalService/OpenRoom`, `InternalService/PostAnnouncement`, `InternalService/StopWriter` |
| `announcements → clashes` | event (Redis Streams) | `ClashBetChanged`, `ClashBetsLocked`, `ClashEnded`, `ClashOpened`, `ClashPlayerJoined`, `ClashPlayerKicked`, `ClashPlayerLeft`, `ClashRulesChanged` |
| `announcements → flagmissions` | event (Redis Streams) | `FlagMissionDone` |
| `announcements → gamemaster` | event (Redis Streams) | `BattleEnded`, `DayEnded`, `SeasonEnded` |
| `announcements → planet` | event (Redis Streams) | `BoardSwitched`, `BombLanded`, `FlagKnockedOut`, `Fortified`, `RallyCalled`, `TilesMoved` |
| `announcements → player` | call (sync Connect) | `InternalService/IntroducePlayer` |
| `announcements → scoring` | call (sync Connect) | `InternalService/GetTable`, `ScoringService/GetRound` |
| `antibot → arbitration` | call (sync Connect) | `InternalService/Arbitrate` |
| `antibot → boxes` | event (Redis Streams) | `BoxCaught`, `BoxLapsed`, `ForeignBoxClaimed` |
| `antibot → planet` | call (sync Connect) | `InternalService/AdmitCaller`, `InternalService/GetSharedScopeTakes`, `InternalService/RefuseCaller` |
| `antibot → planet` | event (Redis Streams) | `ClickTried`, `MapRead`, `StreamOpened` |
| `antibot → player` | call (sync Connect) | `InternalService/GetAccounts` |
| `antibot → player` | event (Redis Streams) | `PlayerForgotten` |
| `antibot → support` | event (Redis Streams) | `PlayerReported` |
| `bonuses → boxes` | event (Redis Streams) | `BoxClaimed` |
| `bonuses → planet` | call (sync Connect) | `InternalService/FillCharges`, `InternalService/GrantCharges` |
| `bonuses → player` | event (Redis Streams) | `PlayerCreated`, `PlayerForgotten` |
| `bonuses → quizzes` | event (Redis Streams) | `QuizAnswered` |
| `boxes → planet` | call (sync Connect) | `InternalService/GetFreeze` |
| `boxes → planet` | event (Redis Streams) | `ClickTried` |
| `chat → arbitration` | call (sync Connect) | `InternalService/Arbitrate` |
| `chat → arbitration` | event (Redis Streams) | `DecisionMarkedWrong` |
| `chat → planet` | call (sync Connect) | `InternalService/GetAllegianceOf` |
| `chat → planet` | event (Redis Streams) | `AllegiancePledged` |
| `chat → player` | call (sync Connect) | `InternalService/GetPlayers`, `InternalService/IntroducePlayer` |
| `chat → player` | event (Redis Streams) | `PlayerForgotten` |
| `chat → support` | call (sync Connect) | `InternalService/DecideReport` |
| `chat → support` | event (Redis Streams) | `PlayerReported` |
| `clashes → gamemaster` | call (sync Connect) | `InternalService/GetBattleStatus` |
| `clashes → minigames` | call (sync Connect) | `InternalService/GetMatch`, `InternalService/PlayMatch`, `InternalService/StopMatch` |
| `clashes → planet` | call (sync Connect) | `InternalService/GetAllegianceOf`, `InternalService/GetFreeze`, `InternalService/GetHeldTilesOf`, `InternalService/GetProvinceGround`, `InternalService/GetProvinceHolders`, `InternalService/GetTiles`, `InternalService/LockTiles`, `InternalService/TransferTiles`, `InternalService/UnlockTiles` |
| `clashes → player` | call (sync Connect) | `InternalService/GetLastSeen` |
| `clashes → progression` | call (sync Connect) | `InternalService/GetLevel` |
| `clips → planet` | call (sync Connect) | `InternalService/GetLedger` |
| `clips → player` | call (sync Connect) | `InternalService/GetPlayers` |
| `clips → player` | event (Redis Streams) | `PlayerForgotten`, `PlayerNamed` |
| `clips → publishing` | call (sync Connect) | `InternalService/GetPostLinks` |
| `coins → bonuses` | call (sync Connect) | `InternalService/GetUnlockedKinds` |
| `coins → flags` | call (sync Connect) | `InternalService/GrantCredit` |
| `coins → missions` | event (Redis Streams) | `MissionsDone` |
| `coins → planet` | call (sync Connect) | `InternalService/GrantCharges` |
| `coins → player` | event (Redis Streams) | `PlayerForgotten` |
| `coins → progression` | call (sync Connect) | `InternalService/GetDaysPlayed`, `InternalService/GrantFreezes` |
| `flagmissions → gamemaster` | event (Redis Streams) | `DayStarted` |
| `flagmissions → planet` | call (sync Connect) | `InternalService/GetAllegianceOf`, `InternalService/GetCountrySizes`, `InternalService/GetTerritories` |
| `flagmissions → planet` | event (Redis Streams) | `ShieldsStruck`, `TilesTaken` |
| `flagmissions → scoring` | call (sync Connect) | `InternalService/GetTable`, `InternalService/GrantPoints` |
| `flags → arbitration` | call (sync Connect) | `InternalService/Arbitrate` |
| `flags → arbitration` | event (Redis Streams) | `DecisionMarkedWrong` |
| `gamemaster → antibot` | call (sync Connect) | `InternalService/GetRuleSetNames`, `InternalService/PlayRuleSet` |
| `gamemaster → bonuses` | call (sync Connect) | `InternalService/GetRuleSetNames`, `InternalService/PlayRuleSet` |
| `gamemaster → boxes` | call (sync Connect) | `InternalService/GetRuleSetNames`, `InternalService/PlayRuleSet` |
| `gamemaster → missions` | call (sync Connect) | `InternalService/GetRuleSetNames`, `InternalService/PlayRuleSet` |
| `gamemaster → planet` | call (sync Connect) | `InternalService/CloseArena`, `InternalService/GetLedgerTotals`, `InternalService/GetMoveOffer`, `InternalService/GetRuleSet`, `InternalService/GetRuleSetNames`, `InternalService/MoveArenaEnd`, `InternalService/MoveTiles`, `InternalService/OpenArena`, `InternalService/PlayRuleSet`, `InternalService/ResetMap`, `InternalService/StreamMapHistory` |
| `gamemaster → planet` | event (Redis Streams) | `ArenaFinished` |
| `gamemaster → quizzes` | call (sync Connect) | `InternalService/GetRuleSetNames`, `InternalService/PlayRuleSet` |
| `gamemaster → scoring` | call (sync Connect) | `InternalService/CloseBook`, `InternalService/CloseRound`, `InternalService/OpenBook`, `InternalService/OpenRound` |
| `guides → player` | event (Redis Streams) | `PlayerForgotten` |
| `mcp → auth` | call (sync Connect) | `InternalService/GetTokenOperator` |
| `minigames → planet` | call (sync Connect) | `InternalService/GetFlagPlayable`, `InternalService/GetProvinceGround` |
| `missions → boxes` | event (Redis Streams) | `BoxClaimed` |
| `missions → planet` | call (sync Connect) | `InternalService/GetAllegianceOf`, `InternalService/GetCountrySizes`, `InternalService/GetTerritories` |
| `missions → planet` | event (Redis Streams) | `BombLanded`, `Fortified`, `ShieldPlaced`, `TilesTaken` |
| `missions → player` | call (sync Connect) | `InternalService/GetAccounts` |
| `missions → player` | event (Redis Streams) | `PlayerForgotten`, `PlayerSignedIn` |
| `missions → quizzes` | event (Redis Streams) | `QuizAnswered` |
| `planet → flags` | event (Redis Streams) | `FlagClosed`, `FlagHeld`, `FlagOpened` |
| `planet → player` | call (sync Connect) | `InternalService/SetPresenceFlags` |
| `planet → player` | event (Redis Streams) | `PlayerForgotten` |
| `player → auth` | call (sync Connect) | `InternalService/GetAccount`, `InternalService/GetAccounts`, `InternalService/GetEmail`, `InternalService/SearchEmails` |
| `player → auth` | event (Redis Streams) | `AccountDeleted`, `AccountDeletionRequested`, `AccountRestored`, `SignedIn`, `SignedOut` |
| `progression → bonuses` | call (sync Connect) | `InternalService/KeepUnlocks`, `InternalService/PayLevelUp` |
| `progression → boxes` | event (Redis Streams) | `BoxClaimed` |
| `progression → chat` | event (Redis Streams) | `MessageSent` |
| `progression → gamemaster` | event (Redis Streams) | `SeasonEnded` |
| `progression → missions` | event (Redis Streams) | `MissionsDone`, `MissionsPaid` |
| `progression → planet` | call (sync Connect) | `InternalService/GetAccountTakes`, `InternalService/GetPlayDays` |
| `progression → planet` | event (Redis Streams) | `BombLanded`, `Fortified`, `TakesForgotten`, `TilesTaken`, `VoidPlayed`, `VoidStruck` |
| `progression → player` | call (sync Connect) | `InternalService/GetAccounts` |
| `progression → player` | event (Redis Streams) | `PlayerCreated`, `PlayerForgotten`, `PlayerLeaving`, `PlayerReturned` |
| `progression → quizzes` | event (Redis Streams) | `QuizAnswered` |
| `progression → scoring` | call (sync Connect) | `InternalService/GetRoundPlayers`, `InternalService/GetTable` |
| `promo → bonuses` | call (sync Connect) | `InternalService/GetRuleSet` |
| `promo → boxes` | call (sync Connect) | `InternalService/GetRuleSet` |
| `promo → flags` | call (sync Connect) | `InternalService/ListUnpaidSubmissions` |
| `promo → gamemaster` | call (sync Connect) | `InternalService/GetBattle`, `InternalService/GetTimeline` |
| `promo → planet` | call (sync Connect) | `InternalService/GetRuleSet`, `InternalService/GetRuleSetNames` |
| `promo → player` | call (sync Connect) | `InternalService/GetEmail`, `InternalService/GetLanguages`, `InternalService/GetLeaving` |
| `promo → player` | event (Redis Streams) | `PlayerForgotten`, `PlayerLeaving`, `PlayerReturned` |
| `promo → publishing` | call (sync Connect) | `AdminService/CreateMediaUpload`, `InternalService/ListPosts`, `InternalService/PlanPost`, `InternalService/SchedulePost` |
| `promo → quizzes` | call (sync Connect) | `InternalService/GetRuleSet` |
| `promo → scoring` | call (sync Connect) | `InternalService/GetRankPoints` |
| `promo → shop` | call (sync Connect) | `InternalService/GetSale`, `InternalService/GetSourceFunnel` |
| `quizzes → planet` | call (sync Connect) | `InternalService/GetFreeze`, `InternalService/GetTerritories` |
| `quizzes → planet` | event (Redis Streams) | `ClickTried` |
| `quizzes → player` | event (Redis Streams) | `PlayerForgotten` |
| `scoring → planet` | call (sync Connect) | `InternalService/GetTerritories` |
| `scoring → planet` | event (Redis Streams) | `TilesTaken` |
| `scoring → player` | event (Redis Streams) | `PlayerCreated`, `PlayerForgotten`, `PlayerLeaving`, `PlayerReturned` |
| `shop → chat` | call (sync Connect) | `InternalService/PostEmote` |
| `shop → flags` | call (sync Connect) | `InternalService/GetPayable`, `InternalService/GrantTime`, `InternalService/TakeBackTime`, `InternalService/UseCredit` |
| `shop → flags` | event (Redis Streams) | `FlagApprovalWithdrawn`, `FlagRemoved`, `SubmissionRejected` |
| `shop → progression` | call (sync Connect) | `InternalService/GetStreakRepair`, `InternalService/GrantFreezes`, `InternalService/RepairStreak` |
| `support → player` | call (sync Connect) | `InternalService/GetEmail`, `InternalService/GetPlayers` |
| `support → player` | event (Redis Streams) | `PlayerForgotten` |
| `vandalsquad → planet` | call (sync Connect) | `InternalService/GetLedger`, `InternalService/GetTiles` |
| `vandalsquad → player` | event (Redis Streams) | `PlayerForgotten` |
| `void → planet` | call (sync Connect) | `InternalService/ApplyOccupation`, `InternalService/ReadOccupation` |

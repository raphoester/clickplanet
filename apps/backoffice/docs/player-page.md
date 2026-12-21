# The player page

`src/players/`: one search box, the list of players, and one player with every tool on it.

- **A player is an account or an address, never both** (`Caller` in `caller.ts`), as the planet's and the antibot's tools
  take either. The server reads an address as its scope (the address over IPv4, the /64 over IPv6).
- **A name search reaches past the ledger's 72 hours** (`SearchPlayers`), so a banned player the lists no longer show is
  found by the name the chat gives it. Its rows carry no takes, since the ledger is not asked.
- **The planet's rows carry no name**, so the page asks player's `GetPlayers` for the page's accounts once the list
  answers. **Names that cannot be read leave the list listed**, with the reason above it.
- **An account the game never named is "Unnamed"**: the game's page joins the roster as soon as it may click, so an
  account that never joined it is most likely a script. **Such an account still shows its progress**: its stats are what
  a bot case needs. `GetProgress` never answers `not_found` (an account it keeps nothing about is zeros), so only
  `GetPlayer`'s `not_found` and every stat at zero together say the game keeps nothing about the account.
- **The page shows the whole of an account, a guest's too**, which the game's public card does not: every former name,
  newest first, the ones an operator replaced marked. The public card shows only the last five its player chose to
  leave.
- **The moderation history says who acted**: Claude (the app the operator connected), Operator (this page) or Console (a
  script on the box), with the reason. The backend keeps it 90 days, past the chat's own retention, so a removed
  message's text is still there once the chat pruned the message.
- **An automatic mute or removal** links to its [AI decision](decisions.md) in the standing, history and chat.
  For a mute tied to a decision, the Unmute tab offers the same correction as the standing.
- **Mute, Unmute and Name take an optional reason**, cut as the server keeps it (500 characters), and kept with the action
  in the history.
- **A guest the jury banned is banned on its account and on its scope, and an unban lifts one key.** The player's page
  links to the other half.
- **A banned player's page says why above the tools, with no click** (`BanPanel`, from `ListBans`): until when, the
  offence, who banned and the reason typed, or the jury's readings as they were at the ban, its ring linked (a deleted
  account reads "deleted account", with no link) and whether a warning lowered the bar. No address: the server keeps
  none with a ban. The readings `InspectPlayer` shows are today's: they decay to `clear` within hours, so they never
  stand in for the reason.
- **The running ban is the kept one whose end is `InspectPlayer`'s `bannedUntil`.** None matches a ban given before bans
  kept their cause: the page says "not kept", never "no reason". The page asks both keys (the account and its address),
  so a ban that reaches the player through the other one says so and opens it. An account opened by its link learns its
  address from `InspectPlayer`: an answer for the account alone is not shown, or a ban on the address would read as not
  kept.
- **Ban and Unban take an optional reason** too, kept with the ban.
- **A mute on a network is lifted from the page of the account it was given to**, not from the page of another account
  on that network.
- **The antibot off reads as such, not as a failure** (`unimplemented`): its service is absent when it is off. The same
  holds for the Discord tool and the alerts module.
- **Max out sends every charge at the form's ceiling** in one tap: the server's caps make it a full inventory.
- **Unlink Discord is how the operator tries the "Join Discord" offer on their own account**: the game offers it again
  once the link is gone.
- **The tools are tabs, one at a time, so the page stays short**; what the player said is folded and read only once
  opened.
- **The revert tab uses the player's last 20 reverts for both progress and history.** Closing the tab stops reads and
  leaves the server running. Reopening it resumes updates for pending jobs. Actions wait until the history has loaded
  and those jobs have ended.
- **Only the dry run requested in this panel can enable Revert.** Its id ties the confirmation to the counts. A past
  dry run, even one that finished after the tab reopened, cannot authorize a change. Submitting the real revert spends
  the preview, including when its reply is lost.

**Permanent** is available for account bans and mutes, including both steps of a report verdict.
A permanent mute always leaves the network alone. Unban and Unmute lift each restriction independently.

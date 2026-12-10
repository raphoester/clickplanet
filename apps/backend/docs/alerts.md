# Discord pings and push alerts (`internal/alerts/`)

**The game's Discord server pings a flag's role when the flag is attacked, and `@everyone` when a battle or a season
starts. A player joins it by signing in with Discord.** The same attack goes to the browsers subscribed to the flag:
see [Web push](../../../docs/web-push.md). Off by default (`alerts.enabled`); off, `alerts.v1` 404s, which the page reads
as no offer.

**Why**: a newcomer who plays once never comes back on its own, and the players who come back on day 2 to 7 have no
way to hear that their land is attacked. They have Discord open on their phone.

## The link (`links/`)

- **One Discord connection, not two** (the owner, 2026-11-02). Auth's Discord sign-in asks leave to join the server too
  (`guilds.join`) and tells it (`auth.v1.DiscordJoinGranted`); alerts starts no trip of its own. A first version had
  its own "Get pinged" trip beside the sign-in: two consents on one application, which nobody could tell apart.
- **The join follows an event, not a call**: auth names no module, and the join lands a second or two after the
  sign-in. Before, auth called alerts inside `CompleteSignIn`, and the two called each other.
- **Alerts is the one game module besides player that talks to auth, on purpose**: a join needs the user's OAuth
  token, a secret auth keeps sealed and never puts on Redis. Through player, player would hold OAuth secrets that are
  nothing to it.
- **Alerts never keeps the access token**: it asks auth for it (`GetDiscordGrant`) and joins once. Auth keeps it sealed
  ten minutes. The token is in no log line and no error.
- **A failure never fails the sign-in**, which was saved before alerts heard of it. What cannot pass (a grant auth
  keeps no more, a 4xx from Discord) is logged and dropped, and the page offers to join again. What may pass (a 429 or
  a 5xx, auth or planet down) the bus tries again.
- **An account linked already changes nothing**: every Discord sign-in grants a join, and a user who left the server is
  not added back by each one. **One Discord user, one account**: a link from another account moves here.
- **The role follows the flag pledged** (`AllegiancePledged`), not the next tile taken, so a player who changed flag
  and did not click is not pinged for the old one. A user who left the server (`10007 Unknown Member`) is forgotten: it
  asked for no more pings.
- **A deleted account is forgotten, and its nickname taken off first**: the name is the game's. The user stays in the
  server with its roles: that is its own Discord account.
- **The public route needs Caddy**: `deploy/vps/caddy/Caddyfile` lists `/alerts.v1.AlertsService/*`. Without it Caddy
  answers 404 and the game shows no offer.

### The players a sign-in never joined (`LinkMembers`)

The players who signed in with Discord before the sign-in asked `guilds.join`, or whose join failed, have no link.

- **In the server already: the operator's `LinkMembers` links them**, with no action of theirs. The same run moves every
  linked account to its flag's role and names every member.
- **Not in the server: only their own sign-in can add them.** Discord adds a user only with that user's own token
  holding `guilds.join`, and the bot cannot write to a user it shares no server with. The page offers them "Join
  Discord"; `LinkMembers` only counts them.
- **It is an operator's run, not a boot runner**: a boot that linked every member would undo each unlink an operator
  made to try the offer. An unlinked account still in the server is linked again by the next run.
- **One account that fails does not stop the run**, and a second run links and moves nobody twice.

## The nickname (`links.Namer`)

- **A linked member's nickname in the server is its username in the game**, so the players on Discord are the ones
  they know from the chat. The nickname is the one field a bot can set on a member, so the bot owns it, and the
  operator takes **Change Nickname** off `@everyone`.
- **The events name the account alone, and the namer asks player the name now**, so whichever event comes last leaves
  the nickname right, and one told twice changes nothing.
- **No name (a guest, an account asked deleted) takes the nickname off**, and Discord shows the user's own name.
- **No bot can rename the server's owner or a member above the bot's role** (`50013 Missing Permissions`): it is
  logged, the link keeps no name, and the next rename tries again.

## The roles (`roles/`)

- **The bot makes a flag's role the first time it is needed**, named the flag's English name.
- **A role's color is the flag's hue, from a hash of its code** (`roles.ColorOf`): Discord draws a role with no color in
  grey, and the flags' own colors are mostly the same red, white and blue. A better palette is a change of `ColorOf`
  alone: the boot repaints.
- **The boot tidies once**: it repaints, renames a sold flag's role, and deletes a role the game no longer names (how
  the first version's `Battles` role went). A role someone deleted by hand is made again when needed.
- **No role for battles**: a battle is everyone's, so its ping is `@everyone`.

### The sold flags' roles

- **A sold flag has a role too, under the name the alerts heard** (`FlagOpened`, `FlagRenamed`, kept in
  `alerts.sold_flags`). **The latest name by time holds**, so an opening heard after its rename changes nothing, and
  the flags module's restatement at each boot puts right a rename the alerts missed.
- **A rename renames the role**, tried again with each fact that names the flag and by the boot's tidy.
- **A closed flag keeps its role**: its players' roles follow their pledge, and one who comes back finds it. Delete a
  removed flag's role by hand if its name must go.

## The pings (`pings/`)

- **An attack is one flag taking 200 of another's tiles within 5 minutes** (`pings.Watch`, in memory, per victim).
  Replayed on season 0's last week, 200 gave about ten pings a day across thirty flags; 50 gave 75 a day, and a server
  that pings all day is muted.
- **A flag is told at most once in 3 hours and twice a day, Discord and push together** (`attack_pings`, one row per
  attack).
- **A flag is told when it has a Discord role or a subscribed browser**; with neither, nobody to call and no row.
- **The link opens the game on the attack** (`pings.View`): it frames the 90% of the attacker's takes nearest their
  middle, since the last 10% are stray clicks that would zoom out to the whole globe. The zoom stops where a tile is
  about 27px, read at the board's scale.
- **An attack older than 10 minutes is not pinged**: a boot or a new group that reads a backlog stays quiet. **A restart
  forgets the watch**, and at most one attack with it.
- **A ping Discord refused is not tried again**: the watch already counted the attack. With browsers the row is kept
  and they are alerted.
- **A start** (a battle, a season, the world's switch of board) goes to `#battles` as `@everyone`, told once by its id
  (`start_pings`) and tried again until it is 10 minutes old.
- **A post pings only the audience it names** (`allowed_mentions`), whatever its text holds. Without the bot's
  **Mention @everyone** permission, Discord posts the text and pings nobody.

## The staff's channel

- **The owner is told in a private staff channel of each flag that waits on a person** (the owner, 2026-11-27): a
  player's appeal of the judge's rejection, or a paid flag the judge was unsure of (see
  [The flags module](flags.md#ask-a-person)). It pings nobody.
- **The flag's name and the judge's why are escaped text, not markdown**, cut at 300 characters.
- **Told once per submission and cause.**
- **Off while `alerts.discord.staffChannelId` is empty**: the events wait in their stream, and a channel named later is
  told what is left.
- **The bot cannot make the channel** (it has no Manage Channels): the owner makes it private and gives the bot View
  Channel and Send Messages (`deploy/vps/README.md`, "Discord pings"). A refused post logs `50001 Missing Access` for
  View Channel missing, `50013 Missing Permissions` for Send Messages missing.

## Discord's rules

- **A 429 whose `Retry-After` is 5 s or less is waited out, twice at most**, so a `LinkMembers` run rides Discord's
  per-route limit.
- **The bot is `auth.discord`'s application**: Discord adds a user to a server only with a token of the bot's own
  application. Its permissions and setup are in `deploy/vps/README.md`, "Discord pings".
- **Keep `auth.discord.joinServer` off while this module is off**: nobody hears the grants, they wait in their stream,
  and a group made later reads them all, each one expired.

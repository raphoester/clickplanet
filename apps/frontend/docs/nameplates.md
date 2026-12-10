# Nameplates

**A player's name is read by the account id beside it, from one store** (`useNameplates`): the chat's messages, quotes
and reactions, the season board, the Hall of Fame and the battle debrief. The chat and scoring send an account id and
nothing else of the player, and the page reads the name, its colour, the crown and whether it is a guest from player's
`GetNameplates`. So a rename shows on everything the player ever said. The store reads as any [store that reads by
itself](stores.md#a-store-that-reads-by-itself).

- **`GetNameplates` is a GET with no token**: names are public. The server leaves out every account the other players
  cannot name (unknown, deleted, asked deleted, never shown), and the store keeps it as `null`: `[deleted]` in the chat,
  and not asked again while fresh.
- **Fresh for 5 minutes**: another player's rename shows within 5 minutes, or at once while it is online.
- **A failed read is tried again after 10 s**, sooner than the badges' minute, since a chat message waits for its
  names.
- **What the page knows is written at once**: the roster's lines, so everyone online is named with no read and a
  rename on the roster shows on every message at once; and the page's own username and colour, from the profile and each
  `SetName` and `SetColor` answer. A profile does not say whether the account is an admin, so an own account the store
  held nothing of is read once more for its crown.
- **A chat message waits for its names** (`whenRead`): its author's and its quote's, 2 s at most. So no line shows a
  blank name, and the toast, the peek and the sound go with the named line.
- **An empty account id is nobody.**
- **The guest rule is the nameplate's**: a guest's links are not drawn in the chat. The chat once read the `guest_`
  prefix of the name.
- **Not from this store**: the roster draws its own lines, which are player's; the holder and territory cards name an
  account from the `GetPlayer` card they read anyway; a mute line names the account the chat named when it was muted.

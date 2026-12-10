# In a clip

The clips job's videos name their top fighters (see [Clips](clips.md)). The game tells a player when a clip names
them, so they watch it and share it, and lets them keep their name out. The server's side is the backend's [The players
a clip names](../../backend/docs/clip-appearances.md).

- **The notice is an announcement** (`app/clips/ClipNotice.tsx`), queued like a title or a battle (see
  [Battles](battle.md#the-announcements-queue)), keyed `clip:<post id>`.
- **Only a player with a username is asked**: a guest is never named.
- **`GetAppearances` is read at most once every 10 minutes per account** (`APPEARANCES_READ_GAP_MS`): when the account
  is known and when the tab comes back. No timer polls. A sign-out forgets the last read, so the next sign-in reads at
  once.
- **One notice, the newest**: closing it marks every post of that read as shown, so the older ones never follow it one
  by one. The ids are kept in `localStorage` (`clickplanet-clips-shown`, the last 50); without storage the notice still
  shows, once a page.
- **A link is the video, or the channel until the video's address is known.**
- **"Show my name in clips" is the clips service's switch, not the player's** (`app/clips/ClipsSwitch.tsx`, for a player
  with a username): it reads `name_shown` from `GetAppearances` and sends `SetNameShown`.
- **The fake** (`FakeClipsBackend`): `giveClip("France vs Turkey")` in the console posts a clip that names you.

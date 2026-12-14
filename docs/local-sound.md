# Silent local pages

**No page served from the owner's computer makes a sound, and no Chrome an agent starts does either.** Agents drive
headless Chromes there, and their sound reaches the owner's speakers.

- **The host decides what is local, not the build.** `vite dev` is local, and so is any build on a local host:
  `localhost` or a `.localhost` name, `0.0.0.0`, `[::1]`, `[::]`, a loopback or private IPv4 address, a `.local` name
  (`isLocalHost` in `packages/globe`). A production build served on `127.0.0.1` is not `DEV`.
- **ClickPlanet starts muted there.** Sound turned on in its Settings is saved and plays: see
  [Sound](../apps/frontend/docs/sound.md#a-local-page-is-silent).
- **Country Clicker plays nothing there.** It has no sound setting, so its sounds are heard only on a live host.
- **Every Chrome a script or an agent starts passes `--mute-audio`**, headless or not, and is stopped when the work is
  done. The live site plays its sounds, and a local page plays the ones turned on.

# ClickPlanet

A real-time multiplayer globe conquest game: click tiles on a 3D globe to claim them for your country, and watch the
world change live. Play at [clickplanet.lol](https://clickplanet.lol).

|                  |                                                              |
|------------------|--------------------------------------------------------------|
| **UI**           | React, TypeScript, Vite                                      |
| **3D rendering** | Three.js, driven imperatively, with custom GLSL shaders      |
| **Real-time**    | Connect server streams and Protocol Buffers                  |
| **Deployment**   | A Cloudflare Worker with static assets                       |

The docs are in [`docs/`](docs), indexed by [`CLAUDE.md`](CLAUDE.md): start with [Architecture](docs/architecture.md),
[Data flow](docs/data-flow.md) and [Commands](docs/commands.md).

```bash
npm install
VITE_FAKE_BACKEND=1 npm run dev   # home page at http://localhost:5173, game at /play, on a fake server in the page
npm run build
```

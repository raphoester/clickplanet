# Local full stack

`deploy/docker-compose.yaml` runs the apps together from locally built images, beside a postgres and a Redis. It is
for local use only: production is [`deploy/vps`](../deploy/vps/README.md).

1. Build each image in its app: `npm run dBuild` in `apps/frontend` (its build context is the repo root, for
   `packages/`), `make dBuild` in `apps/backend`, and `make dBuild` in `apps/countryclicker-backend` for Country
   Clicker.
2. `cd deploy && docker compose up`.
3. For Country Clicker, create its database once: `docker compose exec postgres createdb -U postgres countryclicker`.
   Its API listens on `localhost:8090` and allows the page at `http://localhost:5173`.

**The backend needs both postgres and Redis to boot**: postgres keeps every module's state, and Redis carries the
events between modules and holds nothing else. The photos and videos of a note are the one thing kept elsewhere, in an
S3 bucket, and they are off in this stack.

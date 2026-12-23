#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
scratch="$(mktemp -d)"
run="cp-void-$(basename "$scratch" | tr '[:upper:]' '[:lower:]')"
pid=
finish_world() {
    if [ -n "$pid" ]; then
        kill -TERM "$pid" 2>/dev/null || true
        wait "$pid" 2>/dev/null || true
    fi
    for file in "$scratch/pg.cid" "$scratch/redis.cid"; do
        if [ -s "$file" ]; then docker rm -fv "$(cat "$file")" >/dev/null || true; fi
    done
    rm -rf "$scratch"
}
trap finish_world EXIT
trap 'exit 0' INT
trap 'exit 1' TERM HUP

if ! test -x ./node_modules/.bin/vite || ! test -x ../backoffice/node_modules/.bin/esbuild; then
    echo "Install the normal packages in apps/frontend and apps/backoffice first." >&2
    exit 1
fi
docker info >/dev/null
(cd ../backoffice && node_modules/.bin/esbuild scripts/void.tsx --bundle --target=es2022 --jsx=automatic --minify --loader:.bin=dataurl --loader:.json=text \
    --define:import.meta.env.VITE_API_BASE_URL=location.origin --define:import.meta.env.VITE_VOID_PLAYER_URL=undefined \
    --outfile="$scratch/desk.js")
(cd ../backend && go build -o "$scratch/api" ./cmd/api && go build -o "$scratch/world" ../frontend/void/world.go)
docker run -d --rm --cidfile "$scratch/pg.cid" --name "$run-pg" -p 127.0.0.1::5432 -e POSTGRES_PASSWORD=postgres \
    --tmpfs /var/lib/postgresql/data postgres:16-alpine >/dev/null
docker run -d --rm --cidfile "$scratch/redis.cid" --name "$run-redis" -p 127.0.0.1::6379 redis:7.4-alpine >/dev/null
"$scratch/world" "$scratch" "$run" &
pid=$!
wait "$pid"
pid=

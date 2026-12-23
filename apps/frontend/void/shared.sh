#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
out="$PWD/void/dist"
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT
trap 'exit 1' INT TERM HUP

# No configured API host or account provider is used by this local command.
VITE_API_BASE_URL='' VITE_TURNSTILE_SITEKEY='' sh void/build.sh
cd ../backoffice
node_modules/.bin/esbuild scripts/void.tsx --bundle --target=es2022 --jsx=automatic --minify --loader:.bin=dataurl --loader:.json=text \
    --define:import.meta.env.VITE_API_BASE_URL=location.origin \
    --define:import.meta.env.VITE_VOID_PLAYER_URL=undefined \
    --outfile="$scratch/desk.js"
cd ../backend
go build -trimpath -o "$scratch/server" ./internal/void/internal/organism/lab/sandbox
"$scratch/server" "$out/ClickPlanet-Void-Repetition.html" "$scratch"
